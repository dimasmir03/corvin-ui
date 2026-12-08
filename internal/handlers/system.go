package handlers

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
	"vpnpanel/internal/broker"
	"vpnpanel/internal/config"
	"vpnpanel/internal/service"

	"github.com/gin-gonic/gin"
)

const maxLogBytes int64 = 1024 * 1024

type SystemController struct {
	cfg     config.Config
	updater *service.UpdateService
	logFile string
}

func NewSystemController(cfg config.Config) *SystemController {
	logFile := cfg.Update.LogFile
	if logFile == "" {
		if runtime.GOOS == "windows" {
			logFile = "./vpnpanel.log"
		} else {
			logFile = "/var/log/corvin-ui/vpnpanel.log"
		}
	}
	return &SystemController{
		cfg:     cfg,
		updater: service.NewUpdateService(cfg.Update),
		logFile: logFile,
	}
}

func (s *SystemController) Register(r *gin.RouterGroup) {
	r.GET("/status", s.Status)
	r.GET("/update", s.CheckUpdate)
	r.POST("/update", s.StartUpdate)
	r.GET("/logs", s.Logs)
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
