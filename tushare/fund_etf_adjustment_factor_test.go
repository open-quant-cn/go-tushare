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

func TestFundETFAdjustmentFactor(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","adj_factor"],"items":[["513100.SH","20190926",1.0],["513100.SH","20190925",1.0]]}}`))
	})

	items, err := api.ETFAdjustmentFactor(context.Background(), &FundETFAdjustmentFactorParams{
		TSCode: "513100.SH",
		Fields: []string{
			FundETFAdjustmentFactorFieldTSCode,
			FundETFAdjustmentFactorFieldTradeDate,
			FundETFAdjustmentFactorFieldAdjFactor,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_adj" {
		t.Fatalf("expected api_name %q, got %v", "fund_adj", got)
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

	if got := params["ts_code"]; got != "513100.SH" {
		t.Fatalf("expected ts_code %q, got %v", "513100.SH", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "513100.SH" {
		t.Errorf("expected ts_code %q, got %q", "513100.SH", first.TSCode)
	}
	if first.TradeDate != "20190926" {
		t.Errorf("expected trade_date %q, got %q", "20190926", first.TradeDate)
	}
	if first.AdjFactor != 1.0 {
		t.Errorf("expected adj_factor %v, got %v", 1.0, first.AdjFactor)
	}

	second := items[1]
	if second.TSCode != "513100.SH" {
		t.Errorf("expected ts_code %q, got %q", "513100.SH", second.TSCode)
	}
	if second.TradeDate != "20190925" {
		t.Errorf("expected trade_date %q, got %q", "20190925", second.TradeDate)
	}
	if second.AdjFactor != 1.0 {
		t.Errorf("expected adj_factor %v, got %v", 1.0, second.AdjFactor)
	}
}

func TestFundETFAdjustmentFactorAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","adj_factor"],"items":[["ts_code","trade_date",3.5]]}}`))
	})

	items, err := api.ETFAdjustmentFactor(context.Background(), &FundETFAdjustmentFactorParams{
		TSCode: "513100.SH",
		Fields: fundETFAdjustmentFactorFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,adj_factor"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundETFAdjustmentFactorItem{
		TSCode:    "ts_code",
		TradeDate: "trade_date",
		AdjFactor: 3.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundETFAdjustmentFactorAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ETFAdjustmentFactor(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundETFAdjustmentFactorWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ETFAdjustmentFactor(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundETFAdjustmentFactorAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ETFAdjustmentFactor(context.Background(), &FundETFAdjustmentFactorParams{
		TSCode:    "513100.SH",
		TradeDate: "20190926",
		StartDate: "20190101",
		EndDate:   "20190926",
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
		"ts_code":    "513100.SH",
		"trade_date": "20190926",
		"start_date": "20190101",
		"end_date":   "20190926",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundETFAdjustmentFactorInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundETFAdjustmentFactorParams
	}{
		{"ts_code without suffix", &FundETFAdjustmentFactorParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &FundETFAdjustmentFactorParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &FundETFAdjustmentFactorParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &FundETFAdjustmentFactorParams{TSCode: "513100.SH", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &FundETFAdjustmentFactorParams{TSCode: "513100.SH", TradeDate: "20180532"}},
		{"start_date with dashes", &FundETFAdjustmentFactorParams{TSCode: "513100.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &FundETFAdjustmentFactorParams{TSCode: "513100.SH", StartDate: "20180532"}},
		{"end_date with dashes", &FundETFAdjustmentFactorParams{TSCode: "513100.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &FundETFAdjustmentFactorParams{TSCode: "513100.SH", EndDate: "20180532"}},
		{"unknown field", &FundETFAdjustmentFactorParams{TSCode: "513100.SH", Fields: []string{FundETFAdjustmentFactorFieldTSCode, "gross_margin"}}},
		{"empty field", &FundETFAdjustmentFactorParams{TSCode: "513100.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFAdjustmentFactor(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFAdjustmentFactorInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &FundETFAdjustmentFactorParams{
		TSCode: "513100.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFAdjustmentFactor(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFAdjustmentFactorPaginates(t *testing.T) {
	var calls atomic.Int32
	var params []map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = append(params, body.Params)

		writeTestPage(t, w, fundETFAdjustmentFactorPageSize, calls.Add(1) == 1)
	})

	items, err := api.ETFAdjustmentFactor(context.Background(), &FundETFAdjustmentFactorParams{
		TSCode: "513100.SH",
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*fundETFAdjustmentFactorPageSize {
		t.Fatalf("expected %d items, got %d", 2*fundETFAdjustmentFactorPageSize, len(items))
	}

	if got := params[0]["limit"]; got != float64(fundETFAdjustmentFactorPageSize) {
		t.Errorf("expected limit %d on the first page, got %v", fundETFAdjustmentFactorPageSize, got)
	}
	if _, ok := params[0]["offset"]; ok {
		t.Errorf("expected no offset on the first page, got %v", params[0]["offset"])
	}
	if got := params[1]["offset"]; got != float64(fundETFAdjustmentFactorPageSize) {
		t.Errorf("expected offset %d on the second page, got %v", fundETFAdjustmentFactorPageSize, got)
	}
}

func TestFundETFAdjustmentFactorStopsOnShortPage(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, fundETFAdjustmentFactorPageSize-1, true)
	})

	items, err := api.ETFAdjustmentFactor(context.Background(), &FundETFAdjustmentFactorParams{
		TSCode: "513100.SH",
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	if len(items) != fundETFAdjustmentFactorPageSize-1 {
		t.Fatalf("expected %d items, got %d", fundETFAdjustmentFactorPageSize-1, len(items))
	}
}

func TestFundETFAdjustmentFactorMaxPages(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, fundETFAdjustmentFactorPageSize, true)
	})

	items, err := api.ETFAdjustmentFactor(context.Background(), &FundETFAdjustmentFactorParams{
		TSCode: "513100.SH",
	}, &RequestOption{
		RateLimit: &RateLimitConfig{},
		MaxPages:  2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*fundETFAdjustmentFactorPageSize {
		t.Fatalf("expected %d items, got %d", 2*fundETFAdjustmentFactorPageSize, len(items))
	}
}

func TestFundETFAdjustmentFactorDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","adj_factor"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ETFAdjustmentFactor(context.Background(), &FundETFAdjustmentFactorParams{
		TSCode: "513100.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundETFAdjustmentFactorParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundETFAdjustmentFactorParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundETFAdjustmentFactorParams{
				TSCode:    "513100.SH",
				TradeDate: "20190926",
				StartDate: "20190101",
				EndDate:   "20190926",
			},
			want: `{"ts_code":"513100.SH","trade_date":"20190926","start_date":"20190101","end_date":"20190926"}`,
		},
		{
			name:   "no parameter",
			params: FundETFAdjustmentFactorParams{},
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
