package exa

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearch(t *testing.T) {
	var captured SearchRequest

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != httpMethodPost {
			t.Fatalf("unexpected method %s", r.Method)
		}
		if r.URL.Path != "/search" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("x-api-key"); got != "test-key" {
			t.Fatalf("missing api key, got %q", got)
		}

		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(SearchResponse{
			RequestID:          "req-1",
			ResolvedSearchType: string(SearchTypeNeural),
			Results:            []ResultWithContent{},
			SearchType:         string(SearchTypeAuto),
		})
	}))
	defer srv.Close()

	client, err := NewClient("test-key", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	resp, err := client.Search(context.Background(), SearchRequest{Query: "golang"})
	if err != nil {
		t.Fatalf("search: %v", err)
	}

	if resp.RequestID != "req-1" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if captured.Query != "golang" {
		t.Fatalf("query not forwarded: %+v", captured)
	}
}

func TestSearchAndContentsSetsText(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		contentsRaw, ok := body["contents"].(map[string]any)
		if !ok {
			t.Fatalf("contents missing: %v", body)
		}
		text, ok := contentsRaw["text"]
		if !ok || text != true {
			t.Fatalf("expected contents.text=true, got %v", contentsRaw)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(SearchResponse{})
	}))
	defer srv.Close()

	client, err := NewClient("k", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	if _, err := client.SearchAndContents(context.Background(), "query"); err != nil {
		t.Fatalf("SearchAndContents: %v", err)
	}
}

func TestSearchValidation(t *testing.T) {
	client, _ := NewClient("k")
	if _, err := client.Search(context.Background(), SearchRequest{}); err == nil {
		t.Fatal("expected error for empty query")
	}
}
