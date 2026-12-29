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

func TestStockST(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","trade_date"],"items":[["300313.SZ","*ST天山","20250813"],["300343.SZ","ST联创","20250813"]]}}`))
	})

	items, err := api.ST(context.Background(), &StockSTParams{
		TradeDate: "20250813",
		Fields:    []string{StockSTFieldTSCode, StockSTFieldName, StockSTFieldTradeDate},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stock_st" {
		t.Fatalf("expected api_name %q, got %v", "stock_st", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,trade_date" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,trade_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20250813" {
		t.Fatalf("expected trade_date %q, got %v", "20250813", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "300313.SZ" {
		t.Errorf("expected ts_code %q, got %q", "300313.SZ", first.TSCode)
	}
	if first.Name != "*ST天山" {
		t.Errorf("expected name %q, got %q", "*ST天山", first.Name)
	}
	if first.TradeDate != "20250813" {
		t.Errorf("expected trade_date %q, got %q", "20250813", first.TradeDate)
	}

	second := items[1]
	if second.TSCode != "300343.SZ" {
		t.Errorf("expected ts_code %q, got %q", "300343.SZ", second.TSCode)
	}
	if second.Name != "ST联创" {
		t.Errorf("expected name %q, got %q", "ST联创", second.Name)
	}
}

func TestStockSTAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","trade_date","type","type_name"],"items":[["300313.SZ","*ST天山","20250813","ST","风险警示板"],["605081.SH","*ST太和","20250813","ST","风险警示板"]]}}`))
	})

	items, err := api.ST(context.Background(), &StockSTParams{
		TradeDate: "20250813",
		Fields:    stockSTFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,trade_date,type,type_name"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "300313.SZ" {
		t.Errorf("expected ts_code %q, got %q", "300313.SZ", first.TSCode)
	}
	if first.Name != "*ST天山" {
		t.Errorf("expected name %q, got %q", "*ST天山", first.Name)
	}
	if first.TradeDate != "20250813" {
		t.Errorf("expected trade_date %q, got %q", "20250813", first.TradeDate)
	}
	if first.Type != "ST" {
		t.Errorf("expected type %q, got %q", "ST", first.Type)
	}
	if first.TypeName != "风险警示板" {
		t.Errorf("expected type_name %q, got %q", "风险警示板", first.TypeName)
	}

	second := items[1]
	if second.TSCode != "605081.SH" {
		t.Errorf("expected ts_code %q, got %q", "605081.SH", second.TSCode)
	}
}

func TestStockSTAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ST(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSTWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ST(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSTAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ST(context.Background(), &StockSTParams{
		TSCode:    "300313.SZ",
		TradeDate: "20250813",
		StartDate: "20200101",
		EndDate:   "20201231",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}
	delete(params, "limit")
	delete(params, "offset")

	want := map[string]any{
		"ts_code":    "300313.SZ",
		"trade_date": "20250813",
		"start_date": "20200101",
		"end_date":   "20201231",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSTMinDate(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ST(context.Background(), &StockSTParams{TradeDate: stockSTMinDate}); err != nil {
		t.Fatalf("expected %s to be accepted, got %v", stockSTMinDate, err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
}

func TestStockSTInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSTParams
	}{
		{"ts_code without suffix", &StockSTParams{TSCode: "300313"}},
		{"ts_code with an unknown suffix", &StockSTParams{TSCode: "300313.HK"}},
		{"ts_code with a space", &StockSTParams{TSCode: "300313.SZ, 605081.SH"}},
		{"trade_date with dashes", &StockSTParams{TradeDate: "2025-08-13"}},
		{"trade_date out of the calendar", &StockSTParams{TradeDate: "20250832"}},
		{"trade_date before the first date", &StockSTParams{TradeDate: "19991231"}},
		{"start_date before the first date", &StockSTParams{StartDate: "19990101"}},
		{"end_date before the first date", &StockSTParams{EndDate: "19991231"}},
		{"unknown field", &StockSTParams{Fields: []string{StockSTFieldName, "industry"}}},
		{"empty field", &StockSTParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ST(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSTInvalidRequestOption(t *testing.T) {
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
			if _, err := api.ST(context.Background(), nil, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSTPaginates(t *testing.T) {
	var calls atomic.Int32
	var params []map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = append(params, body.Params)

		writeTestPage(t, w, stockSTPageSize, calls.Add(1) == 1)
	})

	items, err := api.ST(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*stockSTPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockSTPageSize, len(items))
	}

	if got := params[0]["limit"]; got != float64(stockSTPageSize) {
		t.Errorf("expected limit %d on the first page, got %v", stockSTPageSize, got)
	}
	if _, ok := params[0]["offset"]; ok {
		t.Errorf("expected no offset on the first page, got %v", params[0]["offset"])
	}
	if got := params[1]["offset"]; got != float64(stockSTPageSize) {
		t.Errorf("expected offset %d on the second page, got %v", stockSTPageSize, got)
	}
}

func TestStockSTStopsOnShortPage(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockSTPageSize-1, true)
	})

	items, err := api.ST(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	if len(items) != stockSTPageSize-1 {
		t.Fatalf("expected %d items, got %d", stockSTPageSize-1, len(items))
	}
}

func TestStockSTMaxPages(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockSTPageSize, true)
	})

	items, err := api.ST(context.Background(), nil, &RequestOption{
		RateLimit: &RateLimitConfig{},
		MaxPages:  2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*stockSTPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockSTPageSize, len(items))
	}
}

func TestStockSTDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date"],"items":[["300313.SZ",20250813]]}}`))
	})

	items, err := api.ST(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSTParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSTParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSTParams{
				TSCode:    "300313.SZ",
				TradeDate: "20250813",
				StartDate: "20200101",
				EndDate:   "20201231",
				Fields:    []string{StockSTFieldName, StockSTFieldType},
			},
			want: `{"ts_code":"300313.SZ","trade_date":"20250813","start_date":"20200101","end_date":"20201231"}`,
		},
		{
			name:   "no parameter",
			params: StockSTParams{},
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
