package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func assertCORSHeaders(t *testing.T, h http.Header) {
	t.Helper()

	checks := map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type",
	}
	for k, want := range checks {
		if got := h.Get(k); got != want {
			t.Errorf("header %s: expected %q, got %q", k, want, got)
		}
	}
}

func TestCORS_OptionsPreflightAborts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORS())

	nextCalled := false
	r.OPTIONS("/api/contact", func(c *gin.Context) {
		nextCalled = true
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodOptions, "/api/contact", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, w.Code)
	}
	if nextCalled {
		t.Fatal("expected OPTIONS preflight to abort before reaching handler")
	}
	assertCORSHeaders(t, w.Header())
}

func TestCORS_AllowsMethods(t *testing.T) {
	methods := []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			r := gin.New()
			r.Use(CORS())

			nextCalled := false
			r.Handle(method, "/api/contact", func(c *gin.Context) {
				nextCalled = true
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(method, "/api/contact", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
			}
			if !nextCalled {
				t.Fatalf("expected %s request to reach handler", method)
			}
			assertCORSHeaders(t, w.Header())
		})
	}
}
