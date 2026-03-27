package mlb

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestClient_DoSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"teams":[]}`)
	}))
	defer srv.Close()
	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	body, err := client.internal.do(context.Background(), http.MethodGet, "v1/teams")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(body) != `{"teams":[]}` {
		t.Errorf("body = %q, want %q", string(body), `{"teams":[]}`)
	}
}

func TestClient_DoSetsUserAgent(t *testing.T) {
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		fmt.Fprint(w, `{}`)
	}))
	defer srv.Close()
	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithUserAgent("test-agent/1.0"))
	_, _ = client.internal.do(context.Background(), http.MethodGet, "v1/teams")
	if gotUA != "test-agent/1.0" {
		t.Errorf("User-Agent = %q, want %q", gotUA, "test-agent/1.0")
	}
}

func TestClient_DoQueryParams(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.String()
		fmt.Fprint(w, `{}`)
	}))
	defer srv.Close()
	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0))
	_, _ = client.internal.do(context.Background(), http.MethodGet, "v1/teams", WithSeason(2024), WithSportID(1))
	if !strings.Contains(gotPath, "season=2024") {
		t.Errorf("path %q missing season=2024", gotPath)
	}
	if !strings.Contains(gotPath, "sportId=1") {
		t.Errorf("path %q missing sportId=1", gotPath)
	}
}

func TestClient_DoURLConstruction(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		fmt.Fprint(w, `{}`)
	}))
	defer srv.Close()
	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0))
	_, _ = client.internal.do(context.Background(), http.MethodGet, "v1/teams")
	if gotPath != "/api/v1/teams" {
		t.Errorf("path = %q, want %q", gotPath, "/api/v1/teams")
	}
}

func TestClient_DoError404(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(404)
		fmt.Fprint(w, `{"messageNumber":10,"message":"Object not found"}`)
	}))
	defer srv.Close()
	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.internal.do(context.Background(), http.MethodGet, "v1/teams/99999")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", apiErr.StatusCode)
	}
	if apiErr.MessageNumber != 10 {
		t.Errorf("MessageNumber = %d, want 10", apiErr.MessageNumber)
	}
}

func TestClient_DoRetryTransient(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		if n <= 2 {
			w.WriteHeader(503)
			fmt.Fprint(w, "Service Unavailable")
			return
		}
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer srv.Close()
	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(3))
	body, err := client.internal.do(context.Background(), http.MethodGet, "v1/teams")
	if err != nil {
		t.Fatalf("unexpected error after retries: %v", err)
	}
	if string(body) != `{"ok":true}` {
		t.Errorf("body = %q", string(body))
	}
	if got := attempts.Load(); got != 3 {
		t.Errorf("attempts = %d, want 3", got)
	}
}

func TestClient_DoNoRetryDeterministic500(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(500)
		fmt.Fprint(w, `{"messageNumber":1,"message":"Internal Server Error"}`)
	}))
	defer srv.Close()
	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(3))
	_, err := client.internal.do(context.Background(), http.MethodGet, "v1/standings")
	if err == nil {
		t.Fatal("expected error")
	}
	if got := attempts.Load(); got != 1 {
		t.Errorf("attempts = %d, want 1 (no retries for deterministic 500)", got)
	}
}

func TestClient_DoNoRetry4xx(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		fmt.Fprint(w, `{"messageNumber":11,"message":"Invalid Request"}`)
	}))
	defer srv.Close()
	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(3))
	_, err := client.internal.do(context.Background(), http.MethodGet, "v1/teams/abc")
	if err == nil {
		t.Fatal("expected error")
	}
	if got := attempts.Load(); got != 1 {
		t.Errorf("attempts = %d, want 1", got)
	}
}

func TestClient_DoRetryExhausted(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.WriteHeader(503)
	}))
	defer srv.Close()
	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(2))
	_, err := client.internal.do(context.Background(), http.MethodGet, "v1/teams")
	if err == nil {
		t.Fatal("expected error after exhausting retries")
	}
	if got := attempts.Load(); got != 3 {
		t.Errorf("attempts = %d, want 3 (1 initial + 2 retries)", got)
	}
}

func TestClient_DoCacheHit(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, `{"data":"fresh"}`)
	}))
	defer srv.Close()
	cache := NewInMemoryCache(100)
	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithCache(cache), WithMaxRetries(0))
	body1, _ := client.internal.do(context.Background(), http.MethodGet, "v1/teams")
	body2, _ := client.internal.do(context.Background(), http.MethodGet, "v1/teams")
	if string(body1) != string(body2) {
		t.Errorf("cached response differs")
	}
	if got := hits.Load(); got != 1 {
		t.Errorf("server hits = %d, want 1", got)
	}
}

func TestClient_DoNoCacheOption(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, `{"data":"fresh"}`)
	}))
	defer srv.Close()
	cache := NewInMemoryCache(100)
	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithCache(cache), WithMaxRetries(0))
	_, _ = client.internal.do(context.Background(), http.MethodGet, "v1/teams")
	_, _ = client.internal.do(context.Background(), http.MethodGet, "v1/teams", WithNoCache())
	if got := hits.Load(); got != 2 {
		t.Errorf("server hits = %d, want 2", got)
	}
}

func TestClient_DoContextCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second)
		fmt.Fprint(w, `{}`)
	}))
	defer srv.Close()
	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err := client.internal.do(ctx, http.MethodGet, "v1/teams")
	if err == nil {
		t.Fatal("expected error from cancelled context")
	}
}

func TestClient_Do429RetryAfter(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		if n == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(429)
			fmt.Fprint(w, "rate limited")
			return
		}
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer srv.Close()
	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(3))
	start := time.Now()
	body, err := client.internal.do(context.Background(), http.MethodGet, "v1/teams")
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(body) != `{"ok":true}` {
		t.Errorf("body = %q", string(body))
	}
	if elapsed < 900*time.Millisecond {
		t.Errorf("elapsed = %v, expected at least ~1s for Retry-After", elapsed)
	}
}

func TestNewClient_Defaults(t *testing.T) {
	client := NewClient()
	if client.internal == nil {
		t.Fatal("internal client is nil")
	}
	if client.internal.baseURL != "https://statsapi.mlb.com" {
		t.Errorf("baseURL = %q", client.internal.baseURL)
	}
	if client.internal.rateLimiter == nil {
		t.Error("expected rate limiter to be set by default")
	}
	if client.internal.maxRetries != 3 {
		t.Errorf("maxRetries = %d, want 3", client.internal.maxRetries)
	}
}

func TestNewClient_DisableRateLimit(t *testing.T) {
	client := NewClient(WithRateLimit(0))
	if client.internal.rateLimiter != nil {
		t.Error("expected nil rate limiter when rate=0")
	}
}
