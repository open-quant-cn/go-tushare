package tushare

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func newCorpusTestAPI(t *testing.T, handler http.HandlerFunc) CorpusAPI {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := NewClient(ClientConfig{
		Token:    "token",
		Endpoint: server.URL,
		Retry:    RetryConfig{Disabled: true},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	return NewCorpusAPI(client)
}

func TestNewCorpusAPI(t *testing.T) {
	client, err := NewClient(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if api := NewCorpusAPI(client); api.c != client {
		t.Fatal("expected the corpus API to send its requests with the given client")
	}
}

func TestAPIClientCorpus(t *testing.T) {
	api, err := New(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = api.Close() })

	if api.Corpus.c != api.client {
		t.Fatal("expected the corpus API of the APIClient to share its client")
	}
}
