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

func TestFundETFDailyShareSize(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","etf_name","total_share","total_size"],"items":[["20251224","510330.SH","沪深300ETF华夏",4741854.98,22878980.0],["20251222","510330.SH","沪深300ETF华夏",4746894.98,22791270.0]]}}`))
	})

	items, err := api.ETFDailyShareSize(context.Background(), &FundETFDailyShareSizeParams{
		TSCode: "510330.SH",
		Fields: []string{
			FundETFDailyShareSizeFieldTradeDate,
			FundETFDailyShareSizeFieldTSCode,
			FundETFDailyShareSizeFieldEtfName,
			FundETFDailyShareSizeFieldTotalShare,
			FundETFDailyShareSizeFieldTotalSize,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "etf_share_size" {
		t.Fatalf("expected api_name %q, got %v", "etf_share_size", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,etf_name,total_share,total_size" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,etf_name,total_share,total_size", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "510330.SH" {
		t.Fatalf("expected ts_code %q, got %v", "510330.SH", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20251224" {
		t.Errorf("expected trade_date %q, got %q", "20251224", first.TradeDate)
	}
	if first.TSCode != "510330.SH" {
		t.Errorf("expected ts_code %q, got %q", "510330.SH", first.TSCode)
	}
	if first.EtfName != "沪深300ETF华夏" {
		t.Errorf("expected etf_name %q, got %q", "沪深300ETF华夏", first.EtfName)
	}
	if first.TotalShare != 4741854.98 {
		t.Errorf("expected total_share %v, got %v", 4741854.98, first.TotalShare)
	}
	if first.TotalSize != 22878980.0 {
		t.Errorf("expected total_size %v, got %v", 22878980.0, first.TotalSize)
	}

	second := items[1]
	if second.TradeDate != "20251222" {
		t.Errorf("expected trade_date %q, got %q", "20251222", second.TradeDate)
	}
	if second.TSCode != "510330.SH" {
		t.Errorf("expected ts_code %q, got %q", "510330.SH", second.TSCode)
	}
	if second.EtfName != "沪深300ETF华夏" {
		t.Errorf("expected etf_name %q, got %q", "沪深300ETF华夏", second.EtfName)
	}
	if second.TotalShare != 4746894.98 {
		t.Errorf("expected total_share %v, got %v", 4746894.98, second.TotalShare)
	}
	if second.TotalSize != 22791270.0 {
		t.Errorf("expected total_size %v, got %v", 22791270.0, second.TotalSize)
	}
}

func TestFundETFDailyShareSizeAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","etf_name","total_share","total_size","nav","close","exchange"],"items":[["trade_date","ts_code","etf_name",4.5,5.5,6.5,7.5,"exchange"]]}}`))
	})

	items, err := api.ETFDailyShareSize(context.Background(), &FundETFDailyShareSizeParams{
		TSCode: "510330.SH",
		Fields: fundETFDailyShareSizeFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,etf_name,total_share,total_size,nav,close,exchange"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundETFDailyShareSizeItem{
		TradeDate:  "trade_date",
		TSCode:     "ts_code",
		EtfName:    "etf_name",
		TotalShare: 4.5,
		TotalSize:  5.5,
		Nav:        6.5,
		Close:      7.5,
		Exchange:   "exchange",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundETFDailyShareSizeAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ETFDailyShareSize(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundETFDailyShareSizeWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ETFDailyShareSize(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundETFDailyShareSizeAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ETFDailyShareSize(context.Background(), &FundETFDailyShareSizeParams{
		TSCode:    "510330.SH",
		TradeDate: "20251224",
		StartDate: "20250101",
		EndDate:   "20251224",
		Exchange:  ExchangeSSE,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "510330.SH",
		"trade_date": "20251224",
		"start_date": "20250101",
		"end_date":   "20251224",
		"exchange":   "SSE",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundETFDailyShareSizeInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundETFDailyShareSizeParams
	}{
		{"ts_code without suffix", &FundETFDailyShareSizeParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &FundETFDailyShareSizeParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &FundETFDailyShareSizeParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &FundETFDailyShareSizeParams{TSCode: "510330.SH", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &FundETFDailyShareSizeParams{TSCode: "510330.SH", TradeDate: "20180532"}},
		{"start_date with dashes", &FundETFDailyShareSizeParams{TSCode: "510330.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &FundETFDailyShareSizeParams{TSCode: "510330.SH", StartDate: "20180532"}},
		{"end_date with dashes", &FundETFDailyShareSizeParams{TSCode: "510330.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &FundETFDailyShareSizeParams{TSCode: "510330.SH", EndDate: "20180532"}},
		{"unknown exchange", &FundETFDailyShareSizeParams{TSCode: "510330.SH", Exchange: "CFFEX"}},
		{"unknown field", &FundETFDailyShareSizeParams{TSCode: "510330.SH", Fields: []string{FundETFDailyShareSizeFieldTradeDate, "gross_margin"}}},
		{"empty field", &FundETFDailyShareSizeParams{TSCode: "510330.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFDailyShareSize(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFDailyShareSizeInvalidRequestOption(t *testing.T) {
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

	params := &FundETFDailyShareSizeParams{
		TSCode: "510330.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFDailyShareSize(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFDailyShareSizeDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.ETFDailyShareSize(context.Background(), &FundETFDailyShareSizeParams{
		TSCode: "510330.SH",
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

func TestFundETFDailyShareSizeDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","total_share"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ETFDailyShareSize(context.Background(), &FundETFDailyShareSizeParams{
		TSCode: "510330.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundETFDailyShareSizeParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundETFDailyShareSizeParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundETFDailyShareSizeParams{
				TSCode:    "510330.SH",
				TradeDate: "20251224",
				StartDate: "20250101",
				EndDate:   "20251224",
				Exchange:  ExchangeSSE,
			},
			want: `{"ts_code":"510330.SH","trade_date":"20251224","start_date":"20250101","end_date":"20251224","exchange":"SSE"}`,
		},
		{
			name:   "no parameter",
			params: FundETFDailyShareSizeParams{},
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
