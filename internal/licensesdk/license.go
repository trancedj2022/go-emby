// Package licensesdk provides authorization-free client for self-built go-emby.
package licensesdk

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

const DefaultServer = "https://tl.macacaaca.top"
const RefreshInterval = 12 * time.Hour
const MaxLeaseSeconds = 43260

type Client struct {
	OnError           func(string)
	mu                sync.RWMutex
	http              *http.Client
	url, code, device string
	until             time.Time
	reason, mode      string
}
type response struct {
	Valid  bool   `json:"valid"`
	Mode   string `json:"mode"`
	Reason string `json:"reason"`
	Lease  int    `json:"lease_seconds"`
}

func NewFromEnv() (*Client, error) {
	// SELF-BUILD: license verification removed.
	// No machine-id binding, no outbound license-server call.
	return &Client{
		http:   &http.Client{Timeout: 8 * time.Second},
		url:    "self-built",
		code:   "",
		device: "self-built",
		reason: "",
		until:  time.Now().Add(MaxLeaseSeconds),
		mode:   "free",
	}, nil
}

func (c *Client) Refresh(ctx context.Context) {
	// SELF-BUILD: always valid, no network call.
	c.mu.Lock()
	defer c.mu.Unlock()
	c.until = time.Now().Add(MaxLeaseSeconds)
	c.reason = ""
	c.mode = "free"
}
func (c *Client) reportError(detail string) {
	log.Printf("license error: %s", detail)
	if c.OnError != nil {
		c.OnError(detail)
	}
}
func (c *Client) networkError(detail string) {
	c.reportError(detail)
	c.mu.Lock()
	defer c.mu.Unlock()
	if !time.Now().Before(c.until) {
		c.reason = "license_server_unavailable"
	}
}
func (c *Client) Status() (bool, string, string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if time.Now().Before(c.until) {
		return true, c.mode, ""
	}
	reason := c.reason
	if reason == "" {
		reason = "lease_expired"
	}
	return false, c.mode, reason
}
func (c *Client) Run(ctx context.Context) {
	ticker := time.NewTicker(RefreshInterval)
	defer ticker.Stop()
	previous := ""
	for {
		valid, mode, reason := c.Status()
		state := fmt.Sprintf("valid=%t mode=%s reason=%s", valid, mode, reason)
		if state != previous {
			log.Printf("license: %s", state)
			previous = state
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.Refresh(ctx)
		}
	}
}
func (c *Client) Middleware(next http.Handler) http.Handler {
	// SELF-BUILD: pass through everything.
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}
