package config

import "testing"

func settingsTestConfig() Config {
	return Config{
		HTTP:                  HTTPConfig{Addr: "127.0.0.1:8080"},
		Auth:                  AuthConfig{Mode: AuthModeNone},
		RabbitMQ:              RabbitMQConfig{URL: "amqps://env:secret@rabbit:5671/", ResultQueue: "env-results", EventsExchange: "env-events", EventsQueue: "env-events-panel", EventsRouting: "node.snapshot"},
		MinIO:                 MinIOConfig{Endpoint: "minio:9000", AccessKey: "access", SecretKey: "secret", Region: "us-east-1", Bucket: "env-bucket"},
		Defaults:              DefaultsConfig{AMQPExchangeComplaints: "complaints", AMQPExchangeUsers: "users", AMQPExchangeCommands: "commands", CertFile: "/cert", KeyFile: "/key", CAFile: "/ca"},
		Update:                UpdateConfig{Enabled: false, Repository: "dimasmir03/corvin-ui", VersionFile: "/version", WrapperPath: "/wrapper", LogFile: "/log"},
		DBSettingsEnabled:     true,
		OnlineCollectInterval: "30s",
	}
}

func TestApplySettingOverridesUsesDatabaseValue(t *testing.T) {
	base := settingsTestConfig()
	effective, errorsByKey := ApplySettingOverrides(base, map[string]string{"MINIO_BUCKET": "db-bucket"})
	if len(errorsByKey) != 0 {
		t.Fatalf("unexpected errors: %#v", errorsByKey)
	}
	if effective.MinIO.Bucket != "db-bucket" {
		t.Fatalf("expected database override, got %q", effective.MinIO.Bucket)
	}
}

func TestApplySettingOverridesFallsBackOnInvalidCombination(t *testing.T) {
	base := settingsTestConfig()
	effective, errorsByKey := ApplySettingOverrides(base, map[string]string{"MOBILE_API_ENABLED": "true"})
	if errorsByKey["_global"] == "" {
		t.Fatal("expected cross-field validation error")
	}
	if effective.Mobile.Enabled {
		t.Fatal("invalid database configuration must fall back to env")
	}
}

func TestApplySettingOverridesCanBeDisabled(t *testing.T) {
	base := settingsTestConfig()
	base.DBSettingsEnabled = false
	effective, _ := ApplySettingOverrides(base, map[string]string{"MINIO_BUCKET": "db-bucket"})
	if effective.MinIO.Bucket != "env-bucket" {
		t.Fatal("database override was applied while disabled")
	}
}
