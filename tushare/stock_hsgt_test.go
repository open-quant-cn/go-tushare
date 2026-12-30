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

func TestStockHSGT(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","type","name"],"items":[["001258.SZ","20250813","HK_SZ","立新能源"],["000513.SZ","20250813","HK_SZ","丽珠集团"]]}}`))
	})

	items, err := api.HSGT(context.Background(), &StockHSGTParams{
		TradeDate: "20250813",
		Type:      StockHSGTTypeHKSZ,
		Fields: []string{
			StockHSGTFieldTSCode,
			StockHSGTFieldTradeDate,
			StockHSGTFieldType,
			StockHSGTFieldName,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stock_hsgt" {
		t.Fatalf("expected api_name %q, got %v", "stock_hsgt", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,type,name" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,type,name", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20250813" {
		t.Fatalf("expected trade_date %q, got %v", "20250813", got)
	}

	if got := params["type"]; got != "HK_SZ" {
		t.Fatalf("expected type %q, got %v", "HK_SZ", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "001258.SZ" {
		t.Errorf("expected ts_code %q, got %q", "001258.SZ", first.TSCode)
	}
	if first.TradeDate != "20250813" {
		t.Errorf("expected trade_date %q, got %q", "20250813", first.TradeDate)
	}
	if first.Type != StockHSGTTypeHKSZ {
		t.Errorf("expected type %q, got %q", StockHSGTTypeHKSZ, first.Type)
	}
	if first.Name != "立新能源" {
		t.Errorf("expected name %q, got %q", "立新能源", first.Name)
	}

	second := items[1]
	if second.TSCode != "000513.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000513.SZ", second.TSCode)
	}
}

func TestStockHSGTAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","type","name","type_name"],"items":[["001258.SZ","20250813","HK_SZ","立新能源","深股通(港>深)"],["00019.HK","20250813","SZ_HK","太古股份公司A","港股通(深>港)"]]}}`))
	})

	items, err := api.HSGT(context.Background(), &StockHSGTParams{
		TradeDate: "20250813",
		Type:      StockHSGTTypeHKSZ,
		Fields:    StockHSGTFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,type,name,type_name"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "001258.SZ" {
		t.Errorf("expected ts_code %q, got %q", "001258.SZ", first.TSCode)
	}
	if first.TradeDate != "20250813" {
		t.Errorf("expected trade_date %q, got %q", "20250813", first.TradeDate)
	}
	if first.Type != StockHSGTTypeHKSZ {
		t.Errorf("expected type %q, got %q", StockHSGTTypeHKSZ, first.Type)
	}
	if first.Name != "立新能源" {
		t.Errorf("expected name %q, got %q", "立新能源", first.Name)
	}
	if first.TypeName != "深股通(港>深)" {
		t.Errorf("expected type_name %q, got %q", "深股通(港>深)", first.TypeName)
	}

	second := items[1]
	if second.TSCode != "00019.HK" {
		t.Errorf("expected ts_code %q, got %q", "00019.HK", second.TSCode)
	}
	if second.Type != StockHSGTTypeSZHK {
		t.Errorf("expected type %q, got %q", StockHSGTTypeSZHK, second.Type)
	}
	if second.TypeName != "港股通(深>港)" {
		t.Errorf("expected type_name %q, got %q", "港股通(深>港)", second.TypeName)
	}
}

func TestStockHSGTAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.HSGT(context.Background(), &StockHSGTParams{Type: StockHSGTTypeHKSZ})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockHSGTWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.HSGT(context.Background(), &StockHSGTParams{Type: StockHSGTTypeHKSZ})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockHSGTAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.HSGT(context.Background(), &StockHSGTParams{
		TSCode:    "001258.SZ,00019.HK",
		TradeDate: "20250813",
		Type:      StockHSGTTypeSZHK,
		StartDate: "20250812",
		EndDate:   "20250831",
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
		"ts_code":    "001258.SZ,00019.HK",
		"trade_date": "20250813",
		"type":       "SZ_HK",
		"start_date": "20250812",
		"end_date":   "20250831",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockHSGTMinDate(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.HSGT(context.Background(), &StockHSGTParams{
		TradeDate: stockHSGTMinDate,
		Type:      StockHSGTTypeHKSH,
	}); err != nil {
		t.Fatalf("expected %s to be accepted, got %v", stockHSGTMinDate, err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
}

func TestStockHSGTInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockHSGTParams
	}{
		{"missing type", nil},
		{"empty type", &StockHSGTParams{TradeDate: "20250813"}},
		{"unknown type", &StockHSGTParams{Type: "HK_XX"}},
		{"type with the wrong case", &StockHSGTParams{Type: "hk_sz"}},
		{"ts_code without suffix", &StockHSGTParams{TSCode: "001258", Type: StockHSGTTypeHKSZ}},
		{"ts_code with an unknown suffix", &StockHSGTParams{TSCode: "001258.XX", Type: StockHSGTTypeHKSZ}},
		{"ts_code with a space", &StockHSGTParams{TSCode: "001258.SZ, 00019.HK", Type: StockHSGTTypeHKSZ}},
		{"trade_date with dashes", &StockHSGTParams{TradeDate: "2025-08-13", Type: StockHSGTTypeHKSZ}},
		{"trade_date out of the calendar", &StockHSGTParams{TradeDate: "20250832", Type: StockHSGTTypeHKSZ}},
		{"trade_date before the first date", &StockHSGTParams{TradeDate: "20250811", Type: StockHSGTTypeHKSZ}},
		{"start_date before the first date", &StockHSGTParams{StartDate: "20240101", Type: StockHSGTTypeHKSZ}},
		{"end_date before the first date", &StockHSGTParams{EndDate: "20250811", Type: StockHSGTTypeHKSZ}},
		{"unknown field", &StockHSGTParams{Type: StockHSGTTypeHKSZ, Fields: []string{StockHSGTFieldName, "industry"}}},
		{"empty field", &StockHSGTParams{Type: StockHSGTTypeHKSZ, Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HSGT(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockHSGTInvalidRequestOption(t *testing.T) {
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
			if _, err := api.HSGT(context.Background(), &StockHSGTParams{Type: StockHSGTTypeHKSZ}, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockHSGTPaginates(t *testing.T) {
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

		writeTestPage(t, w, stockHSGTPageSize, calls.Add(1) == 1)
	})

	items, err := api.HSGT(context.Background(), &StockHSGTParams{Type: StockHSGTTypeHKSZ}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*stockHSGTPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockHSGTPageSize, len(items))
	}

	if got := params[0]["limit"]; got != float64(stockHSGTPageSize) {
		t.Errorf("expected limit %d on the first page, got %v", stockHSGTPageSize, got)
	}
	if _, ok := params[0]["offset"]; ok {
		t.Errorf("expected no offset on the first page, got %v", params[0]["offset"])
	}
	if got := params[1]["offset"]; got != float64(stockHSGTPageSize) {
		t.Errorf("expected offset %d on the second page, got %v", stockHSGTPageSize, got)
	}
}

func TestStockHSGTStopsOnShortPage(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockHSGTPageSize-1, true)
	})

	items, err := api.HSGT(context.Background(), &StockHSGTParams{Type: StockHSGTTypeHKSZ}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	if len(items) != stockHSGTPageSize-1 {
		t.Fatalf("expected %d items, got %d", stockHSGTPageSize-1, len(items))
	}
}

func TestStockHSGTMaxPages(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockHSGTPageSize, true)
	})

	items, err := api.HSGT(context.Background(), &StockHSGTParams{Type: StockHSGTTypeHKSZ}, &RequestOption{
		RateLimit: &RateLimitConfig{},
		MaxPages:  2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*stockHSGTPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockHSGTPageSize, len(items))
	}
}

func TestStockHSGTDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date"],"items":[["001258.SZ",20250813]]}}`))
	})

	items, err := api.HSGT(context.Background(), &StockHSGTParams{Type: StockHSGTTypeHKSZ})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockHSGTParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockHSGTParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockHSGTParams{
				TSCode:    "001258.SZ",
				TradeDate: "20250813",
				Type:      StockHSGTTypeHKSZ,
				StartDate: "20250812",
				EndDate:   "20250831",
				Fields:    []string{StockHSGTFieldName, StockHSGTFieldTypeName},
			},
			want: `{"ts_code":"001258.SZ","trade_date":"20250813","type":"HK_SZ","start_date":"20250812","end_date":"20250831"}`,
		},
		{
			name:   "no parameter",
			params: StockHSGTParams{},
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
