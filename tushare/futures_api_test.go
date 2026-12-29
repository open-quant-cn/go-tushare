package tushare

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func newFuturesTestAPI(t *testing.T, handler http.HandlerFunc) FuturesAPI {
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

	return NewFuturesAPI(client)
}

func TestNewFuturesAPI(t *testing.T) {
	client, err := NewClient(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if api := NewFuturesAPI(client); api.c != client {
		t.Fatal("expected the futures API to send its requests with the given client")
	}
}

func TestAPIClientFutures(t *testing.T) {
	api, err := New(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = api.Close() })

	if api.Futures.c != api.client {
		t.Fatal("expected the futures API of the APIClient to share its client")
	}
}
