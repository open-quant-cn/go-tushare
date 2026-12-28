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

func TestStockDailyPriceLimit(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","up_limit","down_limit"],"items":[["20180718","000001.SZ",9.59,7.85],["20180718","600000.SH",11.09,9.08]]}}`))
	})

	items, err := api.DailyPriceLimit(context.Background(), &StockDailyPriceLimitParams{
		TradeDate: "20180718",
		Fields: []string{
			StockDailyPriceLimitFieldTradeDate,
			StockDailyPriceLimitFieldTSCode,
			StockDailyPriceLimitFieldUpLimit,
			StockDailyPriceLimitFieldDownLimit,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stk_limit" {
		t.Fatalf("expected api_name %q, got %v", "stk_limit", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,up_limit,down_limit" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,up_limit,down_limit", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20180718" {
		t.Fatalf("expected trade_date %q, got %v", "20180718", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20180718" {
		t.Errorf("expected trade_date %q, got %q", "20180718", first.TradeDate)
	}
	if first.TSCode != "000001.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000001.SZ", first.TSCode)
	}
	if first.UpLimit != 9.59 {
		t.Errorf("expected up_limit %v, got %v", 9.59, first.UpLimit)
	}
	if first.DownLimit != 7.85 {
		t.Errorf("expected down_limit %v, got %v", 7.85, first.DownLimit)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.UpLimit != 11.09 {
		t.Errorf("expected up_limit %v, got %v", 11.09, second.UpLimit)
	}
}

func TestStockDailyPriceLimitAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","pre_close","up_limit","down_limit","asset_type","exchange"],"items":[["20180718","000001.SZ",8.72,9.59,7.85,"STK","SZSE"]]}}`))
	})

	items, err := api.DailyPriceLimit(context.Background(), &StockDailyPriceLimitParams{
		TSCode: "000001.SZ",
		Fields: stockDailyPriceLimitFields,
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

	want := &StockDailyPriceLimitItem{
		TradeDate: "20180718",
		TSCode:    "000001.SZ",
		PreClose:  8.72,
		UpLimit:   9.59,
		DownLimit: 7.85,
		AssetType: "STK",
		Exchange:  ExchangeSZSE,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyPriceLimitAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyPriceLimit(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyPriceLimitWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyPriceLimit(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyPriceLimitAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyPriceLimit(context.Background(), &StockDailyPriceLimitParams{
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

func TestStockDailyPriceLimitMinDate(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyPriceLimit(context.Background(), &StockDailyPriceLimitParams{TradeDate: stockDailyPriceLimitMinDate}); err != nil {
		t.Fatalf("expected %s to be accepted, got %v", stockDailyPriceLimitMinDate, err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
}

func TestStockDailyPriceLimitInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyPriceLimitParams
	}{
		{"ts_code without suffix", &StockDailyPriceLimitParams{TSCode: "000001"}},
		{"ts_code with an unknown suffix", &StockDailyPriceLimitParams{TSCode: "000001.HK"}},
		{"ts_code with a space", &StockDailyPriceLimitParams{TSCode: "000001.SZ, 600000.SH"}},
		{"trade_date with dashes", &StockDailyPriceLimitParams{TradeDate: "2018-07-18"}},
		{"trade_date out of the calendar", &StockDailyPriceLimitParams{TradeDate: "20180732"}},
		{"trade_date before the first date", &StockDailyPriceLimitParams{TradeDate: "20070103"}},
		{"start_date with dashes", &StockDailyPriceLimitParams{StartDate: "2018-07-01"}},
		{"start_date out of the calendar", &StockDailyPriceLimitParams{StartDate: "20180732"}},
		{"start_date before the first date", &StockDailyPriceLimitParams{StartDate: "20061231"}},
		{"end_date with dashes", &StockDailyPriceLimitParams{EndDate: "2018-07-18"}},
		{"end_date out of the calendar", &StockDailyPriceLimitParams{EndDate: "20180732"}},
		{"end_date before the first date", &StockDailyPriceLimitParams{EndDate: "20070103"}},
		{"unknown field", &StockDailyPriceLimitParams{Fields: []string{StockDailyPriceLimitFieldUpLimit, "industry"}}},
		{"empty field", &StockDailyPriceLimitParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyPriceLimit(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyPriceLimitInvalidRequestOption(t *testing.T) {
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
			if _, err := api.DailyPriceLimit(context.Background(), nil, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyPriceLimitDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyPriceLimit(context.Background(), &StockDailyPriceLimitParams{TSCode: "000001.SZ"}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockDailyPriceLimitDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","up_limit"],"items":[["000001.SZ","9.59"]]}}`))
	})

	items, err := api.DailyPriceLimit(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyPriceLimitParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyPriceLimitParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyPriceLimitParams{
				TSCode:    "000001.SZ",
				TradeDate: "20180718",
				StartDate: "20180701",
				EndDate:   "20180718",
				Fields:    []string{StockDailyPriceLimitFieldUpLimit, StockDailyPriceLimitFieldDownLimit},
			},
			want: `{"ts_code":"000001.SZ","trade_date":"20180718","start_date":"20180701","end_date":"20180718"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyPriceLimitParams{},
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
