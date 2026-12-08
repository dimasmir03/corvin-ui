package app

import (
	"fmt"
	"io/fs"
	"net/http"
	"sync/atomic"
	"time"
	ui "vpnpanel/internal"
	"vpnpanel/internal/handlers"
	"vpnpanel/internal/logger"
	"vpnpanel/internal/middleware"

	nice "github.com/ekyoung/gin-nice-recovery"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
)

func (s *Server) Routes() *gin.Engine {
	r := gin.New()

	r.Use(gin.LoggerWithWriter(logger.Writer()))
	r.Use(httpBusinessLogger())
	r.Use(nice.Recovery(recoveryHandler))
	r.Use(cors.Default())

	s.initSessionStore()

	r.GET("/health", s.Health)
	r.GET("/ready", s.Ready)
	if s.Config.Mobile.Enabled && s.MobileController != nil {
		s.MobileController.Register(r.Group("/api/mobile/v1"))
	}

	if err := mountStatic(r); err != nil {
		logger.Printf("WARN: failed to mount static files: %v", err)
	}

	// public routes
	r.GET("/login", handlers.LoginPage)
	r.POST("/login", handlers.LoginHandler)

	// protected routes
	auth := r.Group("/")
	auth.Use(middleware.RequireAuth)

	auth.GET("/", func(ctx *gin.Context) {
		ctx.Redirect(http.StatusFound, "/panel")
	})

	// ==== Panel routes ====
	panel := auth.Group("/panel")
	s.PanelController.Register(panel)

	api := auth.Group("/api")

	s.ServersController.Register(api.Group("/servers"))
	s.UserController.Register(api.Group("/users"))
	s.VpnController.Register(api.Group("/vpn"))
	s.TelegramController.Register(api.Group("/telegram"))
	s.ComplaintsController.Register(api.Group("/complaints"))
	s.MediaController.Register(api.Group("/media"))
	s.NodesController.Register(api.Group("/nodes"))
	if s.SystemController != nil {
		s.SystemController.Register(api.Group("/system"))
	}

	return r
}

var httpRequestSeq uint64

func httpBusinessLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = fmt.Sprintf("http-%d-%d", time.Now().UnixNano(), atomic.AddUint64(&httpRequestSeq, 1))
		}
		c.Set("request_id", requestID)
		c.Writer.Header().Set("X-Request-ID", requestID)
		logger.Info("http request received", "component", "http_api", "operation", "request", "request_id", requestID, "method", c.Request.Method, "path", c.FullPath(), "raw_path", c.Request.URL.Path)
		c.Next()
		logger.Info("http response sent", "component", "http_api", "operation", "response", "request_id", requestID, "method", c.Request.Method, "path", c.FullPath(), "raw_path", c.Request.URL.Path, "status_code", c.Writer.Status(), "duration_ms", time.Since(started).Milliseconds(), "reason", httpFinishReason(c.Writer.Status()))
	}
}

func httpFinishReason(status int) string {
	if status >= 500 {
		return "server_error"
	}
	if status >= 400 {
		return "client_error"
	}
	return "success"
}

func mountStatic(r *gin.Engine) error {
	staticFS, err := fs.Sub(ui.StaticFS, "static")
	if err != nil {
		return err
	}

	r.StaticFS("/static", http.FS(staticFS))
	return nil
}

func (s *Server) initSessionStore() {
	store := sessions.NewCookieStore([]byte(s.Config.Session.Secret))
	middleware.Store = store
	middleware.AuthMode = s.Config.Auth.Mode
	handlers.Store = store
}

func recoveryHandler(c *gin.Context, err interface{}) {
	c.HTML(500, "error.tmpl", gin.H{
		"title": "Error",
		"err":   err,
	})
}

func defaultCORS() gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins:     []string{"http://*", "https://*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposeHeaders:    []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	})
}
