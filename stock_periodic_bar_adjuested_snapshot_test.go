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

func TestStockPeriodicBarAdjuestedSnapshot(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","freq","close"],"items":[["600000.SH","20250117","week",11.45],["600000.SH","20250110","week",11.3]]}}`))
	})

	items, err := api.PeriodicBarAdjuestedSnapshot(context.Background(), &StockPeriodicBarAdjuestedSnapshotParams{
		TSCode: "600000.SH",
		Freq:   StockPeriodicBarAdjuestedSnapshotFreqWeek,
		Fields: []string{
			StockPeriodicBarAdjuestedSnapshotFieldTSCode,
			StockPeriodicBarAdjuestedSnapshotFieldTradeDate,
			StockPeriodicBarAdjuestedSnapshotFieldFreq,
			StockPeriodicBarAdjuestedSnapshotFieldClose,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stk_week_month_adj" {
		t.Fatalf("expected api_name %q, got %v", "stk_week_month_adj", got)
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

	if got := params["ts_code"]; got != "600000.SH" {
		t.Fatalf("expected ts_code %q, got %v", "600000.SH", got)
	}

	if got := params["freq"]; got != "week" {
		t.Fatalf("expected freq %q, got %v", "week", got)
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
	if first.TradeDate != "20250117" {
		t.Errorf("expected trade_date %q, got %q", "20250117", first.TradeDate)
	}
	if first.Freq != StockPeriodicBarAdjuestedSnapshotFreqWeek {
		t.Errorf("expected freq %q, got %q", StockPeriodicBarAdjuestedSnapshotFreqWeek, first.Freq)
	}
	if first.Close != 11.45 {
		t.Errorf("expected close %v, got %v", 11.45, first.Close)
	}

	second := items[1]
	if second.TradeDate != "20250110" {
		t.Errorf("expected trade_date %q, got %q", "20250110", second.TradeDate)
	}
	if second.Close != 11.3 {
		t.Errorf("expected close %v, got %v", 11.3, second.Close)
	}
}

func TestStockPeriodicBarAdjuestedSnapshotAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","end_date","freq","open","high","low","close","pre_close","open_qfq","high_qfq","low_qfq","close_qfq","open_hfq","high_hfq","low_hfq","close_hfq","vol","amount","change","pct_chg"],"items":[["600000.SH","20250117","20250116","week",11.25,11.59,11.08,11.45,11.3,11.25,11.59,11.08,11.45,1437.57,1481.02,1415.85,1463.13,4353954.8,4963695.53,0.15,0.01]]}}`))
	})

	items, err := api.PeriodicBarAdjuestedSnapshot(context.Background(), &StockPeriodicBarAdjuestedSnapshotParams{
		TSCode: "600000.SH",
		Freq:   StockPeriodicBarAdjuestedSnapshotFreqWeek,
		Fields: stockPeriodicBarAdjuestedSnapshotFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,end_date,freq,open,high,low,close,pre_close,open_qfq,high_qfq,low_qfq,close_qfq,open_hfq,high_hfq,low_hfq,close_hfq,vol,amount,change,pct_chg"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockPeriodicBarAdjuestedSnapshotItem{
		TSCode:    "600000.SH",
		TradeDate: "20250117",
		EndDate:   "20250116",
		Freq:      StockPeriodicBarAdjuestedSnapshotFreqWeek,
		Open:      11.25,
		High:      11.59,
		Low:       11.08,
		Close:     11.45,
		PreClose:  11.3,
		OpenQFQ:   11.25,
		HighQFQ:   11.59,
		LowQFQ:    11.08,
		CloseQFQ:  11.45,
		OpenHFQ:   1437.57,
		HighHFQ:   1481.02,
		LowHFQ:    1415.85,
		CloseHFQ:  1463.13,
		Vol:       4353954.8,
		Amount:    4963695.53,
		Change:    0.15,
		PctChg:    0.01,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockPeriodicBarAdjuestedSnapshotAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.PeriodicBarAdjuestedSnapshot(context.Background(), &StockPeriodicBarAdjuestedSnapshotParams{
		Freq: StockPeriodicBarAdjuestedSnapshotFreqMonth,
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockPeriodicBarAdjuestedSnapshotWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.PeriodicBarAdjuestedSnapshot(context.Background(), &StockPeriodicBarAdjuestedSnapshotParams{
		Freq: StockPeriodicBarAdjuestedSnapshotFreqMonth,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockPeriodicBarAdjuestedSnapshotAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.PeriodicBarAdjuestedSnapshot(context.Background(), &StockPeriodicBarAdjuestedSnapshotParams{
		TSCode:    "600000.SH",
		TradeDate: "20250117",
		StartDate: "20250101",
		EndDate:   "20250117",
		Freq:      StockPeriodicBarAdjuestedSnapshotFreqWeek,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"trade_date": "20250117",
		"start_date": "20250101",
		"end_date":   "20250117",
		"freq":       "week",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockPeriodicBarAdjuestedSnapshotInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockPeriodicBarAdjuestedSnapshotParams
	}{
		{"no parameter", nil},
		{"missing freq", &StockPeriodicBarAdjuestedSnapshotParams{TSCode: "600000.SH"}},
		{"unknown freq", &StockPeriodicBarAdjuestedSnapshotParams{Freq: "weekly"}},
		{"uppercase freq", &StockPeriodicBarAdjuestedSnapshotParams{Freq: "WEEK"}},
		{"ts_code without suffix", &StockPeriodicBarAdjuestedSnapshotParams{TSCode: "600000", Freq: StockPeriodicBarAdjuestedSnapshotFreqWeek}},
		{"ts_code with an unknown suffix", &StockPeriodicBarAdjuestedSnapshotParams{TSCode: "600000.HK", Freq: StockPeriodicBarAdjuestedSnapshotFreqWeek}},
		{"ts_code with a space", &StockPeriodicBarAdjuestedSnapshotParams{TSCode: "600000.SH, 600036.SH", Freq: StockPeriodicBarAdjuestedSnapshotFreqWeek}},
		{"trade_date with dashes", &StockPeriodicBarAdjuestedSnapshotParams{TradeDate: "2025-01-17", Freq: StockPeriodicBarAdjuestedSnapshotFreqWeek}},
		{"trade_date out of the calendar", &StockPeriodicBarAdjuestedSnapshotParams{TradeDate: "20250132", Freq: StockPeriodicBarAdjuestedSnapshotFreqWeek}},
		{"start_date with dashes", &StockPeriodicBarAdjuestedSnapshotParams{StartDate: "2025-01-01", Freq: StockPeriodicBarAdjuestedSnapshotFreqWeek}},
		{"start_date out of the calendar", &StockPeriodicBarAdjuestedSnapshotParams{StartDate: "20250132", Freq: StockPeriodicBarAdjuestedSnapshotFreqWeek}},
		{"end_date with dashes", &StockPeriodicBarAdjuestedSnapshotParams{EndDate: "2025-01-17", Freq: StockPeriodicBarAdjuestedSnapshotFreqWeek}},
		{"end_date out of the calendar", &StockPeriodicBarAdjuestedSnapshotParams{EndDate: "20250132", Freq: StockPeriodicBarAdjuestedSnapshotFreqWeek}},
		{"unknown field", &StockPeriodicBarAdjuestedSnapshotParams{Freq: StockPeriodicBarAdjuestedSnapshotFreqWeek, Fields: []string{StockPeriodicBarAdjuestedSnapshotFieldClose, "turnover_rate"}}},
		{"empty field", &StockPeriodicBarAdjuestedSnapshotParams{Freq: StockPeriodicBarAdjuestedSnapshotFreqWeek, Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.PeriodicBarAdjuestedSnapshot(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockPeriodicBarAdjuestedSnapshotInvalidRequestOption(t *testing.T) {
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

	params := &StockPeriodicBarAdjuestedSnapshotParams{Freq: StockPeriodicBarAdjuestedSnapshotFreqWeek}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.PeriodicBarAdjuestedSnapshot(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockPeriodicBarAdjuestedSnapshotDoesNotPaginate(t *testing.T) {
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

	if _, err := api.PeriodicBarAdjuestedSnapshot(context.Background(), &StockPeriodicBarAdjuestedSnapshotParams{
		TSCode: "600000.SH",
		Freq:   StockPeriodicBarAdjuestedSnapshotFreqWeek,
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

func TestStockPeriodicBarAdjuestedSnapshotDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","close"],"items":[["600000.SH","11.45"]]}}`))
	})

	items, err := api.PeriodicBarAdjuestedSnapshot(context.Background(), &StockPeriodicBarAdjuestedSnapshotParams{
		Freq: StockPeriodicBarAdjuestedSnapshotFreqWeek,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockPeriodicBarAdjuestedSnapshotParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockPeriodicBarAdjuestedSnapshotParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockPeriodicBarAdjuestedSnapshotParams{
				TSCode:    "600000.SH",
				TradeDate: "20250117",
				StartDate: "20250101",
				EndDate:   "20250117",
				Freq:      StockPeriodicBarAdjuestedSnapshotFreqMonth,
				Fields:    []string{StockPeriodicBarAdjuestedSnapshotFieldClose, StockPeriodicBarAdjuestedSnapshotFieldCloseQFQ},
			},
			want: `{"ts_code":"600000.SH","trade_date":"20250117","start_date":"20250101","end_date":"20250117","freq":"month"}`,
		},
		{
			name:   "no parameter",
			params: StockPeriodicBarAdjuestedSnapshotParams{},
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
