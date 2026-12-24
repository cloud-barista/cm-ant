package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloud-barista/cm-ant/internal/config"
	"github.com/labstack/echo/v4"
)

func TestBasicAuthMiddleware(t *testing.T) {
	prev := config.AppConfig
	t.Cleanup(func() {
		config.AppConfig = prev
	})

	config.AppConfig.API.Auth.Enabled = true
	config.AppConfig.API.Auth.Username = "admin"
	config.AppConfig.API.Auth.Password = "s3cr3t"

	e := echo.New()
	setMiddleware(e)
	e.GET("/api/v1/test", func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})
	e.GET("/ant/readyz", func(c echo.Context) error {
		return c.String(http.StatusOK, "ready")
	})
	e.GET("/ant/swagger/index.html", func(c echo.Context) error {
		return c.String(http.StatusOK, "swagger")
	})

	t.Run("missing credentials returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("wrong credentials returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
		req.SetBasicAuth("admin", "wrong")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("valid credentials returns 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
		req.SetBasicAuth("admin", "s3cr3t")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("readyz skips auth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/ant/readyz", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("swagger skips auth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/ant/swagger/index.html", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})
}
