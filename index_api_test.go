package tushare

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func newIndexTestAPI(t *testing.T, handler http.HandlerFunc) IndexAPI {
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

	return NewIndexAPI(client)
}

func TestNewIndexAPI(t *testing.T) {
	client, err := NewClient(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if api := NewIndexAPI(client); api.c != client {
		t.Fatal("expected the index API to send its requests with the given client")
	}
}

func TestAPIClientIndex(t *testing.T) {
	api, err := New(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = api.Close() })

	if api.Index.c != api.client {
		t.Fatal("expected the index API of the APIClient to share its client")
	}
}
