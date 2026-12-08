package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type SettingDefinition struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Group       string   `json:"group"`
	Type        string   `json:"type"`
	Description string   `json:"description,omitempty"`
	Secret      bool     `json:"secret"`
	Editable    bool     `json:"editable"`
	Restart     bool     `json:"restart_required"`
	LegacyKeys  []string `json:"-"`
}

func SettingDefinitions() []SettingDefinition {
	return []SettingDefinition{
		{Key: "HTTP_ADDR", Label: "HTTP address", Group: "Panel", Type: "text", Editable: false, Restart: true},
		{Key: "AUTH_MODE", Label: "Authentication mode", Group: "Panel", Type: "text", Editable: false, Restart: true},
		{Key: "DB_SETTINGS_ENABLED", Label: "Database overrides enabled", Group: "Panel", Type: "boolean", Editable: false, Restart: true},
		{Key: "SESSION_SECRET", Label: "Session secret", Group: "Panel", Type: "password", Secret: true, Editable: false, Restart: true},
		{Key: "ONLINE_COLLECT_INTERVAL", Label: "Online collection interval", Group: "Panel", Type: "duration", Editable: true, Restart: true},
		{Key: "DB_HOST", Label: "Database host", Group: "Database", Type: "text", Editable: false, Restart: true, LegacyKeys: []string{"db_host"}},
		{Key: "DB_PORT", Label: "Database port", Group: "Database", Type: "number", Editable: false, Restart: true, LegacyKeys: []string{"db_port"}},
		{Key: "DB_USER", Label: "Database user", Group: "Database", Type: "text", Editable: false, Restart: true, LegacyKeys: []string{"db_user"}},
		{Key: "DB_PASSWORD", Label: "Database password", Group: "Database", Type: "password", Secret: true, Editable: false, Restart: true},
		{Key: "DB_NAME", Label: "Database name", Group: "Database", Type: "text", Editable: false, Restart: true, LegacyKeys: []string{"db_name"}},
		{Key: "DB_SSLMODE", Label: "Database SSL mode", Group: "Database", Type: "text", Editable: false, Restart: true, LegacyKeys: []string{"db_ssl_mode"}},
		{Key: "RABBITMQ_URL", Label: "RabbitMQ URL", Group: "RabbitMQ", Type: "password", Secret: true, Editable: true, Restart: true, LegacyKeys: []string{"amqp_url"}},
		{Key: "AMQP_EXCHANGE_COMPLAINTS", Label: "Complaints exchange", Group: "RabbitMQ", Type: "text", Editable: true, Restart: true, LegacyKeys: []string{"amqp_exchange_complaints"}},
		{Key: "AMQP_EXCHANGE_USERS", Label: "Users exchange", Group: "RabbitMQ", Type: "text", Editable: true, Restart: true, LegacyKeys: []string{"amqp_exchange_users"}},
		{Key: "AMQP_EXCHANGE_COMMANDS", Label: "Commands exchange", Group: "RabbitMQ", Type: "text", Editable: true, Restart: true, LegacyKeys: []string{"amqp_exchange_commands"}},
		{Key: "RABBITMQ_RESULT_QUEUE", Label: "Result queue", Group: "RabbitMQ", Type: "text", Editable: true, Restart: true},
		{Key: "RABBITMQ_EVENTS_EXCHANGE", Label: "Events exchange", Group: "RabbitMQ", Type: "text", Editable: true, Restart: true},
		{Key: "RABBITMQ_EVENTS_QUEUE", Label: "Events queue", Group: "RabbitMQ", Type: "text", Editable: true, Restart: true},
		{Key: "RABBITMQ_EVENTS_ROUTING_KEY", Label: "Events routing key", Group: "RabbitMQ", Type: "text", Editable: true, Restart: true},
		{Key: "CERT_FILE", Label: "Client certificate", Group: "RabbitMQ", Type: "text", Editable: true, Restart: true, LegacyKeys: []string{"cert_file"}},
		{Key: "KEY_FILE", Label: "Client private key", Group: "RabbitMQ", Type: "text", Editable: true, Restart: true, LegacyKeys: []string{"key_file"}},
		{Key: "CA_FILE", Label: "CA certificate", Group: "RabbitMQ", Type: "text", Editable: true, Restart: true, LegacyKeys: []string{"ca_file"}},
		{Key: "MINIO_ENDPOINT", Label: "Endpoint", Group: "MinIO", Type: "text", Editable: true, Restart: true, LegacyKeys: []string{"minio_endpoint"}},
		{Key: "MINIO_ACCESS_KEY", Label: "Access key", Group: "MinIO", Type: "text", Editable: true, Restart: true, LegacyKeys: []string{"minio_access_key"}},
		{Key: "MINIO_SECRET_KEY", Label: "Secret key", Group: "MinIO", Type: "password", Secret: true, Editable: true, Restart: true},
		{Key: "MINIO_USE_SSL", Label: "Use SSL", Group: "MinIO", Type: "boolean", Editable: true, Restart: true, LegacyKeys: []string{"minio_ssl"}},
		{Key: "MINIO_REGION", Label: "Region", Group: "MinIO", Type: "text", Editable: true, Restart: true, LegacyKeys: []string{"minio_region"}},
		{Key: "MINIO_BUCKET", Label: "Bucket", Group: "MinIO", Type: "text", Editable: true, Restart: true, LegacyKeys: []string{"minio_bucket"}},
		{Key: "TELEGRAM_ENABLED", Label: "Enabled", Group: "Telegram", Type: "boolean", Editable: true, Restart: true},
		{Key: "TELEGRAM_BOT_TOKEN", Label: "Bot token", Group: "Telegram", Type: "password", Secret: true, Editable: true, Restart: true},
		{Key: "TELEGRAM_ADMIN_IDS", Label: "Admin IDs", Group: "Telegram", Type: "text", Editable: true, Restart: true, Description: "Comma-separated Telegram IDs"},
		{Key: "TELEGRAM_MAINTENANCE_ENABLED", Label: "Maintenance enabled", Group: "Telegram", Type: "boolean", Editable: true, Restart: true},
		{Key: "TELEGRAM_PROXY_URL", Label: "Proxy URL", Group: "Telegram", Type: "password", Secret: true, Editable: true, Restart: true},
		{Key: "MOBILE_API_ENABLED", Label: "Mobile API enabled", Group: "Mobile API", Type: "boolean", Editable: true, Restart: true},
		{Key: "MOBILE_JWT_SECRET", Label: "JWT signing secret", Group: "Mobile API", Type: "password", Secret: true, Editable: true, Restart: true},
		{Key: "MOBILE_ACCESS_TTL_SECONDS", Label: "Access token TTL, seconds", Group: "Mobile API", Type: "number", Editable: true, Restart: true},
		{Key: "MOBILE_REFRESH_TTL_HOURS", Label: "Refresh token TTL, hours", Group: "Mobile API", Type: "number", Editable: true, Restart: true},
		{Key: "MOBILE_LOGIN_TTL_MINUTES", Label: "Login TTL, minutes", Group: "Mobile API", Type: "number", Editable: true, Restart: true},
		{Key: "MOBILE_TELEGRAM_BOT_USERNAME", Label: "Telegram bot username", Group: "Mobile API", Type: "text", Editable: true, Restart: true},
		{Key: "MOBILE_PUBLIC_BASE_URL", Label: "Public API URL", Group: "Mobile API", Type: "text", Editable: true, Restart: true},
		{Key: "MOBILE_CONNECTIVITY_CHECK_URL", Label: "Connectivity check URL", Group: "Mobile API", Type: "text", Editable: true, Restart: true},
		{Key: "MOBILE_MIN_APP_VERSION", Label: "Minimum app version", Group: "Mobile API", Type: "text", Editable: true, Restart: true},
		{Key: "MOBILE_PAYMENTS_URL", Label: "Payments URL", Group: "Mobile API", Type: "text", Editable: true, Restart: true},
		{Key: "MOBILE_SUPPORT_URL", Label: "Support URL", Group: "Mobile API", Type: "text", Editable: true, Restart: true},
		{Key: "MOBILE_PRIVACY_URL", Label: "Privacy URL", Group: "Mobile API", Type: "text", Editable: true, Restart: true},
		{Key: "MOBILE_TRUSTED_PROXIES", Label: "Trusted proxy CIDRs", Group: "Mobile API", Type: "text", Editable: true, Restart: true},
		{Key: "PANEL_UPDATE_ENABLED", Label: "Updates from panel", Group: "Updates", Type: "boolean", Editable: true, Restart: true},
		{Key: "PANEL_UPDATE_REPOSITORY", Label: "GitHub repository", Group: "Updates", Type: "text", Editable: true, Restart: true},
		{Key: "RABBITMQ_CONTAINER_URL", Label: "RabbitMQ container URL", Group: "Infrastructure", Type: "password", Secret: true, Editable: false, Restart: true},
		{Key: "RABBITMQ_USER", Label: "RabbitMQ container user", Group: "Infrastructure", Type: "text", Editable: false, Restart: true},
		{Key: "RABBITMQ_PASSWORD", Label: "RabbitMQ container password", Group: "Infrastructure", Type: "password", Secret: true, Editable: false, Restart: true},
		{Key: "BASE_URL", Label: "Local base URL", Group: "Infrastructure", Type: "text", Editable: false, Restart: true},
		{Key: "CORVIN_UI_ENV_FILE", Label: "Environment file", Group: "Infrastructure", Type: "text", Editable: false, Restart: true},
		{Key: "PANEL_UPDATE_VERSION_FILE", Label: "Version file", Group: "Infrastructure", Type: "text", Editable: false, Restart: true},
		{Key: "PANEL_UPDATE_WRAPPER", Label: "CLI wrapper", Group: "Infrastructure", Type: "text", Editable: false, Restart: true},
		{Key: "PANEL_LOG_FILE", Label: "Panel log file", Group: "Infrastructure", Type: "text", Editable: false, Restart: true},
	}
}

