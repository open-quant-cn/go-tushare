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

func TestStockAdjFactor(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","adj_factor"],"items":[["000001.SZ","20180718",12.3456],["000001.SZ","20180717",12.3456]]}}`))
	})

	items, err := api.AdjustmentFactor(context.Background(), &StockAdjFactorParams{
		TSCode:    "000001.SZ",
		StartDate: "20180701",
		EndDate:   "20180718",
		Fields: []string{
			StockAdjFactorFieldTSCode,
			StockAdjFactorFieldTradeDate,
			StockAdjFactorFieldAdjFactor,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "adj_factor" {
		t.Fatalf("expected api_name %q, got %v", "adj_factor", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,adj_factor" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,adj_factor", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "000001.SZ" {
		t.Fatalf("expected ts_code %q, got %v", "000001.SZ", got)
	}
	if got := params["start_date"]; got != "20180701" {
		t.Fatalf("expected start_date %q, got %v", "20180701", got)
	}
	if got := params["end_date"]; got != "20180718" {
		t.Fatalf("expected end_date %q, got %v", "20180718", got)
	}
	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "000001.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000001.SZ", first.TSCode)
	}
	if first.TradeDate != "20180718" {
		t.Errorf("expected trade_date %q, got %q", "20180718", first.TradeDate)
	}
	if first.AdjFactor != 12.3456 {
		t.Errorf("expected adj_factor %v, got %v", 12.3456, first.AdjFactor)
	}

	second := items[1]
	if second.TradeDate != "20180717" {
		t.Errorf("expected trade_date %q, got %q", "20180717", second.TradeDate)
	}
}

func TestStockAdjFactorAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","adj_factor"],"items":[["000001.SZ","20180718",12.3456],["600000.SH","20180718",1.2345]]}}`))
	})

	items, err := api.AdjustmentFactor(context.Background(), &StockAdjFactorParams{
		TradeDate: "20180718",
		Fields:    StockAdjFactorFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,adj_factor"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	want := &StockAdjFactorItem{
		TSCode:    "000001.SZ",
		TradeDate: "20180718",
		AdjFactor: 12.3456,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}

	if items[1].TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", items[1].TSCode)
	}
	if items[1].AdjFactor != 1.2345 {
		t.Errorf("expected adj_factor %v, got %v", 1.2345, items[1].AdjFactor)
	}
}

func TestStockAdjFactorAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.AdjustmentFactor(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockAdjFactorWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.AdjustmentFactor(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockAdjFactorAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.AdjustmentFactor(context.Background(), &StockAdjFactorParams{
		TSCode:    "000001.SZ",
		TradeDate: "20180718",
		StartDate: "20180701",
		EndDate:   "20180718",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "000001.SZ",
		"trade_date": "20180718",
		"start_date": "20180701",
		"end_date":   "20180718",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockAdjFactorInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockAdjFactorParams
	}{
		{"ts_code without suffix", &StockAdjFactorParams{TSCode: "000001"}},
		{"ts_code with an unknown suffix", &StockAdjFactorParams{TSCode: "000001.HK"}},
		{"ts_code with a space", &StockAdjFactorParams{TSCode: "000001.SZ, 600000.SH"}},
		{"trade_date with dashes", &StockAdjFactorParams{TradeDate: "2018-07-18"}},
		{"trade_date out of the calendar", &StockAdjFactorParams{TradeDate: "20180732"}},
		{"start_date with dashes", &StockAdjFactorParams{StartDate: "2018-07-01"}},
		{"start_date out of the calendar", &StockAdjFactorParams{StartDate: "20180732"}},
		{"end_date with dashes", &StockAdjFactorParams{EndDate: "2018-07-18"}},
		{"end_date out of the calendar", &StockAdjFactorParams{EndDate: "20180732"}},
		{"unknown field", &StockAdjFactorParams{Fields: []string{StockAdjFactorFieldAdjFactor, "industry"}}},
		{"empty field", &StockAdjFactorParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.AdjustmentFactor(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockAdjFactorInvalidRequestOption(t *testing.T) {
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
			if _, err := api.AdjustmentFactor(context.Background(), nil, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockAdjFactorDoesNotPaginate(t *testing.T) {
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

	if _, err := api.AdjustmentFactor(context.Background(), &StockAdjFactorParams{TSCode: "000001.SZ"}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockAdjFactorDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","adj_factor"],"items":[["000001.SZ","12.3456"]]}}`))
	})

	items, err := api.AdjustmentFactor(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockAdjFactorParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockAdjFactorParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockAdjFactorParams{
				TSCode:    "000001.SZ",
				TradeDate: "20180718",
				StartDate: "20180701",
				EndDate:   "20180718",
				Fields:    []string{StockAdjFactorFieldAdjFactor},
			},
			want: `{"ts_code":"000001.SZ","trade_date":"20180718","start_date":"20180701","end_date":"20180718"}`,
		},
		{
			name:   "no parameter",
			params: StockAdjFactorParams{},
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
