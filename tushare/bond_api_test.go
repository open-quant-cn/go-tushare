package tushare

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func newBondTestAPI(t *testing.T, handler http.HandlerFunc) BondAPI {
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

	return NewBondAPI(client)
}

func TestNewBondAPI(t *testing.T) {
	client, err := NewClient(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if api := NewBondAPI(client); api.c != client {
		t.Fatal("expected the bond API to send its requests with the given client")
	}
}

func TestAPIClientBond(t *testing.T) {
	api, err := New(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = api.Close() })

	if api.Bond.c != api.client {
		t.Fatal("expected the bond API of the APIClient to share its client")
	}
}
