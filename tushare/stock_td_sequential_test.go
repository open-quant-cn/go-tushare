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

func TestStockTDSequential(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","freq","up_count","down_count"],"items":[["600000.SH","2025-01-17 00:00:00","daily",3,0],["600000.SH","2025-01-16 00:00:00","daily",2,0]]}}`))
	})

	items, err := api.TDSequential(context.Background(), &StockTDSequentialParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockTDSequentialFieldTSCode,
			StockTDSequentialFieldTradeDate,
			StockTDSequentialFieldFreq,
			StockTDSequentialFieldUpCount,
			StockTDSequentialFieldDownCount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stk_nineturn" {
		t.Fatalf("expected api_name %q, got %v", "stk_nineturn", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,freq,up_count,down_count" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,freq,up_count,down_count", got)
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
	if first.TradeDate != "2025-01-17 00:00:00" {
		t.Errorf("expected trade_date %q, got %q", "2025-01-17 00:00:00", first.TradeDate)
	}
	if first.Freq != "daily" {
		t.Errorf("expected freq %q, got %q", "daily", first.Freq)
	}
	if first.UpCount != 3 {
		t.Errorf("expected up_count %v, got %v", 3, first.UpCount)
	}
	if first.DownCount != 0 {
		t.Errorf("expected down_count %v, got %v", 0, first.DownCount)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.TradeDate != "2025-01-16 00:00:00" {
		t.Errorf("expected trade_date %q, got %q", "2025-01-16 00:00:00", second.TradeDate)
	}
	if second.Freq != "daily" {
		t.Errorf("expected freq %q, got %q", "daily", second.Freq)
	}
	if second.UpCount != 2 {
		t.Errorf("expected up_count %v, got %v", 2, second.UpCount)
	}
	if second.DownCount != 0 {
		t.Errorf("expected down_count %v, got %v", 0, second.DownCount)
	}
}

func TestStockTDSequentialAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","freq","open","high","low","close","vol","amount","up_count","down_count","nine_up_turn","nine_down_turn"],"items":[["ts_code","trade_date","freq",4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,"nine_up_turn","nine_down_turn"]]}}`))
	})

	items, err := api.TDSequential(context.Background(), &StockTDSequentialParams{
		TSCode: "600000.SH",
		Fields: stockTDSequentialFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,freq,open,high,low,close,vol,amount,up_count,down_count,nine_up_turn,nine_down_turn"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockTDSequentialItem{
		TSCode:       "ts_code",
		TradeDate:    "trade_date",
		Freq:         "freq",
		Open:         4.5,
		High:         5.5,
		Low:          6.5,
		Close:        7.5,
		Vol:          8.5,
		Amount:       9.5,
		UpCount:      10.5,
		DownCount:    11.5,
		NineUpTurn:   "nine_up_turn",
		NineDownTurn: "nine_down_turn",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockTDSequentialAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.TDSequential(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockTDSequentialWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.TDSequential(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockTDSequentialAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.TDSequential(context.Background(), &StockTDSequentialParams{
		TSCode:    "600000.SH",
		TradeDate: "2025-01-17 00:00:00",
		Freq:      StockTDSequentialFreqDaily,
		StartDate: "2025-01-01 00:00:00",
		EndDate:   "2025-01-17 00:00:00",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"trade_date": "2025-01-17 00:00:00",
		"freq":       "daily",
		"start_date": "2025-01-01 00:00:00",
		"end_date":   "2025-01-17 00:00:00",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockTDSequentialInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockTDSequentialParams
	}{
		{"ts_code without suffix", &StockTDSequentialParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockTDSequentialParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockTDSequentialParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date without the separators", &StockTDSequentialParams{TSCode: "600000.SH", TradeDate: "20250117"}},
		{"trade_date with slashes", &StockTDSequentialParams{TSCode: "600000.SH", TradeDate: "2025/01/17"}},
		{"trade_date out of the calendar", &StockTDSequentialParams{TSCode: "600000.SH", TradeDate: "2025-01-32 00:00:00"}},
		{"trade_date without the time", &StockTDSequentialParams{TSCode: "600000.SH", TradeDate: "2025-01-17"}},
		{"unknown freq", &StockTDSequentialParams{TSCode: "600000.SH", Freq: "60min"}},
		{"start_date without the separators", &StockTDSequentialParams{TSCode: "600000.SH", StartDate: "20250117"}},
		{"start_date with slashes", &StockTDSequentialParams{TSCode: "600000.SH", StartDate: "2025/01/17"}},
		{"start_date out of the calendar", &StockTDSequentialParams{TSCode: "600000.SH", StartDate: "2025-01-32 00:00:00"}},
		{"start_date without the time", &StockTDSequentialParams{TSCode: "600000.SH", StartDate: "2025-01-17"}},
		{"end_date without the separators", &StockTDSequentialParams{TSCode: "600000.SH", EndDate: "20250117"}},
		{"end_date with slashes", &StockTDSequentialParams{TSCode: "600000.SH", EndDate: "2025/01/17"}},
		{"end_date out of the calendar", &StockTDSequentialParams{TSCode: "600000.SH", EndDate: "2025-01-32 00:00:00"}},
		{"end_date without the time", &StockTDSequentialParams{TSCode: "600000.SH", EndDate: "2025-01-17"}},
		{"unknown field", &StockTDSequentialParams{TSCode: "600000.SH", Fields: []string{StockTDSequentialFieldTSCode, "gross_margin"}}},
		{"empty field", &StockTDSequentialParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.TDSequential(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockTDSequentialInvalidRequestOption(t *testing.T) {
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

	params := &StockTDSequentialParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.TDSequential(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockTDSequentialDoesNotPaginate(t *testing.T) {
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

	if _, err := api.TDSequential(context.Background(), &StockTDSequentialParams{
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

func TestStockTDSequentialDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","open"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.TDSequential(context.Background(), &StockTDSequentialParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockTDSequentialParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockTDSequentialParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockTDSequentialParams{
				TSCode:    "600000.SH",
				TradeDate: "2025-01-17 00:00:00",
				Freq:      StockTDSequentialFreqDaily,
				StartDate: "2025-01-01 00:00:00",
				EndDate:   "2025-01-17 00:00:00",
			},
			want: `{"ts_code":"600000.SH","trade_date":"2025-01-17 00:00:00","freq":"daily","start_date":"2025-01-01 00:00:00","end_date":"2025-01-17 00:00:00"}`,
		},
		{
			name:   "no parameter",
			params: StockTDSequentialParams{},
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
