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

func TestFundETFDailyPriceLimit(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","pre_close","up_limit","down_limit","exchange"],"items":[["20260625","159001.SZ",100.001,110.001,90.001,"SZSE"],["20260625","159003.SZ",100.0,110.0,90.0,"SZSE"]]}}`))
	})

	items, err := api.ETFDailyPriceLimit(context.Background(), &FundETFDailyPriceLimitParams{
		TSCode: "159001.SZ",
		Fields: []string{
			FundETFDailyPriceLimitFieldTradeDate,
			FundETFDailyPriceLimitFieldTSCode,
			FundETFDailyPriceLimitFieldPreClose,
			FundETFDailyPriceLimitFieldUpLimit,
			FundETFDailyPriceLimitFieldDownLimit,
			FundETFDailyPriceLimitFieldExchange,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "etf_limit" {
		t.Fatalf("expected api_name %q, got %v", "etf_limit", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,pre_close,up_limit,down_limit,exchange" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,pre_close,up_limit,down_limit,exchange", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "159001.SZ" {
		t.Fatalf("expected ts_code %q, got %v", "159001.SZ", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20260625" {
		t.Errorf("expected trade_date %q, got %q", "20260625", first.TradeDate)
	}
	if first.TSCode != "159001.SZ" {
		t.Errorf("expected ts_code %q, got %q", "159001.SZ", first.TSCode)
	}
	if first.PreClose != 100.001 {
		t.Errorf("expected pre_close %v, got %v", 100.001, first.PreClose)
	}
	if first.UpLimit != 110.001 {
		t.Errorf("expected up_limit %v, got %v", 110.001, first.UpLimit)
	}
	if first.DownLimit != 90.001 {
		t.Errorf("expected down_limit %v, got %v", 90.001, first.DownLimit)
	}
	if first.Exchange != "SZSE" {
		t.Errorf("expected exchange %q, got %q", "SZSE", first.Exchange)
	}

	second := items[1]
	if second.TradeDate != "20260625" {
		t.Errorf("expected trade_date %q, got %q", "20260625", second.TradeDate)
	}
	if second.TSCode != "159003.SZ" {
		t.Errorf("expected ts_code %q, got %q", "159003.SZ", second.TSCode)
	}
	if second.PreClose != 100.0 {
		t.Errorf("expected pre_close %v, got %v", 100.0, second.PreClose)
	}
	if second.UpLimit != 110.0 {
		t.Errorf("expected up_limit %v, got %v", 110.0, second.UpLimit)
	}
	if second.DownLimit != 90.0 {
		t.Errorf("expected down_limit %v, got %v", 90.0, second.DownLimit)
	}
	if second.Exchange != "SZSE" {
		t.Errorf("expected exchange %q, got %q", "SZSE", second.Exchange)
	}
}

func TestFundETFDailyPriceLimitAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","pre_close","up_limit","down_limit","asset_type","exchange"],"items":[["trade_date","ts_code",3.5,4.5,5.5,"asset_type","exchange"]]}}`))
	})

	items, err := api.ETFDailyPriceLimit(context.Background(), &FundETFDailyPriceLimitParams{
		TSCode: "159001.SZ",
		Fields: FundETFDailyPriceLimitFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,pre_close,up_limit,down_limit,asset_type,exchange"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundETFDailyPriceLimitItem{
		TradeDate: "trade_date",
		TSCode:    "ts_code",
		PreClose:  3.5,
		UpLimit:   4.5,
		DownLimit: 5.5,
		AssetType: "asset_type",
		Exchange:  "exchange",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundETFDailyPriceLimitAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ETFDailyPriceLimit(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundETFDailyPriceLimitWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ETFDailyPriceLimit(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundETFDailyPriceLimitAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ETFDailyPriceLimit(context.Background(), &FundETFDailyPriceLimitParams{
		TSCode:    "159001.SZ",
		TradeDate: "20260625",
		StartDate: "20260624",
		EndDate:   "20260625",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "159001.SZ",
		"trade_date": "20260625",
		"start_date": "20260624",
		"end_date":   "20260625",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundETFDailyPriceLimitInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundETFDailyPriceLimitParams
	}{
		{"ts_code without suffix", &FundETFDailyPriceLimitParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &FundETFDailyPriceLimitParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &FundETFDailyPriceLimitParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &FundETFDailyPriceLimitParams{TSCode: "159001.SZ", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &FundETFDailyPriceLimitParams{TSCode: "159001.SZ", TradeDate: "20180532"}},
		{"start_date with dashes", &FundETFDailyPriceLimitParams{TSCode: "159001.SZ", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &FundETFDailyPriceLimitParams{TSCode: "159001.SZ", StartDate: "20180532"}},
		{"end_date with dashes", &FundETFDailyPriceLimitParams{TSCode: "159001.SZ", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &FundETFDailyPriceLimitParams{TSCode: "159001.SZ", EndDate: "20180532"}},
		{"unknown field", &FundETFDailyPriceLimitParams{TSCode: "159001.SZ", Fields: []string{FundETFDailyPriceLimitFieldTradeDate, "gross_margin"}}},
		{"empty field", &FundETFDailyPriceLimitParams{TSCode: "159001.SZ", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFDailyPriceLimit(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFDailyPriceLimitInvalidRequestOption(t *testing.T) {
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

	params := &FundETFDailyPriceLimitParams{
		TSCode: "159001.SZ",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFDailyPriceLimit(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFDailyPriceLimitDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ETFDailyPriceLimit(context.Background(), &FundETFDailyPriceLimitParams{
		TSCode: "159001.SZ",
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

func TestFundETFDailyPriceLimitDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","pre_close"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ETFDailyPriceLimit(context.Background(), &FundETFDailyPriceLimitParams{
		TSCode: "159001.SZ",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundETFDailyPriceLimitParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundETFDailyPriceLimitParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundETFDailyPriceLimitParams{
				TSCode:    "159001.SZ",
				TradeDate: "20260625",
				StartDate: "20260624",
				EndDate:   "20260625",
			},
			want: `{"ts_code":"159001.SZ","trade_date":"20260625","start_date":"20260624","end_date":"20260625"}`,
		},
		{
			name:   "no parameter",
			params: FundETFDailyPriceLimitParams{},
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
