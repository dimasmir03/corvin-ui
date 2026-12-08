package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

const AuthModeNone = "none"

type Config struct {
	HTTP                  HTTPConfig
	Auth                  AuthConfig
	DB                    DBConfig
	RabbitMQ              RabbitMQConfig
	Telegram              TelegramConfig
	MinIO                 MinIOConfig
	Session               SessionConfig
	Mobile                MobileConfig
	Defaults              DefaultsConfig
	Update                UpdateConfig
	OnlineCollectInterval string
}

type HTTPConfig struct {
	Addr string
}

type AuthConfig struct {
	Mode string
}

type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

type RabbitMQConfig struct {
	URL            string
	ResultQueue    string
	EventsExchange string
	EventsQueue    string
	EventsRouting  string
}

type TelegramConfig struct {
	Enabled            bool
	Token              string
	AdminIDs           []int64
	MaintenanceEnabled bool
	ProxyURL           string
}

type MinIOConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	UseSSL    bool
	Region    string
	Bucket    string
}

type SessionConfig struct {
	Secret string
}

type MobileConfig struct {
	Enabled              bool
	JWTSecret            string
	AccessTTL            int
	RefreshTTLHours      int
	LoginTTLMinutes      int
	TelegramBotUsername  string
	PublicBaseURL        string
	ConnectivityCheckURL string
	MinAppVersion        string
	PaymentsURL          string
	SupportURL           string
	PrivacyURL           string
	TrustedProxies       []string
}

type DefaultsConfig struct {
	AMQPExchangeComplaints string
	AMQPExchangeUsers      string
	AMQPExchangeCommands   string
	CertFile               string
	KeyFile                string
	CAFile                 string
}

type UpdateConfig struct {
	Enabled     bool
	Repository  string
	VersionFile string
	WrapperPath string
	LogFile     string
}

