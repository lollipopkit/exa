package exa

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestContents(t *testing.T) {
	var captured ContentsRequestBody
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/contents" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		_ = json.NewEncoder(w).Encode(ContentsResponse{RequestID: "req-contents"})
	}))
	defer srv.Close()

	client, err := NewClient("k", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	resp, err := client.Contents(context.Background(), ContentsRequestBody{URLs: []string{"https://example.com"}})
	if err != nil {
		t.Fatalf("contents: %v", err)
	}
	if resp.RequestID != "req-contents" {
		t.Fatalf("unexpected resp: %+v", resp)
	}
	if len(captured.URLs) != 1 {
		t.Fatalf("urls not forwarded: %+v", captured)
	}
}

func TestContentsValidation(t *testing.T) {
	client, _ := NewClient("k")
	if _, err := client.Contents(context.Background(), ContentsRequestBody{}); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestFindSimilar(t *testing.T) {
	var captured SimilarRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/similar" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		_ = json.NewEncoder(w).Encode(SimilarResponse{RequestID: "req-sim"})
	}))
	defer srv.Close()

	client, _ := NewClient("k", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	resp, err := client.FindSimilar(context.Background(), SimilarRequest{URL: "https://example.com"})
	if err != nil {
		t.Fatalf("find similar: %v", err)
	}
	if resp.RequestID != "req-sim" {
		t.Fatalf("unexpected resp: %+v", resp)
	}
	if captured.URL == "" {
		t.Fatalf("url not forwarded: %+v", captured)
	}
}

func TestFindSimilarValidation(t *testing.T) {
	client, _ := NewClient("k")
	if _, err := client.FindSimilar(context.Background(), SimilarRequest{}); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestAnswer(t *testing.T) {
	var captured AnswerRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/answer" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		_ = json.NewEncoder(w).Encode(AnswerResponse{RequestID: "req-answer", Answer: "42"})
	}))
	defer srv.Close()

	client, _ := NewClient("k", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))
	resp, err := client.Answer(context.Background(), AnswerRequest{Query: "life"})
	if err != nil {
		t.Fatalf("answer: %v", err)
	}
	if resp.Answer != "42" {
		t.Fatalf("unexpected resp: %+v", resp)
	}
	if captured.Query != "life" {
		t.Fatalf("query not forwarded: %+v", captured)
	}
}

func TestAnswerValidation(t *testing.T) {
	client, _ := NewClient("k")
	if _, err := client.Answer(context.Background(), AnswerRequest{}); err == nil {
		t.Fatal("expected validation error")
	}
}
