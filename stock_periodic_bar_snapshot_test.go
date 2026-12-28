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

func TestStockPeriodicBarSnapshot(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","freq","close"],"items":[["600137.SH","20251024","week",11.68],["600236.SH","20251024","week",7.35]]}}`))
	})

	items, err := api.PeriodicBarSnapshot(context.Background(), &StockPeriodicBarSnapshotParams{
		TradeDate: "20251024",
		Freq:      StockPeriodicBarSnapshotFreqWeek,
		Fields: []string{
			StockPeriodicBarSnapshotFieldTSCode,
			StockPeriodicBarSnapshotFieldTradeDate,
			StockPeriodicBarSnapshotFieldFreq,
			StockPeriodicBarSnapshotFieldClose,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stk_weekly_monthly" {
		t.Fatalf("expected api_name %q, got %v", "stk_weekly_monthly", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,freq,close" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,freq,close", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20251024" {
		t.Fatalf("expected trade_date %q, got %v", "20251024", got)
	}

	if got := params["freq"]; got != "week" {
		t.Fatalf("expected freq %q, got %v", "week", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600137.SH" {
		t.Errorf("expected ts_code %q, got %q", "600137.SH", first.TSCode)
	}
	if first.TradeDate != "20251024" {
		t.Errorf("expected trade_date %q, got %q", "20251024", first.TradeDate)
	}
	if first.Freq != StockPeriodicBarSnapshotFreqWeek {
		t.Errorf("expected freq %q, got %q", StockPeriodicBarSnapshotFreqWeek, first.Freq)
	}
	if first.Close != 11.68 {
		t.Errorf("expected close %v, got %v", 11.68, first.Close)
	}

	second := items[1]
	if second.TSCode != "600236.SH" {
		t.Errorf("expected ts_code %q, got %q", "600236.SH", second.TSCode)
	}
	if second.Close != 7.35 {
		t.Errorf("expected close %v, got %v", 7.35, second.Close)
	}
}

func TestStockPeriodicBarSnapshotAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","end_date","freq","open","high","low","close","pre_close","vol","amount","change","pct_chg"],"items":[["600137.SH","20251024","20251023","week",10.5,11.86,10.42,11.68,10.45,386122,429206.49,1.23,11.78]]}}`))
	})

	items, err := api.PeriodicBarSnapshot(context.Background(), &StockPeriodicBarSnapshotParams{
		TSCode: "600137.SH",
		Freq:   StockPeriodicBarSnapshotFreqWeek,
		Fields: stockPeriodicBarSnapshotFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,end_date,freq,open,high,low,close,pre_close,vol,amount,change,pct_chg"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockPeriodicBarSnapshotItem{
		TSCode:    "600137.SH",
		TradeDate: "20251024",
		EndDate:   "20251023",
		Freq:      StockPeriodicBarSnapshotFreqWeek,
		Open:      10.5,
		High:      11.86,
		Low:       10.42,
		Close:     11.68,
		PreClose:  10.45,
		Vol:       386122,
		Amount:    429206.49,
		Change:    1.23,
		PctChg:    11.78,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockPeriodicBarSnapshotAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.PeriodicBarSnapshot(context.Background(), &StockPeriodicBarSnapshotParams{
		Freq: StockPeriodicBarSnapshotFreqMonth,
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockPeriodicBarSnapshotWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.PeriodicBarSnapshot(context.Background(), &StockPeriodicBarSnapshotParams{
		Freq: StockPeriodicBarSnapshotFreqMonth,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockPeriodicBarSnapshotAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.PeriodicBarSnapshot(context.Background(), &StockPeriodicBarSnapshotParams{
		TSCode:    "600137.SH",
		TradeDate: "20251024",
		StartDate: "20251001",
		EndDate:   "20251024",
		Freq:      StockPeriodicBarSnapshotFreqWeek,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600137.SH",
		"trade_date": "20251024",
		"start_date": "20251001",
		"end_date":   "20251024",
		"freq":       "week",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockPeriodicBarSnapshotInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockPeriodicBarSnapshotParams
	}{
		{"no parameter", nil},
		{"missing freq", &StockPeriodicBarSnapshotParams{TSCode: "600137.SH"}},
		{"unknown freq", &StockPeriodicBarSnapshotParams{Freq: "weekly"}},
		{"uppercase freq", &StockPeriodicBarSnapshotParams{Freq: "WEEK"}},
		{"ts_code without suffix", &StockPeriodicBarSnapshotParams{TSCode: "600137", Freq: StockPeriodicBarSnapshotFreqWeek}},
		{"ts_code with an unknown suffix", &StockPeriodicBarSnapshotParams{TSCode: "600137.HK", Freq: StockPeriodicBarSnapshotFreqWeek}},
		{"ts_code with a space", &StockPeriodicBarSnapshotParams{TSCode: "600137.SH, 600236.SH", Freq: StockPeriodicBarSnapshotFreqWeek}},
		{"trade_date with dashes", &StockPeriodicBarSnapshotParams{TradeDate: "2025-10-24", Freq: StockPeriodicBarSnapshotFreqWeek}},
		{"trade_date out of the calendar", &StockPeriodicBarSnapshotParams{TradeDate: "20251032", Freq: StockPeriodicBarSnapshotFreqWeek}},
		{"start_date with dashes", &StockPeriodicBarSnapshotParams{StartDate: "2025-10-01", Freq: StockPeriodicBarSnapshotFreqWeek}},
		{"start_date out of the calendar", &StockPeriodicBarSnapshotParams{StartDate: "20251032", Freq: StockPeriodicBarSnapshotFreqWeek}},
		{"end_date with dashes", &StockPeriodicBarSnapshotParams{EndDate: "2025-10-24", Freq: StockPeriodicBarSnapshotFreqWeek}},
		{"end_date out of the calendar", &StockPeriodicBarSnapshotParams{EndDate: "20251032", Freq: StockPeriodicBarSnapshotFreqWeek}},
		{"unknown field", &StockPeriodicBarSnapshotParams{Freq: StockPeriodicBarSnapshotFreqWeek, Fields: []string{StockPeriodicBarSnapshotFieldClose, "close_qfq"}}},
		{"empty field", &StockPeriodicBarSnapshotParams{Freq: StockPeriodicBarSnapshotFreqWeek, Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.PeriodicBarSnapshot(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockPeriodicBarSnapshotInvalidRequestOption(t *testing.T) {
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

	params := &StockPeriodicBarSnapshotParams{Freq: StockPeriodicBarSnapshotFreqWeek}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.PeriodicBarSnapshot(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockPeriodicBarSnapshotDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["600137.SH"]],"has_more":true}}`))
	})

	if _, err := api.PeriodicBarSnapshot(context.Background(), &StockPeriodicBarSnapshotParams{
		TSCode: "600137.SH",
		Freq:   StockPeriodicBarSnapshotFreqWeek,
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

func TestStockPeriodicBarSnapshotDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","close"],"items":[["600137.SH","11.68"]]}}`))
	})

	items, err := api.PeriodicBarSnapshot(context.Background(), &StockPeriodicBarSnapshotParams{
		Freq: StockPeriodicBarSnapshotFreqWeek,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockPeriodicBarSnapshotParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockPeriodicBarSnapshotParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockPeriodicBarSnapshotParams{
				TSCode:    "600137.SH",
				TradeDate: "20251024",
				StartDate: "20251001",
				EndDate:   "20251024",
				Freq:      StockPeriodicBarSnapshotFreqMonth,
				Fields:    []string{StockPeriodicBarSnapshotFieldClose, StockPeriodicBarSnapshotFieldPctChg},
			},
			want: `{"ts_code":"600137.SH","trade_date":"20251024","start_date":"20251001","end_date":"20251024","freq":"month"}`,
		},
		{
			name:   "no parameter",
			params: StockPeriodicBarSnapshotParams{},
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
