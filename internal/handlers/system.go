package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
	"vpnpanel/internal/audit"
	"vpnpanel/internal/broker"
	"vpnpanel/internal/config"
	"vpnpanel/internal/repository"
	"vpnpanel/internal/service"
	appversion "vpnpanel/internal/version"

	"github.com/gin-gonic/gin"
)

const maxLogBytes int64 = 1024 * 1024

type SystemController struct {
	cfg          config.Config
	envCfg       config.Config
	updater      *service.UpdateService
	settingsRepo *repository.SettingsRepo
	audit        *audit.Logger
	logFile      string
}

func NewSystemController(envCfg, cfg config.Config, settingsRepo *repository.SettingsRepo, auditLogger *audit.Logger) *SystemController {
	logFile := cfg.Update.LogFile
	if logFile == "" {
		if runtime.GOOS == "windows" {
			logFile = "./vpnpanel.log"
		} else {
			logFile = "/var/log/corvin-ui/vpnpanel.log"
		}
	}
	return &SystemController{
		cfg:          cfg,
		envCfg:       envCfg,
		updater:      service.NewUpdateService(cfg.Update),
		settingsRepo: settingsRepo,
		audit:        auditLogger,
		logFile:      logFile,
	}
}

func (s *SystemController) Register(r *gin.RouterGroup) {
	r.GET("/status", s.Status)
	r.GET("/version", s.Version)
	r.GET("/update", s.CheckUpdate)
	r.POST("/update", s.StartUpdate)
	r.GET("/logs", s.Logs)
	r.GET("/settings", s.Settings)
	r.PUT("/settings/:key", s.SaveSetting)
	r.DELETE("/settings/:key", s.ResetSetting)
	r.DELETE("/settings", s.ResetAllSettings)
	r.POST("/settings/:key/reveal", s.RevealSetting)
	r.POST("/restart", s.Restart)
}

func (s *SystemController) Version(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"version": appversion.Installed(s.cfg.Update.VersionFile)})
}

type settingView struct {
	config.SettingDefinition
	Value       string `json:"value"`
	ActiveValue string `json:"active_value"`
	Source      string `json:"source"`
	Overridden  bool   `json:"overridden"`
	Pending     bool   `json:"pending_restart"`
	Error       string `json:"error,omitempty"`
}

func (s *SystemController) Settings(c *gin.Context) {
	views, errorsByKey, err := s.settingViews()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"db_settings_enabled": s.envCfg.DBSettingsEnabled,
		"settings":            views,
		"errors":              errorsByKey,
	})
}

