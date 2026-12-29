package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func newTestRateLimiter(limit int, window time.Duration, start time.Time) (*RateLimiter, *time.Time) {
	current := start
	rl := NewRateLimiter(limit, window)
	rl.now = func() time.Time { return current }
	rl.lastCleanup = current
	return rl, &current
}

func TestRateLimiter_AllowsUpToLimitAndBlocksExcess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl, now := newTestRateLimiter(5, time.Minute, time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))

	r := gin.New()
	r.Use(rl.Middleware())
	r.POST("/api/contact", func(c *gin.Context) {
		c.Status(http.StatusCreated)
	})

	for i := 1; i <= 5; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/contact", nil)
		req.RemoteAddr = "203.0.113.10:1234"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusCreated {
			t.Fatalf("request %d: expected %d, got %d", i, http.StatusCreated, w.Code)
		}
	}

	// 6th request within the same minute must be rejected.
	req := httptest.NewRequest(http.MethodPost, "/api/contact", nil)
	req.RemoteAddr = "203.0.113.10:1234"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("6th request: expected %d, got %d", http.StatusTooManyRequests, w.Code)
	}
	if got := w.Header().Get("Retry-After"); got != "60" {
		t.Fatalf("expected Retry-After header %q, got %q", "60", got)
	}

	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if body["error"] == "" {
		t.Fatal("expected non-empty error message in 429 response")
	}

	// Advance past the window; requests should succeed again.
	*now = now.Add(time.Minute)
	req = httptest.NewRequest(http.MethodPost, "/api/contact", nil)
	req.RemoteAddr = "203.0.113.10:1234"
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("after window reset: expected %d, got %d", http.StatusCreated, w.Code)
	}
}

func TestRateLimiter_SeparatesClientsByIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl, _ := newTestRateLimiter(5, time.Minute, time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))

	r := gin.New()
	r.Use(rl.Middleware())
	r.GET("/api/contact", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/contact", nil)
		req.RemoteAddr = "203.0.113.1:5000"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("client A request %d: expected %d, got %d", i+1, http.StatusOK, w.Code)
		}
	}

	// A different IP should still be allowed.
	req := httptest.NewRequest(http.MethodGet, "/api/contact", nil)
	req.RemoteAddr = "203.0.113.2:5000"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("client B request: expected %d, got %d", http.StatusOK, w.Code)
	}
}

func TestRateLimiter_SlidingWindowExpiresOldestOnly(t *testing.T) {
	rl, now := newTestRateLimiter(5, time.Minute, time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))

	// First request at t=0s.
	if ok, _ := rl.Allow("198.51.100.5"); !ok {
		t.Fatal("expected t=0s request to be allowed")
	}

	// Next 4 requests at t=30s.
	*now = now.Add(30 * time.Second)
	for i := 0; i < 4; i++ {
		if ok, _ := rl.Allow("198.51.100.5"); !ok {
			t.Fatalf("expected t=30s request %d to be allowed", i+1)
		}
	}

	// At t=45s, still 5 requests in the window; retryAfter should be 15s (oldest expires at t=60s).
	*now = now.Add(15 * time.Second)
	ok, retryAfter := rl.Allow("198.51.100.5")
	if ok {
		t.Fatal("expected t=45s request to be denied")
	}
	if retryAfter != 15*time.Second {
		t.Fatalf("expected retryAfter 15s, got %v", retryAfter)
	}

	// At t=60s, the t=0s request expires, opening exactly 1 slot.
	*now = now.Add(15 * time.Second)
	if ok, _ := rl.Allow("198.51.100.5"); !ok {
		t.Fatal("expected t=60s request to be allowed")
	}
	if ok, retryAfter := rl.Allow("198.51.100.5"); ok || retryAfter != 30*time.Second {
		t.Fatalf("expected second t=60s request denied with 30s retryAfter, got ok=%v retryAfter=%v", ok, retryAfter)
	}
}

func TestRateLimiter_CleansUpStaleIPs(t *testing.T) {
	rl, now := newTestRateLimiter(5, time.Minute, time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))

	if ok, _ := rl.Allow("192.0.2.1"); !ok {
		t.Fatal("expected request to be allowed")
	}
	if _, exists := rl.requests["192.0.2.1"]; !exists {
		t.Fatal("expected IP entry to be tracked")
	}

	*now = now.Add(time.Minute)
	if ok, _ := rl.Allow("192.0.2.2"); !ok {
		t.Fatal("expected request from second IP to be allowed")
	}
	if _, exists := rl.requests["192.0.2.1"]; exists {
		t.Fatal("expected stale IP entry to be cleaned up")
	}
}

func TestRateLimiter_WithCORSAllowsPreflightAndSetsHeadersOn429(t *testing.T) {
	gin.SetMode(gin.TestMode)
	origin := "http://localhost:5173"
	rl, _ := newTestRateLimiter(1, time.Minute, time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))

	r := gin.New()
	r.Use(CORS([]string{origin}))
	r.Use(rl.Middleware())
	r.POST("/api/contact", func(c *gin.Context) {
		c.Status(http.StatusCreated)
	})

	// Preflight should not consume rate limit quota.
	preflight := httptest.NewRequest(http.MethodOptions, "/api/contact", nil)
	preflight.Header.Set("Origin", origin)
	preflight.RemoteAddr = "203.0.113.99:1234"
	pw := httptest.NewRecorder()
	r.ServeHTTP(pw, preflight)
	if pw.Code != http.StatusNoContent {
		t.Fatalf("preflight: expected %d, got %d", http.StatusNoContent, pw.Code)
	}

	// First POST succeeds.
	req1 := httptest.NewRequest(http.MethodPost, "/api/contact", nil)
	req1.Header.Set("Origin", origin)
	req1.RemoteAddr = "203.0.113.99:1234"
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusCreated {
		t.Fatalf("first POST: expected %d, got %d", http.StatusCreated, w1.Code)
	}

	// Second POST is rate-limited and still includes CORS headers.
	req2 := httptest.NewRequest(http.MethodPost, "/api/contact", nil)
	req2.Header.Set("Origin", origin)
	req2.RemoteAddr = "203.0.113.99:1234"
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusTooManyRequests {
		t.Fatalf("second POST: expected %d, got %d", http.StatusTooManyRequests, w2.Code)
	}
	if got := w2.Header().Get("Access-Control-Allow-Origin"); got != origin {
		t.Fatalf("expected Access-Control-Allow-Origin %q on 429, got %q", origin, got)
	}
}
