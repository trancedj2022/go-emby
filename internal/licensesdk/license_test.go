package licensesdk

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Self-built builds ship without license verification.
// These tests lock that behaviour in so the CI suite stays green.

func TestSelfBuildAlwaysAuthorized(t *testing.T) {
	c, err := NewFromEnv()
	if err != nil {
		t.Fatalf("NewFromEnv must not require machine-id or env: %v", err)
	}
	if ok, mode, reason := c.Status(); !ok || mode != "free" || reason != "" {
		t.Fatalf("want (true, free, \"\"), got (%t, %q, %q)", ok, mode, reason)
	}
	c.Refresh(context.Background())
	if ok, mode, _ := c.Status(); !ok || mode != "free" {
		t.Fatal("Refresh must keep the service authorized")
	}
	if time.Until(c.until) <= 0 {
		t.Fatal("lease must be in the future")
	}
}

func TestMiddlewarePassesThroughEveryPath(t *testing.T) {
	c, err := NewFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	called := false
	h := c.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, path := range []string{"/", "/Items", "/health", "/license/status", "/emby/Items", "/web/index.html"} {
		called = false
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusNoContent || !called {
			t.Fatalf("%s: want 204 + handler called, got %d called=%t", path, w.Code, called)
		}
	}
}

func TestExpiredLeaseIsRenewed(t *testing.T) {
	c, err := NewFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	c.until = time.Now().Add(-time.Hour) // simulate an expired lease
	c.Refresh(context.Background())      // background loop renews it
	if ok, _, _ := c.Status(); !ok {
		t.Fatal("self-built service must never fall into unauthorized state")
	}
}
