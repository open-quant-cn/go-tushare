package tushare

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"sync/atomic"
	"testing"
)

func TestStockDailyMarginEligibleSecurity(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","exchange"],"items":[["20240417","510050.SH","50ETF","SSE"],["20240417","510100.SH","SZ50ETF","SSE"]]}}`))
	})

	items, err := api.DailyMarginEligibleSecurity(context.Background(), &StockDailyMarginEligibleSecurityParams{
		TradeDate: "20240417",
		Exchange:  ExchangeSSE,
		Fields: []string{
			StockDailyMarginEligibleSecurityFieldTradeDate,
			StockDailyMarginEligibleSecurityFieldTSCode,
			StockDailyMarginEligibleSecurityFieldName,
			StockDailyMarginEligibleSecurityFieldExchange,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "margin_secs" {
		t.Fatalf("expected api_name %q, got %v", "margin_secs", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,name,exchange" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,name,exchange", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20240417" {
		t.Fatalf("expected trade_date %q, got %v", "20240417", got)
	}

	if got := params["exchange"]; got != "SSE" {
		t.Fatalf("expected exchange %q, got %v", "SSE", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20240417" {
		t.Errorf("expected trade_date %q, got %q", "20240417", first.TradeDate)
	}
	if first.TSCode != "510050.SH" {
		t.Errorf("expected ts_code %q, got %q", "510050.SH", first.TSCode)
	}
	if first.Name != "50ETF" {
		t.Errorf("expected name %q, got %q", "50ETF", first.Name)
	}
	if first.Exchange != "SSE" {
		t.Errorf("expected exchange %q, got %q", "SSE", first.Exchange)
	}

	second := items[1]
	if second.TradeDate != "20240417" {
		t.Errorf("expected trade_date %q, got %q", "20240417", second.TradeDate)
	}
	if second.TSCode != "510100.SH" {
		t.Errorf("expected ts_code %q, got %q", "510100.SH", second.TSCode)
	}
	if second.Name != "SZ50ETF" {
		t.Errorf("expected name %q, got %q", "SZ50ETF", second.Name)
	}
	if second.Exchange != "SSE" {
		t.Errorf("expected exchange %q, got %q", "SSE", second.Exchange)
	}
}

func TestStockDailyMarginEligibleSecurityAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","exchange"],"items":[["trade_date","ts_code","name","exchange"]]}}`))
	})

	items, err := api.DailyMarginEligibleSecurity(context.Background(), &StockDailyMarginEligibleSecurityParams{
		TradeDate: "20240417",
		Exchange:  ExchangeSSE,
		Fields:    StockDailyMarginEligibleSecurityFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,name,exchange"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyMarginEligibleSecurityItem{
		TradeDate: "trade_date",
		TSCode:    "ts_code",
		Name:      "name",
		Exchange:  "exchange",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyMarginEligibleSecurityAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyMarginEligibleSecurity(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyMarginEligibleSecurityWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyMarginEligibleSecurity(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyMarginEligibleSecurityAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyMarginEligibleSecurity(context.Background(), &StockDailyMarginEligibleSecurityParams{
		TSCode:    "600000.SH",
		TradeDate: "20240417",
		Exchange:  ExchangeSSE,
		StartDate: "20240401",
		EndDate:   "20240417",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"trade_date": "20240417",
		"exchange":   "SSE",
		"start_date": "20240401",
		"end_date":   "20240417",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyMarginEligibleSecurityInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyMarginEligibleSecurityParams
	}{
		{"ts_code without suffix", &StockDailyMarginEligibleSecurityParams{TradeDate: "20240417", Exchange: ExchangeSSE, TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockDailyMarginEligibleSecurityParams{TradeDate: "20240417", Exchange: ExchangeSSE, TSCode: "600000.HK"}},
		{"ts_code with a space", &StockDailyMarginEligibleSecurityParams{TradeDate: "20240417", Exchange: ExchangeSSE, TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockDailyMarginEligibleSecurityParams{Exchange: ExchangeSSE, TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyMarginEligibleSecurityParams{Exchange: ExchangeSSE, TradeDate: "20180532"}},
		{"unknown exchange", &StockDailyMarginEligibleSecurityParams{TradeDate: "20240417", Exchange: "CFFEX"}},
		{"start_date with dashes", &StockDailyMarginEligibleSecurityParams{TradeDate: "20240417", Exchange: ExchangeSSE, StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyMarginEligibleSecurityParams{TradeDate: "20240417", Exchange: ExchangeSSE, StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyMarginEligibleSecurityParams{TradeDate: "20240417", Exchange: ExchangeSSE, EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyMarginEligibleSecurityParams{TradeDate: "20240417", Exchange: ExchangeSSE, EndDate: "20180532"}},
		{"unknown field", &StockDailyMarginEligibleSecurityParams{TradeDate: "20240417", Exchange: ExchangeSSE, Fields: []string{StockDailyMarginEligibleSecurityFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockDailyMarginEligibleSecurityParams{TradeDate: "20240417", Exchange: ExchangeSSE, Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyMarginEligibleSecurity(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyMarginEligibleSecurityInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyMarginEligibleSecurityParams{
		TradeDate: "20240417",
		Exchange:  ExchangeSSE,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyMarginEligibleSecurity(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyMarginEligibleSecurityDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["600000.SH"]],"has_more":true}}`))
	})

	if _, err := api.DailyMarginEligibleSecurity(context.Background(), &StockDailyMarginEligibleSecurityParams{
		TradeDate: "20240417",
		Exchange:  ExchangeSSE,
	}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockDailyMarginEligibleSecurityDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date"],"items":[["600000.SH",20180502]]}}`))
	})

	items, err := api.DailyMarginEligibleSecurity(context.Background(), &StockDailyMarginEligibleSecurityParams{
		TradeDate: "20240417",
		Exchange:  ExchangeSSE,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyMarginEligibleSecurityParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyMarginEligibleSecurityParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyMarginEligibleSecurityParams{
				TSCode:    "600000.SH",
				TradeDate: "20240417",
				Exchange:  ExchangeSSE,
				StartDate: "20240401",
				EndDate:   "20240417",
			},
			want: `{"ts_code":"600000.SH","trade_date":"20240417","exchange":"SSE","start_date":"20240401","end_date":"20240417"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyMarginEligibleSecurityParams{},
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
