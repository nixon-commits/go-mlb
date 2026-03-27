package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/pmurley/go-mlb/models"
)

func TestPeopleService_Get(t *testing.T) {
	fixture := loadFixture(t, "testdata/people/get.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	person, err := client.People.Get(context.Background(), 592450)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if capturedPath != "/api/v1/people/592450" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/people/592450")
	}

	if person == nil {
		t.Fatal("Get() returned nil")
	}

	if person.ID != 592450 {
		t.Errorf("person.ID = %d, want 592450", person.ID)
	}

	if person.FullName != "Aaron Judge" {
		t.Errorf("person.FullName = %q, want %q", person.FullName, "Aaron Judge")
	}
}

func TestPeopleService_Get_NotFound(t *testing.T) {
	notFoundBody, _ := json.Marshal(map[string]any{
		"messageNumber": 10,
		"message":       "Object not found",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write(notFoundBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	person, err := client.People.Get(context.Background(), 999999)

	if err == nil {
		t.Fatal("Get() expected error for 404, got nil")
	}

	if person != nil {
		t.Errorf("Get() expected nil person on error, got %+v", person)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Get() error type = %T, want *APIError", err)
	}

	if !apiErr.IsNotFound() {
		t.Errorf("apiErr.IsNotFound() = false, want true")
	}
}

func TestPeopleService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/people/list.json")

	var capturedPath string
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	people, err := client.People.List(context.Background(), []int{592450, 660271})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if capturedPath != "/api/v1/people" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/people")
	}

	// Verify personIds query param is present
	wantParam := "personIds=592450%2C660271"
	if capturedQuery != wantParam {
		t.Errorf("query = %q, want %q", capturedQuery, wantParam)
	}

	if len(people) != 2 {
		t.Fatalf("List() returned %d people, want 2", len(people))
	}
}

// Ensure imported packages are used in later tests added to this file.
var _ = time.Second
var _ models.Person
