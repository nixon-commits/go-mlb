package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConferenceService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/conferences/list.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	conferences, err := client.Conferences.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if capturedPath != "/api/v1/conferences" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/conferences")
	}

	if len(conferences) != 2 {
		t.Fatalf("List() returned %d conferences, want 2", len(conferences))
	}

	c := conferences[0]
	if c.ID != 301 {
		t.Errorf("conferences[0].ID = %d, want 301", c.ID)
	}
	if c.Name != "PCL American Conference" {
		t.Errorf("conferences[0].Name = %q, want %q", c.Name, "PCL American Conference")
	}
	if c.Abbreviation != "PCLA" {
		t.Errorf("conferences[0].Abbreviation = %q, want %q", c.Abbreviation, "PCLA")
	}
	if c.League == nil {
		t.Error("conferences[0].League is nil")
	} else if c.League.ID != 112 {
		t.Errorf("conferences[0].League.ID = %d, want 112", c.League.ID)
	}
	if c.Sport == nil {
		t.Error("conferences[0].Sport is nil")
	} else if c.Sport.ID != 11 {
		t.Errorf("conferences[0].Sport.ID = %d, want 11", c.Sport.ID)
	}
}

func TestConferenceService_List_WithSeason(t *testing.T) {
	fixture := loadFixture(t, "testdata/conferences/list.json")

	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Conferences.List(context.Background(), WithSeason(2015))
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if capturedQuery != "season=2015" {
		t.Errorf("query = %q, want %q", capturedQuery, "season=2015")
	}
}

func TestConferenceService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/conferences/get.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	conf, err := client.Conferences.Get(context.Background(), 301)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if capturedPath != "/api/v1/conferences/301" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/conferences/301")
	}

	if conf == nil {
		t.Fatal("Get() returned nil")
	}

	if conf.ID != 301 {
		t.Errorf("conf.ID = %d, want 301", conf.ID)
	}

	if conf.NameShort != "PCL American" {
		t.Errorf("conf.NameShort = %q, want %q", conf.NameShort, "PCL American")
	}
}

func TestConferenceService_Get_NotFound(t *testing.T) {
	emptyResp := []byte(`{"copyright":"...","conferences":[]}`)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(emptyResp)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	conf, err := client.Conferences.Get(context.Background(), 999)

	if err != nil {
		t.Fatalf("Get(999) error = %v, want nil", err)
	}

	if conf != nil {
		t.Errorf("Get(999) = %+v, want nil", conf)
	}
}

func TestConferenceService_List_APIError(t *testing.T) {
	errBody, _ := json.Marshal(map[string]any{
		"messageNumber": 10,
		"message":       "Object not found",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write(errBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	conferences, err := client.Conferences.List(context.Background())

	if err == nil {
		t.Fatal("List() expected error for 404, got nil")
	}

	if conferences != nil {
		t.Errorf("List() expected nil on error, got %+v", conferences)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("List() error type = %T, want *APIError", err)
	}
}
