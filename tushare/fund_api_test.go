package tushare

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func newFundTestAPI(t *testing.T, handler http.HandlerFunc) FundAPI {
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

	return NewFundAPI(client)
}

func TestNewFundAPI(t *testing.T) {
	client, err := NewClient(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if api := NewFundAPI(client); api.c != client {
		t.Fatal("expected the fund API to send its requests with the given client")
	}
}

func TestAPIClientFund(t *testing.T) {
	api, err := New(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = api.Close() })

	if api.Fund.c != api.client {
		t.Fatal("expected the fund API of the APIClient to share its client")
	}
}
