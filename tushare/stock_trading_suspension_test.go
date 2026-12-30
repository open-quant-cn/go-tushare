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

func TestStockTradingSuspension(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","suspend_type"],"items":[["000029.SZ","20200312","S"],["300819.SZ","20200312","S"]]}}`))
	})

	items, err := api.TradingSuspension(context.Background(), &StockTradingSuspensionParams{
		TradeDate:   "20200312",
		SuspendType: StockTradingSuspensionTypeSuspend,
		Fields: []string{
			StockTradingSuspensionFieldTSCode,
			StockTradingSuspensionFieldTradeDate,
			StockTradingSuspensionFieldSuspendType,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "suspend_d" {
		t.Fatalf("expected api_name %q, got %v", "suspend_d", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,suspend_type" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,suspend_type", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20200312" {
		t.Fatalf("expected trade_date %q, got %v", "20200312", got)
	}

	if got := params["suspend_type"]; got != "S" {
		t.Fatalf("expected suspend_type %q, got %v", "S", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "000029.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000029.SZ", first.TSCode)
	}
	if first.TradeDate != "20200312" {
		t.Errorf("expected trade_date %q, got %q", "20200312", first.TradeDate)
	}
	if first.SuspendType != StockTradingSuspensionTypeSuspend {
		t.Errorf("expected suspend_type %q, got %q", StockTradingSuspensionTypeSuspend, first.SuspendType)
	}

	second := items[1]
	if second.TSCode != "300819.SZ" {
		t.Errorf("expected ts_code %q, got %q", "300819.SZ", second.TSCode)
	}
}

func TestStockTradingSuspensionAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","suspend_timing","suspend_type"],"items":[["300819.SZ","20200312","09:30-10:00","S"],["000029.SZ","20200312",null,"R"]]}}`))
	})

	items, err := api.TradingSuspension(context.Background(), &StockTradingSuspensionParams{
		TSCode: "300819.SZ",
		Fields: StockTradingSuspensionFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,suspend_timing,suspend_type"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	want := &StockTradingSuspensionItem{
		TSCode:        "300819.SZ",
		TradeDate:     "20200312",
		SuspendTiming: "09:30-10:00",
		SuspendType:   StockTradingSuspensionTypeSuspend,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}

	// The API returns a null suspend_timing for the stocks suspended the
	// whole day.
	want = &StockTradingSuspensionItem{
		TSCode:      "000029.SZ",
		TradeDate:   "20200312",
		SuspendType: StockTradingSuspensionTypeResume,
	}
	if !reflect.DeepEqual(items[1], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[1])
	}
}

func TestStockTradingSuspensionAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.TradingSuspension(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockTradingSuspensionWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.TradingSuspension(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockTradingSuspensionAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.TradingSuspension(context.Background(), &StockTradingSuspensionParams{
		TSCode:      "000029.SZ,600000.SH",
		TradeDate:   "20200312",
		StartDate:   "20200301",
		EndDate:     "20200312",
		SuspendType: StockTradingSuspensionTypeResume,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":      "000029.SZ,600000.SH",
		"trade_date":   "20200312",
		"start_date":   "20200301",
		"end_date":     "20200312",
		"suspend_type": "R",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockTradingSuspensionMinDate(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.TradingSuspension(context.Background(), &StockTradingSuspensionParams{TradeDate: stockTradingSuspensionMinDate}); err != nil {
		t.Fatalf("expected %s to be accepted, got %v", stockTradingSuspensionMinDate, err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
}

func TestStockTradingSuspensionInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockTradingSuspensionParams
	}{
		{"ts_code without suffix", &StockTradingSuspensionParams{TSCode: "000029"}},
		{"ts_code with an unknown suffix", &StockTradingSuspensionParams{TSCode: "000029.HK"}},
		{"ts_code with a space", &StockTradingSuspensionParams{TSCode: "000029.SZ, 600000.SH"}},
		{"trade_date with dashes", &StockTradingSuspensionParams{TradeDate: "2020-03-12"}},
		{"trade_date out of the calendar", &StockTradingSuspensionParams{TradeDate: "20200332"}},
		{"trade_date before the first date", &StockTradingSuspensionParams{TradeDate: "20000102"}},
		{"start_date with dashes", &StockTradingSuspensionParams{StartDate: "2020-03-01"}},
		{"start_date out of the calendar", &StockTradingSuspensionParams{StartDate: "20200332"}},
		{"start_date before the first date", &StockTradingSuspensionParams{StartDate: "19991231"}},
		{"end_date with dashes", &StockTradingSuspensionParams{EndDate: "2020-03-12"}},
		{"end_date out of the calendar", &StockTradingSuspensionParams{EndDate: "20200332"}},
		{"end_date before the first date", &StockTradingSuspensionParams{EndDate: "20000102"}},
		{"unknown suspend_type", &StockTradingSuspensionParams{SuspendType: "X"}},
		{"lowercase suspend_type", &StockTradingSuspensionParams{SuspendType: "s"}},
		{"unknown field", &StockTradingSuspensionParams{Fields: []string{StockTradingSuspensionFieldTSCode, "industry"}}},
		{"empty field", &StockTradingSuspensionParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.TradingSuspension(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockTradingSuspensionInvalidRequestOption(t *testing.T) {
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
			if _, err := api.TradingSuspension(context.Background(), nil, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockTradingSuspensionDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["000029.SZ"]],"has_more":true}}`))
	})

	if _, err := api.TradingSuspension(context.Background(), &StockTradingSuspensionParams{TSCode: "000029.SZ"}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockTradingSuspensionDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date"],"items":[["000029.SZ",20200312]]}}`))
	})

	items, err := api.TradingSuspension(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockTradingSuspensionParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockTradingSuspensionParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockTradingSuspensionParams{
				TSCode:      "000029.SZ",
				TradeDate:   "20200312",
				StartDate:   "20200301",
				EndDate:     "20200312",
				SuspendType: StockTradingSuspensionTypeSuspend,
				Fields:      []string{StockTradingSuspensionFieldTSCode, StockTradingSuspensionFieldSuspendType},
			},
			want: `{"ts_code":"000029.SZ","trade_date":"20200312","start_date":"20200301","end_date":"20200312","suspend_type":"S"}`,
		},
		{
			name:   "no parameter",
			params: StockTradingSuspensionParams{},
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
