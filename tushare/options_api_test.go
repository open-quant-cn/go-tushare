package tushare

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func newOptionsTestAPI(t *testing.T, handler http.HandlerFunc) OptionsAPI {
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

	return NewOptionsAPI(client)
}

func TestNewOptionsAPI(t *testing.T) {
	client, err := NewClient(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if api := NewOptionsAPI(client); api.c != client {
		t.Fatal("expected the options API to send its requests with the given client")
	}
}

func TestAPIClientOptions(t *testing.T) {
	api, err := New(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = api.Close() })

	if api.Options.c != api.client {
		t.Fatal("expected the options API of the APIClient to share its client")
	}
}
