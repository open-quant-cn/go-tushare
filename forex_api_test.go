package tushare

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func newForexTestAPI(t *testing.T, handler http.HandlerFunc) ForexAPI {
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

	return NewForexAPI(client)
}

func TestNewForexAPI(t *testing.T) {
	client, err := NewClient(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if api := NewForexAPI(client); api.c != client {
		t.Fatal("expected the forex API to send its requests with the given client")
	}
}

func TestAPIClientForex(t *testing.T) {
	api, err := New(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = api.Close() })

	if api.Forex.c != api.client {
		t.Fatal("expected the forex API of the APIClient to share its client")
	}
}
