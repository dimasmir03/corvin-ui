package broker

import (
	"regexp"
	"strings"
	"sync"
	"time"
)

type HealthStatus struct {
	Ready     bool      `json:"ready"`
	Error     string    `json:"error,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

var (
	healthMu     sync.RWMutex
	healthStatus = HealthStatus{Error: "RabbitMQ is not initialized", UpdatedAt: time.Now().UTC()}
	amqpUserInfo = regexp.MustCompile(`(?i)(amqps?://)[^@\s]+@`)
)

func MarkReady() {
	healthMu.Lock()
	healthStatus = HealthStatus{Ready: true, UpdatedAt: time.Now().UTC()}
	healthMu.Unlock()
}

func MarkUnavailable(err error) {
	message := "RabbitMQ is unavailable"
	if err != nil {
		message = sanitizeHealthError(err.Error())
	}
	healthMu.Lock()
	healthStatus = HealthStatus{Error: message, UpdatedAt: time.Now().UTC()}
	healthMu.Unlock()
}

func Status() HealthStatus {
	healthMu.RLock()
	defer healthMu.RUnlock()
	result := healthStatus
	if !IsReady() {
		result.Ready = false
	} else if result.Error == "" {
		result.Ready = true
	}
	return result
}

func sanitizeHealthError(message string) string {
	message = amqpUserInfo.ReplaceAllString(message, "$1***@")
	message = strings.TrimSpace(message)
	if len(message) > 1000 {
		message = message[:1000] + "..."
	}
	return message
}
