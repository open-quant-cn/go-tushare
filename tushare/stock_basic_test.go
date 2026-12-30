package tushare

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"resty.dev/v3"
)

func newStockTestAPIWithConfig(t *testing.T, config ClientConfig, handler http.HandlerFunc) StockAPI {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	config.Token = "token"
	config.Endpoint = server.URL

	client, err := NewClient(config)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Cleanup(func() { _ = client.Transport.Close() })

	return NewStockAPI(client)
}

func newStockTestAPI(t *testing.T, handler http.HandlerFunc) StockAPI {
	t.Helper()

	return newStockTestAPIWithConfig(t, ClientConfig{Retry: RetryConfig{Disabled: true}}, handler)
}

func TestStockBasic(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","symbol","name","market","exchange","list_status","list_date","delist_date","is_hs","act_name","act_ent_type"],"items":[["000001.SZ","000001","平安银行","主板","SZSE","L","19910403",null,"N","平安银行股份有限公司","中央国企"],["000002.SZ","000002","万科A","主板","SZSE","L","19910129",null,"N","中国华润有限公司","中央国企"]]}}`))
	})

	items, err := api.StockBasic(context.Background(), &StockBasicParams{
		Exchange:   ExchangeSZSE,
		ListStatus: StockBasicListStatusListed,
		Fields:     []string{StockBasicFieldTSCode, StockBasicFieldName},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stock_basic" {
		t.Fatalf("expected api_name %q, got %v", "stock_basic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["exchange"]; got != "SZSE" {
		t.Fatalf("expected exchange %q, got %v", "SZSE", got)
	}

	if got := params["list_status"]; got != "L" {
		t.Fatalf("expected list_status %q, got %v", "L", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "000001.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000001.SZ", first.TSCode)
	}
	if first.Symbol != "000001" {
		t.Errorf("expected symbol %q, got %q", "000001", first.Symbol)
	}
	if first.Name != "平安银行" {
		t.Errorf("expected name %q, got %q", "平安银行", first.Name)
	}
	if first.Market != StockBasicMarketMain {
		t.Errorf("expected market %q, got %q", StockBasicMarketMain, first.Market)
	}
	if first.Exchange != ExchangeSZSE {
		t.Errorf("expected exchange %q, got %q", ExchangeSZSE, first.Exchange)
	}
	if first.ListStatus != StockBasicListStatusListed {
		t.Errorf("expected list_status %q, got %q", StockBasicListStatusListed, first.ListStatus)
	}
	if first.ListDate != "19910403" {
		t.Errorf("expected list_date %q, got %q", "19910403", first.ListDate)
	}
	if first.DelistDate != "" {
		t.Errorf("expected an empty delist_date, got %q", first.DelistDate)
	}
	if first.IsHS != StockBasicIsHSNo {
		t.Errorf("expected is_hs %q, got %q", StockBasicIsHSNo, first.IsHS)
	}
	if first.ActName != "平安银行股份有限公司" {
		t.Errorf("expected act_name %q, got %q", "平安银行股份有限公司", first.ActName)
	}
	if first.ActEntType != "中央国企" {
		t.Errorf("expected act_ent_type %q, got %q", "中央国企", first.ActEntType)
	}

	if items[1].TSCode != "000002.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000002.SZ", items[1].TSCode)
	}
}

func TestStockBasicAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.StockBasic(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockBasicWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.StockBasic(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockBasicAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.StockBasic(context.Background(), &StockBasicParams{
		TSCode:     "000001.SZ,600000.SH,920001.BJ",
		Name:       "平安银行",
		Market:     StockBasicMarketMain,
		ListStatus: StockBasicListStatusListed,
		Exchange:   ExchangeSZSE,
		IsHS:       StockBasicIsHSNo,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":     "000001.SZ,600000.SH,920001.BJ",
		"name":        "平安银行",
		"market":      "主板",
		"list_status": "L",
		"exchange":    "SZSE",
		"is_hs":       "N",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockBasicInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockBasicParams
	}{
		{"ts_code without suffix", &StockBasicParams{TSCode: "000001"}},
		{"ts_code with an unknown suffix", &StockBasicParams{TSCode: "000001.HK"}},
		{"ts_code with a space", &StockBasicParams{TSCode: "000001.SZ, 000002.SZ"}},
		{"ts_code with an empty code", &StockBasicParams{TSCode: "000001.SZ,"}},
		{"unknown market", &StockBasicParams{Market: "科创"}},
		{"unknown list_status", &StockBasicParams{ListStatus: "X"}},
		{"unknown exchange", &StockBasicParams{Exchange: "HKEX"}},
		{"unknown is_hs", &StockBasicParams{IsHS: "Y"}},
		{"unknown field", &StockBasicParams{Fields: []string{StockBasicFieldTSCode, "pe"}}},
		{"empty field", &StockBasicParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.StockBasic(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockBasicInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name    string
		options *RequestOption
	}{
		{
			name: "exponential backoff without count",
			options: &RequestOption{
				Retry: RetryConfig{ExponentialBackoff: &ExponentialBackoffStrategy{WaitTimeMin: 1, WaitTimeMax: 2}},
			},
		},
		{
			name: "constant delay without count",
			options: &RequestOption{
				Retry: RetryConfig{ConstantDelay: &RetryConstantDelayStrategy{WaitTime: 1}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.StockBasic(context.Background(), nil, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockBasicRequestOptionRetry(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["000001.SZ"]]}}`))
	})

	items, err := api.StockBasic(context.Background(), nil, &RequestOption{
		Retry:     RetryConfig{ConstantDelay: &RetryConstantDelayStrategy{Count: 1}},
		RateLimit: &RateLimitConfig{},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 attempts, got %d", got)
	}

	if len(items) != 1 || items[0].TSCode != "000001.SZ" {
		t.Fatalf("expected one item with ts_code %q, got %v", "000001.SZ", items)
	}
}

func TestStockBasicRequestOptionRetryDisabled(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPIWithConfig(t, ClientConfig{
		Retry: RetryConfig{ConstantDelay: &RetryConstantDelayStrategy{Count: 3}},
	}, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	})

	if _, err := api.StockBasic(context.Background(), nil, &RequestOption{
		Retry:     RetryConfig{Disabled: true},
		RateLimit: &RateLimitConfig{},
	}); err == nil {
		t.Fatal("expected an error")
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 attempt, got %d", got)
	}
}

func TestStockBasicRequestOptionBackoffWins(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPIWithConfig(t, ClientConfig{
		Retry: RetryConfig{ConstantDelay: &RetryConstantDelayStrategy{Count: 1, WaitTime: 5}},
	}, func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	start := time.Now()
	if _, err := api.StockBasic(context.Background(), nil, &RequestOption{
		Retry:     RetryConfig{ExponentialBackoff: &ExponentialBackoffStrategy{Count: 1}},
		RateLimit: &RateLimitConfig{},
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	elapsed := time.Since(start)

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 attempts, got %d", got)
	}

	if elapsed >= 2*time.Second {
		t.Fatalf("expected the exponential backoff of the request to win over the constant delay of the client, waited %s", elapsed)
	}
}

func TestStockBasicRequestOptionMerge(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.StockBasic(
		context.Background(),
		nil,
		&RequestOption{RateLimit: &RateLimitConfig{}},
		nil,
		&RequestOption{Retry: RetryConfig{ExponentialBackoff: &ExponentialBackoffStrategy{Count: 1}}},
	); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 attempts, got %d", got)
	}
}

func TestStockBasicRateLimitBlocks(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.StockBasic(context.Background(), nil); err != nil {
		t.Fatalf("unexpected error on the first request: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := api.StockBasic(ctx, nil)
	if !errors.Is(err, resty.ErrRateLimitExceeded) {
		t.Fatalf("expected a rate limit error, got %v", err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected the deadline of the context, got %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
}

func TestStockBasicRateLimitOfAPIWinsOverClient(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPIWithConfig(t, ClientConfig{
		Retry:     RetryConfig{Disabled: true},
		RateLimit: RateLimitConfig{RequestsPerMinute: 1},
	}, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	for range 2 {
		if _, err := api.StockBasic(ctx, nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}
}

func TestStockBasicRateLimitDisabledPerRequest(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	for range 2 {
		if _, err := api.StockBasic(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}
}

func TestStockBasicRateLimitCountsRetries(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPIWithConfig(t, ClientConfig{
		Retry: RetryConfig{ExponentialBackoff: &ExponentialBackoffStrategy{Count: 1}},
	}, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	_, err := api.StockBasic(ctx, nil)
	if !errors.Is(err, resty.ErrRateLimitExceeded) {
		t.Fatalf("expected the retry to be rate limited, got %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected the retry to wait for a token, got %d requests", got)
	}
}

func TestStockBasicDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)

		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = body.Params

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["000001.SZ"]],"has_more":true}}`))
	})

	if _, err := api.StockBasic(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
	if _, ok := params["limit"]; ok {
		t.Errorf("expected no limit parameter, got %v", params["limit"])
	}
	if _, ok := params["offset"]; ok {
		t.Errorf("expected no offset parameter, got %v", params["offset"])
	}
}

func TestStockBasicParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockBasicParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockBasicParams{
				TSCode:     "600000.SH",
				Name:       "浦发银行",
				Market:     StockBasicMarketMain,
				ListStatus: StockBasicListStatusListed,
				Exchange:   ExchangeSSE,
				IsHS:       StockBasicIsHSNo,
				Fields:     []string{StockBasicFieldTSCode, StockBasicFieldName},
			},
			want: `{"ts_code":"600000.SH","name":"浦发银行","market":"主板","list_status":"L","exchange":"SSE","is_hs":"N"}`,
		},
		{
			name:   "no parameter",
			params: StockBasicParams{},
			want:   `{}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.params)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if string(data) != tt.want {
				t.Fatalf("expected %s, got %s", tt.want, data)
			}
		})
	}
}

// writeTestPage writes a Tushare response with the given number of rows, every
// row holds a single ts_code built from its index.
func writeTestPage(t *testing.T, w http.ResponseWriter, rows int, hasMore bool) {
	t.Helper()

	items := make([][]any, 0, rows)
	for i := range rows {
		items = append(items, []any{fmt.Sprintf("%06d.SZ", i)})
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"code": 0,
		"msg":  nil,
		"data": map[string]any{
			"fields":   []string{"ts_code"},
			"items":    items,
			"has_more": hasMore,
		},
	}); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestStockBasicDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name"],"items":[["600000.SH",1]]}}`))
	})

	items, err := api.StockBasic(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}