func FindSettingDefinition(key string) (SettingDefinition, bool) {
	for _, definition := range SettingDefinitions() {
		if definition.Key == key {
			return definition, true
		}
	}
	return SettingDefinition{}, false
}

func ApplySettingOverrides(base Config, values map[string]string) (Config, map[string]string) {
	effective := base
	errorsByKey := map[string]string{}
	if !base.DBSettingsEnabled {
		return effective, errorsByKey
	}
	for _, definition := range SettingDefinitions() {
		if !definition.Editable {
			continue
		}
		value, ok := overrideValue(values, definition)
		if !ok {
			continue
		}
		if err := applySetting(&effective, definition.Key, value); err != nil {
			errorsByKey[definition.Key] = err.Error()
		}
	}
	if err := effective.Validate(); err != nil {
		errorsByKey["_global"] = err.Error()
		return base, errorsByKey
	}
	return effective, errorsByKey
}

func overrideValue(values map[string]string, definition SettingDefinition) (string, bool) {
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

func SettingValue(cfg Config, key string) string {
	switch key {
	case "HTTP_ADDR":
		return cfg.HTTP.Addr
	case "AUTH_MODE":
		return cfg.Auth.Mode
	case "DB_SETTINGS_ENABLED":
		return strconv.FormatBool(cfg.DBSettingsEnabled)
	case "SESSION_SECRET":
		return cfg.Session.Secret
	case "ONLINE_COLLECT_INTERVAL":
		return cfg.OnlineCollectInterval
	case "DB_HOST":
		return cfg.DB.Host
	case "DB_PORT":
		return strconv.Itoa(cfg.DB.Port)
	case "DB_USER":
		return cfg.DB.User
	case "DB_PASSWORD":
		return cfg.DB.Password
	case "DB_NAME":
		return cfg.DB.Name
	case "DB_SSLMODE":
		return cfg.DB.SSLMode
	case "RABBITMQ_URL":
		return cfg.RabbitMQ.URL
	case "AMQP_EXCHANGE_COMPLAINTS":
		return cfg.Defaults.AMQPExchangeComplaints
	case "AMQP_EXCHANGE_USERS":
		return cfg.Defaults.AMQPExchangeUsers
	case "AMQP_EXCHANGE_COMMANDS":
		return cfg.Defaults.AMQPExchangeCommands
	case "RABBITMQ_RESULT_QUEUE":
		return cfg.RabbitMQ.ResultQueue
	case "RABBITMQ_EVENTS_EXCHANGE":
		return cfg.RabbitMQ.EventsExchange
	case "RABBITMQ_EVENTS_QUEUE":
		return cfg.RabbitMQ.EventsQueue
	case "RABBITMQ_EVENTS_ROUTING_KEY":
		return cfg.RabbitMQ.EventsRouting
	case "CERT_FILE":
		return cfg.Defaults.CertFile
	case "KEY_FILE":
		return cfg.Defaults.KeyFile
	case "CA_FILE":
		return cfg.Defaults.CAFile
	case "MINIO_ENDPOINT":
		return cfg.MinIO.Endpoint
	case "MINIO_ACCESS_KEY":
		return cfg.MinIO.AccessKey
	case "MINIO_SECRET_KEY":
		return cfg.MinIO.SecretKey
	case "MINIO_USE_SSL":
		return strconv.FormatBool(cfg.MinIO.UseSSL)
	case "MINIO_REGION":
		return cfg.MinIO.Region
	case "MINIO_BUCKET":
		return cfg.MinIO.Bucket
	case "TELEGRAM_ENABLED":
		return strconv.FormatBool(cfg.Telegram.Enabled)
	case "TELEGRAM_BOT_TOKEN":
		return cfg.Telegram.Token
	case "TELEGRAM_ADMIN_IDS":
		return joinInt64(cfg.Telegram.AdminIDs)
	case "TELEGRAM_MAINTENANCE_ENABLED":
		return strconv.FormatBool(cfg.Telegram.MaintenanceEnabled)
	case "TELEGRAM_PROXY_URL":
		return cfg.Telegram.ProxyURL
	case "MOBILE_API_ENABLED":
		return strconv.FormatBool(cfg.Mobile.Enabled)
	case "MOBILE_JWT_SECRET":
		return cfg.Mobile.JWTSecret
	case "MOBILE_ACCESS_TTL_SECONDS":
		return strconv.Itoa(cfg.Mobile.AccessTTL)
	case "MOBILE_REFRESH_TTL_HOURS":
		return strconv.Itoa(cfg.Mobile.RefreshTTLHours)
	case "MOBILE_LOGIN_TTL_MINUTES":
		return strconv.Itoa(cfg.Mobile.LoginTTLMinutes)
	case "MOBILE_TELEGRAM_BOT_USERNAME":
		return cfg.Mobile.TelegramBotUsername
	case "MOBILE_PUBLIC_BASE_URL":
		return cfg.Mobile.PublicBaseURL
	case "MOBILE_CONNECTIVITY_CHECK_URL":
		return cfg.Mobile.ConnectivityCheckURL
	case "MOBILE_MIN_APP_VERSION":
		return cfg.Mobile.MinAppVersion
	case "MOBILE_PAYMENTS_URL":
		return cfg.Mobile.PaymentsURL
	case "MOBILE_SUPPORT_URL":
		return cfg.Mobile.SupportURL
	case "MOBILE_PRIVACY_URL":
		return cfg.Mobile.PrivacyURL
	case "MOBILE_TRUSTED_PROXIES":
		return strings.Join(cfg.Mobile.TrustedProxies, ",")
	case "PANEL_UPDATE_ENABLED":
		return strconv.FormatBool(cfg.Update.Enabled)
	case "PANEL_UPDATE_REPOSITORY":
		return cfg.Update.Repository
	case "PANEL_UPDATE_VERSION_FILE":
		return cfg.Update.VersionFile
	case "PANEL_UPDATE_WRAPPER":
		return cfg.Update.WrapperPath
	case "PANEL_LOG_FILE":
		return cfg.Update.LogFile
	default:
		return os.Getenv(key)
	}
}

func applySetting(cfg *Config, key, value string) error {
	boolValue := func() (bool, error) { return strconv.ParseBool(strings.TrimSpace(value)) }
	intValue := func() (int, error) { return strconv.Atoi(strings.TrimSpace(value)) }
	require := func() error {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("value must not be empty")
		}
		return nil
	}
	switch key {
	case "ONLINE_COLLECT_INTERVAL":
		if _, err := time.ParseDuration(value); err != nil {
			return err
		}
		cfg.OnlineCollectInterval = value
	case "RABBITMQ_URL":
		parsed, err := url.Parse(value)
		if err != nil || (parsed.Scheme != "amqp" && parsed.Scheme != "amqps") || parsed.Hostname() == "" {
			return fmt.Errorf("must be a valid amqp or amqps URL")
		}
		cfg.RabbitMQ.URL = value
	case "AMQP_EXCHANGE_COMPLAINTS":
		if err := require(); err != nil {
			return err
		}
		cfg.Defaults.AMQPExchangeComplaints = value
	case "AMQP_EXCHANGE_USERS":
		if err := require(); err != nil {
			return err
		}
		cfg.Defaults.AMQPExchangeUsers = value
	case "AMQP_EXCHANGE_COMMANDS":
		if err := require(); err != nil {
			return err
		}
		cfg.Defaults.AMQPExchangeCommands = value
	case "RABBITMQ_RESULT_QUEUE":
		if err := require(); err != nil {
			return err
		}
		cfg.RabbitMQ.ResultQueue = value
	case "RABBITMQ_EVENTS_EXCHANGE":
		if err := require(); err != nil {
			return err
		}
		cfg.RabbitMQ.EventsExchange = value
	case "RABBITMQ_EVENTS_QUEUE":
		if err := require(); err != nil {
			return err
		}
		cfg.RabbitMQ.EventsQueue = value
	case "RABBITMQ_EVENTS_ROUTING_KEY":
		if err := require(); err != nil {
			return err
		}
		cfg.RabbitMQ.EventsRouting = value
	case "CERT_FILE":
		if err := require(); err != nil {
			return err
		}
		cfg.Defaults.CertFile = value
	case "KEY_FILE":
		if err := require(); err != nil {
			return err
		}
		cfg.Defaults.KeyFile = value
	case "CA_FILE":
		if err := require(); err != nil {
			return err
		}
		cfg.Defaults.CAFile = value
	case "MINIO_ENDPOINT":
		if err := require(); err != nil {
			return err
		}
		cfg.MinIO.Endpoint = value
	case "MINIO_ACCESS_KEY":
		if err := require(); err != nil {
			return err
		}
		cfg.MinIO.AccessKey = value
	case "MINIO_SECRET_KEY":
		if err := require(); err != nil {
			return err
		}
		cfg.MinIO.SecretKey = value
	case "MINIO_USE_SSL":
		parsed, err := boolValue()
		if err != nil {
			return err
		}
		cfg.MinIO.UseSSL = parsed
	case "MINIO_REGION":
		cfg.MinIO.Region = value
	case "MINIO_BUCKET":
		if err := require(); err != nil {
			return err
		}
		cfg.MinIO.Bucket = value
	case "TELEGRAM_ENABLED":
		parsed, err := boolValue()
		if err != nil {
			return err
		}
		cfg.Telegram.Enabled = parsed
	case "TELEGRAM_BOT_TOKEN":
		cfg.Telegram.Token = value
	case "TELEGRAM_ADMIN_IDS":
		parsed, err := parseInt64List(value)
		if err != nil {
			return err
		}
		cfg.Telegram.AdminIDs = parsed
	case "TELEGRAM_MAINTENANCE_ENABLED":
		parsed, err := boolValue()
		if err != nil {
			return err
		}
		cfg.Telegram.MaintenanceEnabled = parsed
	case "TELEGRAM_PROXY_URL":
		cfg.Telegram.ProxyURL = value
	case "MOBILE_API_ENABLED":
		parsed, err := boolValue()
		if err != nil {
			return err
		}
		cfg.Mobile.Enabled = parsed
	case "MOBILE_JWT_SECRET":
		if len(value) < 32 {
			return fmt.Errorf("must contain at least 32 characters")
		}
		cfg.Mobile.JWTSecret = value
	case "MOBILE_ACCESS_TTL_SECONDS":
		parsed, err := intValue()
		if err != nil || parsed < 60 {
			return fmt.Errorf("must be at least 60")
		}
		cfg.Mobile.AccessTTL = parsed
	case "MOBILE_REFRESH_TTL_HOURS":
		parsed, err := intValue()
		if err != nil || parsed < 1 {
			return fmt.Errorf("must be at least 1")
		}
		cfg.Mobile.RefreshTTLHours = parsed
	case "MOBILE_LOGIN_TTL_MINUTES":
		parsed, err := intValue()
		if err != nil || parsed < 1 {
			return fmt.Errorf("must be at least 1")
		}
		cfg.Mobile.LoginTTLMinutes = parsed
	case "MOBILE_TELEGRAM_BOT_USERNAME":
		cfg.Mobile.TelegramBotUsername = strings.TrimPrefix(strings.TrimSpace(value), "@")
	case "MOBILE_PUBLIC_BASE_URL":
		cfg.Mobile.PublicBaseURL = strings.TrimRight(value, "/")
	case "MOBILE_CONNECTIVITY_CHECK_URL":
		cfg.Mobile.ConnectivityCheckURL = value
	case "MOBILE_MIN_APP_VERSION":
		cfg.Mobile.MinAppVersion = value
	case "MOBILE_PAYMENTS_URL":
		cfg.Mobile.PaymentsURL = value
	case "MOBILE_SUPPORT_URL":
		cfg.Mobile.SupportURL = value
	case "MOBILE_PRIVACY_URL":
		cfg.Mobile.PrivacyURL = value
	case "MOBILE_TRUSTED_PROXIES":
		parsed, err := parseCIDRs(value)
		if err != nil {
			return err
		}
		cfg.Mobile.TrustedProxies = parsed
	case "PANEL_UPDATE_ENABLED":
		parsed, err := boolValue()
		if err != nil {
			return err
		}
		cfg.Update.Enabled = parsed
	case "PANEL_UPDATE_REPOSITORY":
		parts := strings.Split(value, "/")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return fmt.Errorf("must have owner/repository format")
		}
		cfg.Update.Repository = value
	default:
		return fmt.Errorf("setting is not editable")
	}
	return nil
}

func parseInt64List(value string) ([]int64, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	result := []int64{}
	for _, raw := range strings.Split(value, ",") {
		parsed, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid ID %q", raw)
		}
		result = append(result, parsed)
	}
	return result, nil
}

func parseCIDRs(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	result := []string{}
	for _, raw := range strings.Split(value, ",") {
		raw = strings.TrimSpace(raw)
		if _, _, err := net.ParseCIDR(raw); err != nil {
			return nil, fmt.Errorf("invalid CIDR %q", raw)
		}
		result = append(result, raw)
	}
	return result, nil
}

func joinInt64(values []int64) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, strconv.FormatInt(value, 10))
	}
	return strings.Join(parts, ",")
}