func (s *SystemController) SaveSetting(c *gin.Context) {
	key := strings.ToUpper(strings.TrimSpace(c.Param("key")))
	definition, ok := config.FindSettingDefinition(key)
	if !ok || !definition.Editable {
		c.JSON(http.StatusBadRequest, gin.H{"error": "setting is not editable"})
		return
	}
	var request struct {
		Value string `json:"value"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	overrides, err := s.settingsRepo.GetMap()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	overrides[key] = request.Value
	_, validationErrors := config.ApplySettingOverrides(s.envCfg, overrides)
	if message := validationErrors[key]; message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return
	}
	if err := s.settingsRepo.Set(key, request.Value); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	for _, legacyKey := range definition.LegacyKeys {
		_ = s.settingsRepo.Delete(legacyKey)
	}
	s.auditSetting(c, "settings.updated", key, definition.Secret)
	c.JSON(http.StatusOK, gin.H{"status": "saved", "restart_required": definition.Restart, "configuration_error": validationErrors["_global"]})
}

func (s *SystemController) ResetSetting(c *gin.Context) {
	key := strings.ToUpper(strings.TrimSpace(c.Param("key")))
	definition, ok := config.FindSettingDefinition(key)
	if !ok || !definition.Editable {
		c.JSON(http.StatusBadRequest, gin.H{"error": "setting is not editable"})
		return
	}
	keys := append([]string{definition.Key}, definition.LegacyKeys...)
	if err := s.settingsRepo.Delete(keys...); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	s.auditSetting(c, "settings.reset", key, definition.Secret)
	c.JSON(http.StatusOK, gin.H{"status": "reset", "restart_required": definition.Restart})
}

func (s *SystemController) ResetAllSettings(c *gin.Context) {
	if err := s.settingsRepo.DeleteAll(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	s.auditSetting(c, "settings.reset_all", "*", true)
	c.JSON(http.StatusOK, gin.H{"status": "reset", "restart_required": true})
}

func (s *SystemController) RevealSetting(c *gin.Context) {
	key := strings.ToUpper(strings.TrimSpace(c.Param("key")))
	definition, ok := config.FindSettingDefinition(key)
	if !ok || !definition.Secret {
		c.JSON(http.StatusBadRequest, gin.H{"error": "setting is not a secret"})
		return
	}
	configured, _, err := s.configuredSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Header("Cache-Control", "no-store")
	s.auditSetting(c, "settings.secret_revealed", key, true)
	c.JSON(http.StatusOK, gin.H{"value": config.SettingValue(configured, key)})
}

func (s *SystemController) Restart(c *gin.Context) {
	if runtime.GOOS != "linux" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "restart is supported only on Linux"})
		return
	}
	systemdRun, err := exec.LookPath("systemd-run")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "systemd-run is unavailable"})
		return
	}
	unit := fmt.Sprintf("corvin-ui-restart-%d", time.Now().Unix())
	cmd := exec.Command(systemdRun, "--unit="+unit, "--collect", "--no-block", "--on-active=1s", "/usr/bin/systemctl", "restart", "corvin-ui")
	if output, err := cmd.CombinedOutput(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("cannot schedule restart: %v: %s", err, strings.TrimSpace(string(output)))})
		return
	}
	s.auditSetting(c, "panel.restart_scheduled", "corvin-ui", false)
	c.JSON(http.StatusAccepted, gin.H{"status": "restart_scheduled"})
}

func (s *SystemController) settingViews() ([]settingView, map[string]string, error) {
	configured, overrides, errorsByKey, err := s.configuredSettingsDetailed()
	if err != nil {
		return nil, nil, err
	}
	views := make([]settingView, 0, len(config.SettingDefinitions()))
	for _, definition := range config.SettingDefinitions() {
		_, overridden := settingOverride(overrides, definition)
		source := "env"
		if definition.Editable && overridden && s.envCfg.DBSettingsEnabled && errorsByKey[definition.Key] == "" && errorsByKey["_global"] == "" {
			source = "database"
		}
		value := config.SettingValue(configured, definition.Key)
		active := config.SettingValue(s.cfg, definition.Key)
		pending := value != active
		if definition.Secret {
			value, active = "********", "********"
		}
		views = append(views, settingView{SettingDefinition: definition, Value: value, ActiveValue: active, Source: source, Overridden: overridden, Pending: pending, Error: errorsByKey[definition.Key]})
	}
	return views, errorsByKey, nil
}

func (s *SystemController) configuredSettings() (config.Config, map[string]string, error) {
	configured, overrides, _, err := s.configuredSettingsDetailed()
	return configured, overrides, err
}

func (s *SystemController) configuredSettingsDetailed() (config.Config, map[string]string, map[string]string, error) {
	overrides, err := s.settingsRepo.GetMap()
	if err != nil {
		return config.Config{}, nil, nil, err
	}
	configured, errorsByKey := config.ApplySettingOverrides(s.envCfg, overrides)
	return configured, overrides, errorsByKey, nil
}

func settingOverride(values map[string]string, definition config.SettingDefinition) (string, bool) {
	if value, ok := values[definition.Key]; ok {
		return value, true
	}
	for _, key := range definition.LegacyKeys {
		if value, ok := values[key]; ok {
			return value, true
		}
	}
	return "", false
}

func (s *SystemController) auditSetting(c *gin.Context, action, key string, secret bool) {
	value := any(key)
	if secret {
		value = map[string]any{"key": key, "value": "<redacted>"}
	}
	_ = s.audit.Log(audit.Event{ActorType: audit.ActorAdmin, Action: action, EntityType: "setting", EntityID: audit.StringID(key), Status: audit.StatusSuccess, NewValue: value, IP: c.ClientIP(), UserAgent: c.Request.UserAgent()})
}

func (s *SystemController) Status(c *gin.Context) {
	rabbit := broker.Status()
	c.JSON(http.StatusOK, gin.H{
		"rabbitmq": gin.H{
			"ready":           rabbit.Ready,
			"error":           rabbit.Error,
			"updated_at":      rabbit.UpdatedAt,
			"host":            rabbitHost(s.cfg.RabbitMQ.URL),
			"result_queue":    s.cfg.RabbitMQ.ResultQueue,
			"events_exchange": s.cfg.RabbitMQ.EventsExchange,
			"events_queue":    s.cfg.RabbitMQ.EventsQueue,
		},
		"server_time": time.Now().UTC(),
	})
}

func (s *SystemController) CheckUpdate(c *gin.Context) {
	status, err := s.updater.Check(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadGateway, status)
		return
	}
	c.JSON(http.StatusOK, status)
}

func (s *SystemController) StartUpdate(c *gin.Context) {
	status, err := s.updater.Start(c.Request.Context())
	if err != nil {
		code := http.StatusBadRequest
		if strings.Contains(err.Error(), "schedule update") {
			code = http.StatusInternalServerError
		}
		c.JSON(code, gin.H{"error": err.Error(), "status": status})
		return
	}
	c.JSON(http.StatusAccepted, status)
}

func (s *SystemController) Logs(c *gin.Context) {
	lines := 300
	if requested, err := strconv.Atoi(c.DefaultQuery("lines", "300")); err == nil {
		lines = requested
	}
	if lines < 1 {
		lines = 1
	}
	if lines > 1000 {
		lines = 1000
	}

	content, err := tailFile(s.logFile, lines)
	if err != nil {
		code := http.StatusInternalServerError
		if errors.Is(err, os.ErrNotExist) {
			code = http.StatusNotFound
		}
		c.JSON(code, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"logs": content, "lines": lines, "updated_at": time.Now().UTC()})
}

func rabbitHost(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	if parsed.Port() != "" {
		return parsed.Hostname() + ":" + parsed.Port()
	}
	return parsed.Hostname()
}

func tailFile(path string, lineCount int) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	start := info.Size() - maxLogBytes
	if start < 0 {
		start = 0
	}
	if _, err := file.Seek(start, io.SeekStart); err != nil {
		return "", err
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}
	if start > 0 {
		if firstNewline := bytes.IndexByte(data, '\n'); firstNewline >= 0 {
			data = data[firstNewline+1:]
		}
	}
	allLines := strings.Split(strings.TrimRight(string(data), "\r\n"), "\n")
	if len(allLines) > lineCount {
		allLines = allLines[len(allLines)-lineCount:]
	}
	return strings.Join(allLines, "\n"), nil
}
