package newapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"quotta/src/core"
)

func TestFetch_ConstructsAuthenticatedRequest(t *testing.T) {
	var gotMethod string
	var gotPath string
	var gotAuth string
	var gotUser string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotUser = r.Header.Get("new-api-user")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"totals":[]}`))
	}))
	defer server.Close()

	adapter := New(server.URL, "token-123", "user-456")
	if _, err := adapter.Fetch(context.Background()); err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Fatalf("method = %q, want %q", gotMethod, http.MethodGet)
	}
	if gotPath != "/v1/quota" {
		t.Fatalf("path = %q, want %q", gotPath, "/v1/quota")
	}
	if gotAuth != "Bearer token-123" {
		t.Fatalf("Authorization = %q, want %q", gotAuth, "Bearer token-123")
	}
	if gotUser != "user-456" {
		t.Fatalf("new-api-user = %q, want %q", gotUser, "user-456")
	}
}

func TestFetch_NormalizesSimpleTotalShape(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"total": map[string]any{
				"used":    12,
				"limit":   100,
				"resetAt": "2026-03-19T00:00:00Z",
			},
		})
	}))
	defer server.Close()

	adapter := New(server.URL, "token-123", "user-456")
	snapshot, err := adapter.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}

	if got, want := snapshot.ProviderID, "new-api"; got != want {
		t.Fatalf("snapshot.ProviderID = %q, want %q", got, want)
	}
	if got, want := len(snapshot.Rows), 1; got != want {
		t.Fatalf("len(snapshot.Rows) = %d, want %d", got, want)
	}
	row := snapshot.Rows[0]
	if got, want := row.Name, "total"; got != want {
		t.Fatalf("row.Name = %q, want %q", got, want)
	}
	if got, want := row.Used, int64(12); got != want {
		t.Fatalf("row.Used = %d, want %d", got, want)
	}
	if got, want := row.Limit, int64(100); got != want {
		t.Fatalf("row.Limit = %d, want %d", got, want)
	}
	if got, want := row.Reset, time.Date(2026, 3, 19, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("row.Reset = %v, want %v", got, want)
	}
}

func TestFetch_NormalizesGroupedQuotaShape(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"groups": []map[string]any{
				{"name": "requests", "used": 1, "limit": 10, "resetAt": "2026-03-19T01:00:00Z"},
				{"name": "tokens", "used": 2, "limit": 20, "resetAt": "2026-03-19T02:00:00Z"},
			},
		})
	}))
	defer server.Close()

	adapter := New(server.URL, "token-123", "user-456")
	snapshot, err := adapter.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}

	if got, want := len(snapshot.Rows), 2; got != want {
		t.Fatalf("len(snapshot.Rows) = %d, want %d", got, want)
	}
	if got, want := snapshot.Rows[0].Name, "requests"; got != want {
		t.Fatalf("snapshot.Rows[0].Name = %q, want %q", got, want)
	}
	if got, want := snapshot.Rows[1].Name, "tokens"; got != want {
		t.Fatalf("snapshot.Rows[1].Name = %q, want %q", got, want)
	}
	if got, want := snapshot.Rows[1].Reset, time.Date(2026, 3, 19, 2, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("snapshot.Rows[1].Reset = %v, want %v", got, want)
	}
	if got, want := snapshot.CollectedAt, time.Unix(0, 0).UTC(); !got.Equal(want) {
		t.Fatalf("snapshot.CollectedAt = %v, want %v", got, want)
	}
	_ = core.NormalizedSnapshot{}
}
