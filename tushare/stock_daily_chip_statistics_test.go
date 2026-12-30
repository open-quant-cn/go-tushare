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

func TestStockDailyChipStatistics(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","his_low","his_high","winner_rate"],"items":[["600000.SH","20220429",0.72,12.16,3.52],["600000.SH","20220428",0.72,12.16,3.08]]}}`))
	})

	items, err := api.DailyChipStatistics(context.Background(), &StockDailyChipStatisticsParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockDailyChipStatisticsFieldTSCode,
			StockDailyChipStatisticsFieldTradeDate,
			StockDailyChipStatisticsFieldHisLow,
			StockDailyChipStatisticsFieldHisHigh,
			StockDailyChipStatisticsFieldWinnerRate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cyq_perf" {
		t.Fatalf("expected api_name %q, got %v", "cyq_perf", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,his_low,his_high,winner_rate" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,his_low,his_high,winner_rate", got)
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
	if first.HisLow != 0.72 {
		t.Errorf("expected his_low %v, got %v", 0.72, first.HisLow)
	}
	if first.HisHigh != 12.16 {
		t.Errorf("expected his_high %v, got %v", 12.16, first.HisHigh)
	}
	if first.WinnerRate != 3.52 {
		t.Errorf("expected winner_rate %v, got %v", 3.52, first.WinnerRate)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.TradeDate != "20220428" {
		t.Errorf("expected trade_date %q, got %q", "20220428", second.TradeDate)
	}
	if second.HisLow != 0.72 {
		t.Errorf("expected his_low %v, got %v", 0.72, second.HisLow)
	}
	if second.HisHigh != 12.16 {
		t.Errorf("expected his_high %v, got %v", 12.16, second.HisHigh)
	}
	if second.WinnerRate != 3.08 {
		t.Errorf("expected winner_rate %v, got %v", 3.08, second.WinnerRate)
	}
}

func TestStockDailyChipStatisticsAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","his_low","his_high","cost_5pct","cost_15pct","cost_50pct","cost_85pct","cost_95pct","weight_avg","winner_rate"],"items":[["ts_code","trade_date",3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5]]}}`))
	})

	items, err := api.DailyChipStatistics(context.Background(), &StockDailyChipStatisticsParams{
		TSCode: "600000.SH",
		Fields: StockDailyChipStatisticsFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,his_low,his_high,cost_5pct,cost_15pct,cost_50pct,cost_85pct,cost_95pct,weight_avg,winner_rate"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyChipStatisticsItem{
		TSCode:     "ts_code",
		TradeDate:  "trade_date",
		HisLow:     3.5,
		HisHigh:    4.5,
		Cost5pct:   5.5,
		Cost15pct:  6.5,
		Cost50pct:  7.5,
		Cost85pct:  8.5,
		Cost95pct:  9.5,
		WeightAvg:  10.5,
		WinnerRate: 11.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyChipStatisticsAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyChipStatistics(context.Background(), &StockDailyChipStatisticsParams{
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

func TestStockDailyChipStatisticsWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyChipStatistics(context.Background(), &StockDailyChipStatisticsParams{
		TSCode: "600000.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyChipStatisticsAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyChipStatistics(context.Background(), &StockDailyChipStatisticsParams{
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

	delete(params, "limit")
	delete(params, "offset")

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

func TestStockDailyChipStatisticsInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyChipStatisticsParams
	}{
		{"no parameter", nil},
		{"missing ts_code", &StockDailyChipStatisticsParams{}},
		{"ts_code without suffix", &StockDailyChipStatisticsParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockDailyChipStatisticsParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockDailyChipStatisticsParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockDailyChipStatisticsParams{TSCode: "600000.SH", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyChipStatisticsParams{TSCode: "600000.SH", TradeDate: "20180532"}},
		{"start_date with dashes", &StockDailyChipStatisticsParams{TSCode: "600000.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyChipStatisticsParams{TSCode: "600000.SH", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyChipStatisticsParams{TSCode: "600000.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyChipStatisticsParams{TSCode: "600000.SH", EndDate: "20180532"}},
		{"unknown field", &StockDailyChipStatisticsParams{TSCode: "600000.SH", Fields: []string{StockDailyChipStatisticsFieldTSCode, "gross_margin"}}},
		{"empty field", &StockDailyChipStatisticsParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyChipStatistics(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyChipStatisticsInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyChipStatisticsParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyChipStatistics(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyChipStatisticsPaginates(t *testing.T) {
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

		writeTestPage(t, w, stockDailyChipStatisticsPageSize, calls.Add(1) == 1)
	})

	items, err := api.DailyChipStatistics(context.Background(), &StockDailyChipStatisticsParams{
		TSCode: "600000.SH",
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*stockDailyChipStatisticsPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockDailyChipStatisticsPageSize, len(items))
	}

	if got := params[0]["limit"]; got != float64(stockDailyChipStatisticsPageSize) {
		t.Errorf("expected limit %d on the first page, got %v", stockDailyChipStatisticsPageSize, got)
	}
	if _, ok := params[0]["offset"]; ok {
		t.Errorf("expected no offset on the first page, got %v", params[0]["offset"])
	}
	if got := params[1]["offset"]; got != float64(stockDailyChipStatisticsPageSize) {
		t.Errorf("expected offset %d on the second page, got %v", stockDailyChipStatisticsPageSize, got)
	}
}

func TestStockDailyChipStatisticsStopsOnShortPage(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockDailyChipStatisticsPageSize-1, true)
	})

	items, err := api.DailyChipStatistics(context.Background(), &StockDailyChipStatisticsParams{
		TSCode: "600000.SH",
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	if len(items) != stockDailyChipStatisticsPageSize-1 {
		t.Fatalf("expected %d items, got %d", stockDailyChipStatisticsPageSize-1, len(items))
	}
}

func TestStockDailyChipStatisticsMaxPages(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockDailyChipStatisticsPageSize, true)
	})

	items, err := api.DailyChipStatistics(context.Background(), &StockDailyChipStatisticsParams{
		TSCode: "600000.SH",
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

	if len(items) != 2*stockDailyChipStatisticsPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockDailyChipStatisticsPageSize, len(items))
	}
}

func TestStockDailyChipStatisticsDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","his_low"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyChipStatistics(context.Background(), &StockDailyChipStatisticsParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyChipStatisticsParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyChipStatisticsParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyChipStatisticsParams{
				TSCode:    "600000.SH",
				TradeDate: "20220429",
				StartDate: "20220101",
				EndDate:   "20220429",
			},
			want: `{"ts_code":"600000.SH","trade_date":"20220429","start_date":"20220101","end_date":"20220429"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyChipStatisticsParams{},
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
