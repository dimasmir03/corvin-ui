package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"vpnpanel/internal/config"
	"vpnpanel/internal/models"
	"vpnpanel/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestTailFileReturnsRequestedLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "panel.log")
	if err := os.WriteFile(path, []byte("one\ntwo\nthree\nfour\n"), 0600); err != nil {
		t.Fatal(err)
	}

	got, err := tailFile(path, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got != "three\nfour" {
		t.Fatalf("unexpected tail: %q", got)
	}
}

func TestSettingsOverrideAndReset(t *testing.T) {
	gin.SetMode(gin.TestMode)
	database, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := database.AutoMigrate(&models.Settings{}); err != nil {
		t.Fatal(err)
	}
	base := config.Config{
		HTTP: config.HTTPConfig{Addr: "127.0.0.1:8080"}, Auth: config.AuthConfig{Mode: config.AuthModeNone},
		RabbitMQ:          config.RabbitMQConfig{URL: "amqps://user:pass@rabbit:5671/", ResultQueue: "results", EventsExchange: "events", EventsQueue: "events-panel", EventsRouting: "node.snapshot"},
		MinIO:             config.MinIOConfig{Endpoint: "minio:9000", AccessKey: "access", SecretKey: "secret", Region: "us-east-1", Bucket: "env-bucket"},
		Mobile:            config.MobileConfig{JWTSecret: "mobile-secret-at-least-thirty-two-characters"},
		Defaults:          config.DefaultsConfig{AMQPExchangeComplaints: "complaints", AMQPExchangeUsers: "users", AMQPExchangeCommands: "commands", CertFile: "/cert", KeyFile: "/key", CAFile: "/ca"},
		Update:            config.UpdateConfig{Enabled: false, Repository: "dimasmir03/corvin-ui", VersionFile: "/version", WrapperPath: "/wrapper", LogFile: filepath.Join(t.TempDir(), "panel.log")},
		DBSettingsEnabled: true, OnlineCollectInterval: "30s",
	}
	repo := repository.NewSettingsRepo(database)
	controller := NewSystemController(base, base, repo, nil)
	router := gin.New()
	controller.Register(router.Group("/api/system"))

	request := httptest.NewRequest(http.MethodPut, "/api/system/settings/MINIO_BUCKET", strings.NewReader(`{"value":"db-bucket"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("save returned %d: %s", recorder.Code, recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/system/settings", nil))
	var response struct {
		Settings []settingView `json:"settings"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	found := false
	secretMasked := false
	for _, setting := range response.Settings {
		if setting.Key == "MINIO_BUCKET" {
			found = true
			if setting.Value != "db-bucket" || setting.Source != "database" || !setting.Overridden {
				t.Fatalf("unexpected setting view: %#v", setting)
			}
		}
		if setting.Key == "MOBILE_JWT_SECRET" {
			secretMasked = setting.Value == "********"
		}
	}
	if !found {
		t.Fatal("MINIO_BUCKET not found")
	}
	if !secretMasked {
		t.Fatal("mobile JWT secret was exposed in settings response")
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/system/settings/MOBILE_JWT_SECRET/reveal", nil))
	if recorder.Code != http.StatusOK || recorder.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("secret reveal returned %d with cache header %q", recorder.Code, recorder.Header().Get("Cache-Control"))
	}

	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodDelete, "/api/system/settings/MINIO_BUCKET", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("reset returned %d: %s", recorder.Code, recorder.Body.String())
	}
	values, err := repo.GetMap()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := values["MINIO_BUCKET"]; ok {
		t.Fatal("override was not deleted")
	}
}