func Load() (Config, error) {
	cfg := Config{
		HTTP: HTTPConfig{
			Addr: getEnv("HTTP_ADDR", "127.0.0.1:8080"),
		},
		Auth: AuthConfig{
			Mode: strings.ToLower(getEnv("AUTH_MODE", AuthModeNone)),
		},
		DB: DBConfig{
			Host:     getEnv("DB_HOST", "127.0.0.1"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "corvinvpn"),
			Password: getEnv("DB_PASSWORD", ""),
			Name:     getEnv("DB_NAME", "corvinvpn"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		RabbitMQ: RabbitMQConfig{
			URL:            getEnv("RABBITMQ_URL", ""),
			ResultQueue:    getEnv("RABBITMQ_RESULT_QUEUE", "corvin.job.results"),
			EventsExchange: getEnv("RABBITMQ_EVENTS_EXCHANGE", "corvin.agent.events"),
			EventsQueue:    getEnv("RABBITMQ_EVENTS_QUEUE", "corvin.agent.events.panel"),
			EventsRouting:  getEnv("RABBITMQ_EVENTS_ROUTING_KEY", "node.snapshot"),
		},
		Telegram: TelegramConfig{
			Enabled:            getEnvBool("TELEGRAM_ENABLED", false),
			Token:              getEnv("TELEGRAM_BOT_TOKEN", ""),
			AdminIDs:           getEnvInt64Slice("TELEGRAM_ADMIN_IDS"),
			MaintenanceEnabled: getEnvBool("TELEGRAM_MAINTENANCE_ENABLED", false),
			ProxyURL:           getEnv("TELEGRAM_PROXY_URL", ""),
		},
		MinIO: MinIOConfig{
			Endpoint:  getEnv("MINIO_ENDPOINT", "127.0.0.1:9000"),
			AccessKey: getEnv("MINIO_ACCESS_KEY", "corvinvpn"),
			SecretKey: getEnv("MINIO_SECRET_KEY", ""),
			UseSSL:    getEnvBool("MINIO_USE_SSL", false),
			Region:    getEnv("MINIO_REGION", "us-east-1"),
			Bucket:    getEnv("MINIO_BUCKET", "complaints"),
		},
		Session: SessionConfig{
			Secret: getEnv("SESSION_SECRET", ""),
		},
		Mobile: MobileConfig{
			Enabled:              getEnvBool("MOBILE_API_ENABLED", false),
			JWTSecret:            getEnv("MOBILE_JWT_SECRET", getEnv("SESSION_SECRET", "")),
			AccessTTL:            getEnvInt("MOBILE_ACCESS_TTL_SECONDS", 900),
			RefreshTTLHours:      getEnvInt("MOBILE_REFRESH_TTL_HOURS", 720),
			LoginTTLMinutes:      getEnvInt("MOBILE_LOGIN_TTL_MINUTES", 10),
			TelegramBotUsername:  strings.TrimPrefix(getEnv("MOBILE_TELEGRAM_BOT_USERNAME", ""), "@"),
			PublicBaseURL:        strings.TrimRight(getEnv("MOBILE_PUBLIC_BASE_URL", ""), "/"),
			ConnectivityCheckURL: getEnv("MOBILE_CONNECTIVITY_CHECK_URL", ""),
			MinAppVersion:        getEnv("MOBILE_MIN_APP_VERSION", "1.0.0"),
			PaymentsURL:          getEnv("MOBILE_PAYMENTS_URL", ""),
			SupportURL:           getEnv("MOBILE_SUPPORT_URL", ""),
			PrivacyURL:           getEnv("MOBILE_PRIVACY_URL", ""),
			TrustedProxies:       getEnvStringSlice("MOBILE_TRUSTED_PROXIES"),
		},
		Defaults: DefaultsConfig{
			AMQPExchangeComplaints: getEnv("AMQP_EXCHANGE_COMPLAINTS", "vpn.complaints"),
			AMQPExchangeUsers:      getEnv("AMQP_EXCHANGE_USERS", "vpn.users"),
			AMQPExchangeCommands:   getEnv("AMQP_EXCHANGE_COMMANDS", "corvin.job.commands"),
			CertFile:               getEnv("CERT_FILE", "/opt/corvin-ui/cert/cert.pem"),
			KeyFile:                getEnv("KEY_FILE", "/opt/corvin-ui/cert/key.pem"),
			CAFile:                 getEnv("CA_FILE", "/opt/corvin-ui/cert/ca.pem"),
		},
		Update: UpdateConfig{
			Enabled:     getEnvBool("PANEL_UPDATE_ENABLED", true),
			Repository:  getEnv("PANEL_UPDATE_REPOSITORY", "dimasmir03/corvin-ui"),
			VersionFile: getEnv("PANEL_UPDATE_VERSION_FILE", "/usr/local/corvin-ui/VERSION"),
			WrapperPath: getEnv("PANEL_UPDATE_WRAPPER", "/usr/bin/corvin-ui"),
			LogFile:     getEnv("PANEL_LOG_FILE", "/var/log/corvin-ui/vpnpanel.log"),
		},
		OnlineCollectInterval: getEnv("ONLINE_COLLECT_INTERVAL", "30s"),
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	if c.HTTP.Addr == "" {
		return fmt.Errorf("HTTP_ADDR is required")
	}

	if c.Auth.Mode == AuthModeNone && !isLoopbackAddr(c.HTTP.Addr) {
		return fmt.Errorf("AUTH_MODE=none requires HTTP_ADDR to bind only 127.0.0.1 or localhost, got %q", c.HTTP.Addr)
	}

	if c.Auth.Mode != AuthModeNone && c.Session.Secret == "" {
		return fmt.Errorf("SESSION_SECRET is required when AUTH_MODE=%s", c.Auth.Mode)
	}

	if c.Telegram.Enabled && strings.TrimSpace(c.Telegram.Token) == "" {
		return fmt.Errorf("TELEGRAM_BOT_TOKEN is required when TELEGRAM_ENABLED=true")
	}
	if c.Mobile.Enabled {
		if len(c.Mobile.JWTSecret) < 32 {
			return fmt.Errorf("MOBILE_JWT_SECRET (or SESSION_SECRET fallback) must contain at least 32 characters when MOBILE_API_ENABLED=true")
		}
		if c.Mobile.AccessTTL < 60 || c.Mobile.RefreshTTLHours < 1 || c.Mobile.LoginTTLMinutes < 1 {
			return fmt.Errorf("mobile token TTL values are invalid")
		}
		if strings.TrimSpace(c.Mobile.TelegramBotUsername) == "" {
			return fmt.Errorf("MOBILE_TELEGRAM_BOT_USERNAME is required when MOBILE_API_ENABLED=true")
		}
		if strings.TrimSpace(c.Mobile.ConnectivityCheckURL) == "" && strings.TrimSpace(c.Mobile.PublicBaseURL) == "" {
			return fmt.Errorf("MOBILE_PUBLIC_BASE_URL or MOBILE_CONNECTIVITY_CHECK_URL is required when MOBILE_API_ENABLED=true")
		}
	}
	if c.Update.Enabled {
		parts := strings.Split(c.Update.Repository, "/")
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
			return fmt.Errorf("PANEL_UPDATE_REPOSITORY must have owner/repository format")
		}
		if c.Update.VersionFile == "" || c.Update.WrapperPath == "" || c.Update.LogFile == "" {
			return fmt.Errorf("panel update paths must not be empty")
		}
	}

	return nil
}

func (c Config) DefaultSettings() map[string]string {
	return map[string]string{
		"amqp_exchange_complaints": c.Defaults.AMQPExchangeComplaints,
		"amqp_exchange_users":      c.Defaults.AMQPExchangeUsers,
		"amqp_exchange_commands":   c.Defaults.AMQPExchangeCommands,
		"minio_access_key":         c.MinIO.AccessKey,
		"minio_bucket":             c.MinIO.Bucket,
		"minio_endpoint":           c.MinIO.Endpoint,
		"minio_ssl":                strconv.FormatBool(c.MinIO.UseSSL),
		"minio_region":             c.MinIO.Region,
		"db_host":                  c.DB.Host,
		"db_port":                  strconv.Itoa(c.DB.Port),
		"db_user":                  c.DB.User,
		"db_name":                  c.DB.Name,
		"db_ssl_mode":              c.DB.SSLMode,
	}
}

func isLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}

	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}

	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getEnvInt64Slice(key string) []int64 {
	value := strings.TrimSpace(getEnv(key, ""))
	if value == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	result := make([]int64, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		parsed, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			continue
		}
		result = append(result, parsed)
	}
	return result
}

func getEnvStringSlice(key string) []string {
	value := strings.TrimSpace(getEnv(key, ""))
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			result = append(result, part)
		}
	}
	return result
}
