package tushare

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNew(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["000001.SZ"]]}}`))
	}))
	t.Cleanup(server.Close)

	api, err := New(ClientConfig{
		Token:    "token",
		Endpoint: server.URL,
		Retry:    RetryConfig{Disabled: true},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = api.Close() })

	items, err := api.Stock.StockBasic(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 1 || items[0].TSCode != "000001.SZ" {
		t.Fatalf("expected one item with ts_code %q, got %v", "000001.SZ", items)
	}
}

func TestAPIClientClose(t *testing.T) {
	api, err := New(ClientConfig{Token: "token", Retry: RetryConfig{Disabled: true}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := api.Close(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := api.Close(); err != nil {
		t.Fatalf("unexpected error on the second close: %v", err)
	}
}

func TestNewMissingToken(t *testing.T) {
	api, err := New(ClientConfig{Retry: RetryConfig{Disabled: true}})
	if !errors.Is(err, ErrMissingToken) {
		t.Fatalf("expected ErrMissingToken, got %v", err)
	}

	if api != nil {
		t.Fatalf("expected no client, got %v", api)
	}
}
