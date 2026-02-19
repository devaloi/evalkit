package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMockProvider(t *testing.T) {
	m := NewMock(map[string]string{
		"hello": "world",
	})
	if m.Name() != "mock" {
		t.Errorf("expected name 'mock', got %q", m.Name())
	}

	resp, err := m.Complete(context.Background(), "hello", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp != "world" {
		t.Errorf("expected 'world', got %q", resp)
	}
}

func TestMockProviderUnknownPrompt(t *testing.T) {
	m := NewMock(map[string]string{})
	_, err := m.Complete(context.Background(), "unknown", "")
	if err == nil {
		t.Fatal("expected error for unknown prompt")
	}
}

func TestOpenAISuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("expected Authorization header")
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("expected Content-Type header")
		}

		resp := map[string]interface{}{
			"choices": []map[string]interface{}{
				{"message": map[string]string{"role": "assistant", "content": "test response"}},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	p := NewOpenAI("test-key", server.URL)
	resp, err := p.Complete(context.Background(), "hello", "gpt-4")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp != "test response" {
		t.Errorf("expected 'test response', got %q", resp)
	}
	if p.Name() != "openai" {
		t.Errorf("expected name 'openai', got %q", p.Name())
	}
}

func TestOpenAIErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
	}))
	defer server.Close()

	p := NewOpenAI("bad-key", server.URL)
	_, err := p.Complete(context.Background(), "hello", "gpt-4")
	if err == nil {
		t.Fatal("expected error for 401 response")
	}
}

func TestOpenAITimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	p := NewOpenAI("test-key", server.URL)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err := p.Complete(ctx, "hello", "gpt-4")
	if err == nil {
		t.Fatal("expected timeout error")
	}
}
