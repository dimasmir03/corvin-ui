package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestNodeAndServerRouteRegistrationDoesNotPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	api := r.Group("/api")
	NewNodesController(nil).Register(api.Group("/nodes"))
	NewServersController(nil, nil).Register(api.Group("/servers"))
	NewVpnController(nil, nil).Register(api.Group("/vpn"))
}

func TestPanelSystemPagesRender(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	NewPanelController().Register(r.Group("/panel"))

	for _, path := range []string{"/panel/mobile", "/panel/settings", "/panel/logs"} {
		recorder := httptest.NewRecorder()
		r.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d: %s", path, recorder.Code, recorder.Body.String())
		}
	}
}
