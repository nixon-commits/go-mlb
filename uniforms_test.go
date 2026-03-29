package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUniformsService_Team(t *testing.T) {
	fixture := loadFixture(t, "testdata/uniforms/team.json")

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
	uniforms, err := client.Uniforms.Team(context.Background(), []int{147})
	if err != nil {
		t.Fatalf("Team() error = %v", err)
	}

	if capturedPath != "/api/v1/uniforms/team" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/uniforms/team")
	}

	if capturedQuery != "teamIds=147" {
		t.Errorf("query = %q, want %q", capturedQuery, "teamIds=147")
	}

	if len(uniforms) != 1 {
		t.Fatalf("Team() returned %d entries, want 1", len(uniforms))
	}

	entry := uniforms[0]
	if entry.TeamID != 147 {
		t.Errorf("entry.TeamID = %d, want 147", entry.TeamID)
	}

	if len(entry.UniformAssets) != 2 {
		t.Fatalf("len(UniformAssets) = %d, want 2", len(entry.UniformAssets))
	}

	asset := entry.UniformAssets[0]
	if asset.UniformAssetID != 2402 {
		t.Errorf("asset.UniformAssetID = %d, want 2402", asset.UniformAssetID)
	}
	if asset.UniformAssetType.UniformAssetTypeCode != "C" {
		t.Errorf("asset type code = %q, want %q", asset.UniformAssetType.UniformAssetTypeCode, "C")
	}
	if !asset.Active {
		t.Error("asset.Active = false, want true")
	}
	// Team endpoint includes startSeason/endSeason
	if asset.StartSeason == nil || *asset.StartSeason != "2026" {
		t.Errorf("asset.StartSeason = %v, want %q", asset.StartSeason, "2026")
	}
}

func TestUniformsService_Game(t *testing.T) {
	fixture := loadFixture(t, "testdata/uniforms/game.json")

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
	uniforms, err := client.Uniforms.Game(context.Background(), []int{823244})
	if err != nil {
		t.Fatalf("Game() error = %v", err)
	}

	if capturedPath != "/api/v1/uniforms/game" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/uniforms/game")
	}

	if capturedQuery != "gamePks=823244" {
		t.Errorf("query = %q, want %q", capturedQuery, "gamePks=823244")
	}

	if len(uniforms) != 1 {
		t.Fatalf("Game() returned %d entries, want 1", len(uniforms))
	}

	entry := uniforms[0]
	if entry.GamePk != 823244 {
		t.Errorf("entry.GamePk = %d, want 823244", entry.GamePk)
	}

	if entry.Home == nil {
		t.Fatal("entry.Home is nil")
	}
	if entry.Home.ID != 137 {
		t.Errorf("home.ID = %d, want 137", entry.Home.ID)
	}
	if entry.Home.TeamName != "San Francisco" {
		t.Errorf("home.TeamName = %q, want %q", entry.Home.TeamName, "San Francisco")
	}
	if len(entry.Home.UniformAssets) != 1 {
		t.Fatalf("len(home.UniformAssets) = %d, want 1", len(entry.Home.UniformAssets))
	}

	if entry.Away == nil {
		t.Fatal("entry.Away is nil")
	}
	if entry.Away.ID != 147 {
		t.Errorf("away.ID = %d, want 147", entry.Away.ID)
	}

	// Game endpoint assets lack startSeason/endSeason
	homeAsset := entry.Home.UniformAssets[0]
	if homeAsset.StartSeason != nil {
		t.Errorf("homeAsset.StartSeason = %v, want nil (not present on game endpoint)", homeAsset.StartSeason)
	}
}

func TestUniformsService_Game_NoUniformData(t *testing.T) {
	// Old or non-existent games return gamePk but no home/away
	noDataResponse, _ := json.Marshal(map[string]any{
		"copyright": "test",
		"uniforms": []any{
			map[string]any{"gamePk": 99999},
		},
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(noDataResponse)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	uniforms, err := client.Uniforms.Game(context.Background(), []int{99999})
	if err != nil {
		t.Fatalf("Game() error = %v", err)
	}

	if len(uniforms) != 1 {
		t.Fatalf("Game() returned %d entries, want 1", len(uniforms))
	}

	entry := uniforms[0]
	if entry.GamePk != 99999 {
		t.Errorf("entry.GamePk = %d, want 99999", entry.GamePk)
	}
	if entry.Home != nil {
		t.Errorf("entry.Home = %v, want nil (no uniform data)", entry.Home)
	}
	if entry.Away != nil {
		t.Errorf("entry.Away = %v, want nil (no uniform data)", entry.Away)
	}
}

func TestUniformsService_Team_MissingParam(t *testing.T) {
	errorBody, _ := json.Marshal(map[string]any{
		"messageNumber": 5,
		"message":       "Required request parameter 'teamIds' for method parameter type List is not present",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(errorBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Uniforms.Team(context.Background(), []int{})
	if err == nil {
		t.Fatal("Team() expected error for 400, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("Team() error type = %T, want *APIError", err)
	}
}
