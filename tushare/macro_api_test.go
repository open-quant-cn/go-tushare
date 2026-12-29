package tushare

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func newMacroTestAPI(t *testing.T, handler http.HandlerFunc) MacroAPI {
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

	return NewMacroAPI(client)
}

func TestNewMacroAPI(t *testing.T) {
	client, err := NewClient(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	if api := NewMacroAPI(client); api.c != client {
		t.Fatal("expected the macro API to send its requests with the given client")
	}
}

func TestAPIClientMacro(t *testing.T) {
	api, err := New(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = api.Close() })

	if api.Macro.c != api.client {
		t.Fatal("expected the macro API of the APIClient to share its client")
	}
}
