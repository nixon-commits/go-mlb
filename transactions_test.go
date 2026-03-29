package mlb

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTransactionsService_List(t *testing.T) {
	fixture := loadFixture(t, "testdata/transactions/list.json")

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
	txns, err := client.Transactions.List(context.Background(),
		WithStartDate("07/30/2024"),
		WithEndDate("07/30/2024"),
		WithTransactionTypes("TR"),
		WithLimit(4),
	)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if capturedPath != "/api/v1/transactions" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/transactions")
	}

	for _, want := range []string{"startDate=07%2F30%2F2024", "endDate=07%2F30%2F2024", "transactionTypes=TR", "limit=4"} {
		if !containsParam(capturedQuery, want) {
			t.Errorf("query %q missing expected param %q", capturedQuery, want)
		}
	}

	if len(txns) != 4 {
		t.Fatalf("List() returned %d transactions, want 4", len(txns))
	}

	// First row: trade with full person, fromTeam, toTeam
	tx0 := txns[0]
	if tx0.ID != 791135 {
		t.Errorf("txns[0].ID = %d, want 791135", tx0.ID)
	}
	if tx0.Person == nil {
		t.Fatal("txns[0].Person is nil, want non-nil")
	}
	if tx0.Person.FullName != "Chase Lee" {
		t.Errorf("txns[0].Person.FullName = %q, want %q", tx0.Person.FullName, "Chase Lee")
	}
	if tx0.FromTeam == nil || tx0.FromTeam.Name != "Texas Rangers" {
		t.Errorf("txns[0].FromTeam.Name = %v, want %q", tx0.FromTeam, "Texas Rangers")
	}
	if tx0.ToTeam == nil || tx0.ToTeam.Name != "Detroit Tigers" {
		t.Errorf("txns[0].ToTeam.Name = %v, want %q", tx0.ToTeam, "Detroit Tigers")
	}
	if tx0.TypeCode != "TR" {
		t.Errorf("txns[0].TypeCode = %q, want %q", tx0.TypeCode, "TR")
	}
	if tx0.TypeDesc != "Trade" {
		t.Errorf("txns[0].TypeDesc = %q, want %q", tx0.TypeDesc, "Trade")
	}
	if tx0.Date != "2024-07-30" {
		t.Errorf("txns[0].Date = %q, want %q", tx0.Date, "2024-07-30")
	}

	// Third row: cash-only side of trade — person is nil
	tx2 := txns[2]
	if tx2.Person != nil {
		t.Errorf("txns[2].Person = %+v, want nil (cash-only side of trade)", tx2.Person)
	}
	if tx2.FromTeam == nil || tx2.FromTeam.Name != "Toronto Blue Jays" {
		t.Errorf("txns[2].FromTeam.Name = %v, want %q", tx2.FromTeam, "Toronto Blue Jays")
	}
}

func TestTransactionsService_List_QueryParams(t *testing.T) {
	fixture := loadFixture(t, "testdata/transactions/list.json")

	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	_, err := client.Transactions.List(context.Background(),
		WithTeamID(147),
		WithTransactionTypes("TR", "SFA"),
		WithSportID(1),
		WithDivisionIDs(200, 201),
	)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	for _, want := range []string{
		"teamId=147",
		"transactionTypes=TR%2CSFA",
		"sportId=1",
		"divisionIds=200%2C201",
	} {
		if !containsParam(capturedQuery, want) {
			t.Errorf("query %q missing expected param %q", capturedQuery, want)
		}
	}
}

func TestTransactionsService_List_APIError(t *testing.T) {
	errBody, _ := json.Marshal(map[string]any{
		"messageNumber": 7,
		"message":       "Must specify at least one of: teamId, playerId, transactionIds, date, startDate, endDate",
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(errBody)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	txns, err := client.Transactions.List(context.Background())

	if err == nil {
		t.Fatal("List() expected error for 400, got nil")
	}

	if txns != nil {
		t.Errorf("List() expected nil on error, got %+v", txns)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("List() error type = %T, want *APIError", err)
	}
}

func TestTransactionsService_Types(t *testing.T) {
	fixture := loadFixture(t, "testdata/transactions/types.json")

	var capturedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	client := NewClient(WithBaseURL(srv.URL), WithRateLimit(0), WithMaxRetries(0))
	types, err := client.Transactions.Types(context.Background())
	if err != nil {
		t.Fatalf("Types() error = %v", err)
	}

	if capturedPath != "/api/v1/transactionTypes" {
		t.Errorf("path = %q, want %q", capturedPath, "/api/v1/transactionTypes")
	}

	if len(types) == 0 {
		t.Fatal("Types() returned empty slice")
	}

	// Verify a known type is present
	found := false
	for _, tt := range types {
		if tt.Code == "TR" && tt.Description == "Trade" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Types() missing expected type code TR/Trade")
	}
}
