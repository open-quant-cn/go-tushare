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

func TestStockForeignInvestorHolding(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","exchange","hold_vol","hold_ratio"],"items":[["600000.SH","20180502","SSE",1218.75,65.86],["600000.SH","20180830","SZSE",1234.56,70.12]]}}`))
	})

	items, err := api.ForeignInvestorHolding(context.Background(), &StockForeignInvestorHoldingParams{
		Fields: []string{
			StockForeignInvestorHoldingFieldTSCode,
			StockForeignInvestorHoldingFieldTradeDate,
			StockForeignInvestorHoldingFieldExchange,
			StockForeignInvestorHoldingFieldHoldVol,
			StockForeignInvestorHoldingFieldHoldRatio,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fgn_hold" {
		t.Fatalf("expected api_name %q, got %v", "fgn_hold", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,exchange,hold_vol,hold_ratio" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,exchange,hold_vol,hold_ratio", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.TradeDate != "20180502" {
		t.Errorf("expected trade_date %q, got %q", "20180502", first.TradeDate)
	}
	if first.Exchange != "SSE" {
		t.Errorf("expected exchange %q, got %q", "SSE", first.Exchange)
	}
	if first.HoldVol != 1218.75 {
		t.Errorf("expected hold_vol %v, got %v", 1218.75, first.HoldVol)
	}
	if first.HoldRatio != 65.86 {
		t.Errorf("expected hold_ratio %v, got %v", 65.86, first.HoldRatio)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.TradeDate != "20180830" {
		t.Errorf("expected trade_date %q, got %q", "20180830", second.TradeDate)
	}
	if second.Exchange != "SZSE" {
		t.Errorf("expected exchange %q, got %q", "SZSE", second.Exchange)
	}
	if second.HoldVol != 1234.56 {
		t.Errorf("expected hold_vol %v, got %v", 1234.56, second.HoldVol)
	}
	if second.HoldRatio != 70.12 {
		t.Errorf("expected hold_ratio %v, got %v", 70.12, second.HoldRatio)
	}
}

func TestStockForeignInvestorHoldingAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","exchange","hold_vol","hold_ratio"],"items":[["ts_code","trade_date","exchange",4.5,5.5]]}}`))
	})

	items, err := api.ForeignInvestorHolding(context.Background(), &StockForeignInvestorHoldingParams{
		Fields: StockForeignInvestorHoldingFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,exchange,hold_vol,hold_ratio"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockForeignInvestorHoldingItem{
		TSCode:    "ts_code",
		TradeDate: "trade_date",
		Exchange:  "exchange",
		HoldVol:   4.5,
		HoldRatio: 5.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockForeignInvestorHoldingAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ForeignInvestorHolding(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockForeignInvestorHoldingWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ForeignInvestorHolding(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockForeignInvestorHoldingAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ForeignInvestorHolding(context.Background(), &StockForeignInvestorHoldingParams{
		TSCode:    "600000.SH",
		TradeDate: "20180502",
		StartDate: "20180101",
		EndDate:   "20180730",
		Exchange:  ExchangeSSE,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"trade_date": "20180502",
		"start_date": "20180101",
		"end_date":   "20180730",
		"exchange":   "SSE",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockForeignInvestorHoldingInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockForeignInvestorHoldingParams
	}{
		{"ts_code without suffix", &StockForeignInvestorHoldingParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockForeignInvestorHoldingParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockForeignInvestorHoldingParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockForeignInvestorHoldingParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockForeignInvestorHoldingParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockForeignInvestorHoldingParams{StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockForeignInvestorHoldingParams{StartDate: "20180532"}},
		{"end_date with dashes", &StockForeignInvestorHoldingParams{EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockForeignInvestorHoldingParams{EndDate: "20180532"}},
		{"unknown exchange", &StockForeignInvestorHoldingParams{Exchange: "CFFEX"}},
		{"unknown field", &StockForeignInvestorHoldingParams{Fields: []string{StockForeignInvestorHoldingFieldTSCode, "gross_margin"}}},
		{"empty field", &StockForeignInvestorHoldingParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ForeignInvestorHolding(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockForeignInvestorHoldingInvalidRequestOption(t *testing.T) {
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

	params := &StockForeignInvestorHoldingParams{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ForeignInvestorHolding(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockForeignInvestorHoldingDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ForeignInvestorHolding(context.Background(), &StockForeignInvestorHoldingParams{}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockForeignInvestorHoldingDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","hold_vol"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ForeignInvestorHolding(context.Background(), &StockForeignInvestorHoldingParams{})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockForeignInvestorHoldingParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockForeignInvestorHoldingParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockForeignInvestorHoldingParams{
				TSCode:    "600000.SH",
				TradeDate: "20180502",
				StartDate: "20180101",
				EndDate:   "20180730",
				Exchange:  ExchangeSSE,
			},
			want: `{"ts_code":"600000.SH","trade_date":"20180502","start_date":"20180101","end_date":"20180730","exchange":"SSE"}`,
		},
		{
			name:   "no parameter",
			params: StockForeignInvestorHoldingParams{},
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
