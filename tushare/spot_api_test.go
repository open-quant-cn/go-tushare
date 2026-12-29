package tushare

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func newSpotTestAPI(t *testing.T, handler http.HandlerFunc) SpotAPI {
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

	return NewSpotAPI(client)
}

func TestNewSpotAPI(t *testing.T) {
	client, err := NewClient(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if api := NewSpotAPI(client); api.c != client {
		t.Fatal("expected the spot API to send its requests with the given client")
	}
}

func TestAPIClientSpot(t *testing.T) {
	api, err := New(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = api.Close() })

	if api.Spot.c != api.client {
		t.Fatal("expected the spot API of the APIClient to share its client")
	}
}
