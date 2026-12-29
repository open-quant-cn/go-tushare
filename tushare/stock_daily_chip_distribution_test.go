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

func TestStockDailyChipDistribution(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","price","percent"],"items":[["600000.SH","20220429",8.96,0.56],["600000.SH","20220429",8.94,0.4]]}}`))
	})

	items, err := api.DailyChipDistribution(context.Background(), &StockDailyChipDistributionParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockDailyChipDistributionFieldTSCode,
			StockDailyChipDistributionFieldTradeDate,
			StockDailyChipDistributionFieldPrice,
			StockDailyChipDistributionFieldPercent,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cyq_chips" {
		t.Fatalf("expected api_name %q, got %v", "cyq_chips", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,price,percent" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,price,percent", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "600000.SH" {
		t.Fatalf("expected ts_code %q, got %v", "600000.SH", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.TradeDate != "20220429" {
		t.Errorf("expected trade_date %q, got %q", "20220429", first.TradeDate)
	}
	if first.Price != 8.96 {
		t.Errorf("expected price %v, got %v", 8.96, first.Price)
	}
	if first.Percent != 0.56 {
		t.Errorf("expected percent %v, got %v", 0.56, first.Percent)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.TradeDate != "20220429" {
		t.Errorf("expected trade_date %q, got %q", "20220429", second.TradeDate)
	}
	if second.Price != 8.94 {
		t.Errorf("expected price %v, got %v", 8.94, second.Price)
	}
	if second.Percent != 0.4 {
		t.Errorf("expected percent %v, got %v", 0.4, second.Percent)
	}
}

func TestStockDailyChipDistributionAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","price","percent"],"items":[["ts_code","trade_date",3.5,4.5]]}}`))
	})

	items, err := api.DailyChipDistribution(context.Background(), &StockDailyChipDistributionParams{
		TSCode: "600000.SH",
		Fields: stockDailyChipDistributionFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,price,percent"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyChipDistributionItem{
		TSCode:    "ts_code",
		TradeDate: "trade_date",
		Price:     3.5,
		Percent:   4.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyChipDistributionAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyChipDistribution(context.Background(), &StockDailyChipDistributionParams{
		TSCode: "600000.SH",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyChipDistributionWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyChipDistribution(context.Background(), &StockDailyChipDistributionParams{
		TSCode: "600000.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyChipDistributionAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyChipDistribution(context.Background(), &StockDailyChipDistributionParams{
		TSCode:    "600000.SH",
		TradeDate: "20220429",
		StartDate: "20220101",
		EndDate:   "20220429",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"trade_date": "20220429",
		"start_date": "20220101",
		"end_date":   "20220429",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyChipDistributionInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyChipDistributionParams
	}{
		{"no parameter", nil},
		{"missing ts_code", &StockDailyChipDistributionParams{}},
		{"ts_code without suffix", &StockDailyChipDistributionParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockDailyChipDistributionParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockDailyChipDistributionParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockDailyChipDistributionParams{TSCode: "600000.SH", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyChipDistributionParams{TSCode: "600000.SH", TradeDate: "20180532"}},
		{"start_date with dashes", &StockDailyChipDistributionParams{TSCode: "600000.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyChipDistributionParams{TSCode: "600000.SH", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyChipDistributionParams{TSCode: "600000.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyChipDistributionParams{TSCode: "600000.SH", EndDate: "20180532"}},
		{"unknown field", &StockDailyChipDistributionParams{TSCode: "600000.SH", Fields: []string{StockDailyChipDistributionFieldTSCode, "gross_margin"}}},
		{"empty field", &StockDailyChipDistributionParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyChipDistribution(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyChipDistributionInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyChipDistributionParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyChipDistribution(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyChipDistributionDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyChipDistribution(context.Background(), &StockDailyChipDistributionParams{
		TSCode: "600000.SH",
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

func TestStockDailyChipDistributionDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","price"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyChipDistribution(context.Background(), &StockDailyChipDistributionParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyChipDistributionParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyChipDistributionParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyChipDistributionParams{
				TSCode:    "600000.SH",
				TradeDate: "20220429",
				StartDate: "20220101",
				EndDate:   "20220429",
			},
			want: `{"ts_code":"600000.SH","trade_date":"20220429","start_date":"20220101","end_date":"20220429"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyChipDistributionParams{},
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
