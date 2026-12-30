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

func TestFuturesMinuteBar(t *testing.T) {
	var body map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_time","open","close","high","low","vol","amount","oi"],"items":[["ts_code","trade_time",1.5,2.5,3.5,4.5,1,5.5,6.5]]}}`))
	})

	items, err := api.FuturesMinuteBar(context.Background(), &FuturesMinuteBarParams{
		TSCode:    "CU2310.SHF",
		Freq:      MinuteBarFreq1Min,
		StartDate: "2025-01-02 09:00:00",
		EndDate:   "2025-01-02 19:00:00",
		Fields: []string{
			FuturesMinuteBarFieldTSCode,
			FuturesMinuteBarFieldTradeTime,
			FuturesMinuteBarFieldOpen,
			FuturesMinuteBarFieldClose,
			FuturesMinuteBarFieldHigh,
			FuturesMinuteBarFieldLow,
			FuturesMinuteBarFieldVol,
			FuturesMinuteBarFieldAmount,
			FuturesMinuteBarFieldOI,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "ft_mins" {
		t.Fatalf("expected api_name %q, got %v", "ft_mins", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_time,open,close,high,low,vol,amount,oi" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_time,open,close,high,low,vol,amount,oi", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":    "CU2310.SHF",
		"freq":       "1min",
		"start_date": "2025-01-02 09:00:00",
		"end_date":   "2025-01-02 19:00:00",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FuturesMinuteBarItem{
		TSCode:    "ts_code",
		TradeTime: "trade_time",
		Open:      1.5,
		Close:     2.5,
		High:      3.5,
		Low:       4.5,
		Vol:       1,
		Amount:    5.5,
		OI:        6.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFuturesMinuteBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FuturesMinuteBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: FuturesMinuteBarParams{
				TSCode:    "CU2310.SHF",
				Freq:      MinuteBarFreq1Min,
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-01-02 19:00:00",
			},
			want: `{"ts_code":"CU2310.SHF","freq":"1min","start_date":"2025-01-02 09:00:00","end_date":"2025-01-02 19:00:00"}`,
		},
		{
			name:   "no parameter",
			params: FuturesMinuteBarParams{},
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

func TestFuturesMinuteBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FuturesMinuteBarParams
	}{
		{
			name: "missing ts_code",
			params: &FuturesMinuteBarParams{
				TSCode:    "",
				Freq:      MinuteBarFreq1Min,
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-01-02 19:00:00",
			},
		},
		{
			name: "missing freq",
			params: &FuturesMinuteBarParams{
				TSCode:    "CU2310.SHF",
				Freq:      "",
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-01-02 19:00:00",
			},
		},
		{
			name: "invalid freq",
			params: &FuturesMinuteBarParams{
				TSCode:    "CU2310.SHF",
				Freq:      "XXXX",
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-01-02 19:00:00",
			},
		},
		{
			name: "start_date without a time",
			params: &FuturesMinuteBarParams{
				TSCode:    "CU2310.SHF",
				Freq:      MinuteBarFreq1Min,
				StartDate: "2025-01-02",
				EndDate:   "2025-01-02 19:00:00",
			},
		},
		{
			name: "start_date out of the calendar",
			params: &FuturesMinuteBarParams{
				TSCode:    "CU2310.SHF",
				Freq:      MinuteBarFreq1Min,
				StartDate: "2025-13-02 09:00:00",
				EndDate:   "2025-01-02 19:00:00",
			},
		},
		{
			name: "end_date without a time",
			params: &FuturesMinuteBarParams{
				TSCode:    "CU2310.SHF",
				Freq:      MinuteBarFreq1Min,
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-01-02",
			},
		},
		{
			name: "end_date out of the calendar",
			params: &FuturesMinuteBarParams{
				TSCode:    "CU2310.SHF",
				Freq:      MinuteBarFreq1Min,
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-13-02 09:00:00",
			},
		},
		{
			name: "unknown field",
			params: &FuturesMinuteBarParams{
				TSCode:    "CU2310.SHF",
				Freq:      MinuteBarFreq1Min,
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-01-02 19:00:00",
				Fields: []string{
					FuturesMinuteBarFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &FuturesMinuteBarParams{
				TSCode:    "CU2310.SHF",
				Freq:      MinuteBarFreq1Min,
				StartDate: "2025-01-02 09:00:00",
				EndDate:   "2025-01-02 19:00:00",
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesMinuteBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesMinuteBarAPIError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FuturesMinuteBar(context.Background(), &FuturesMinuteBarParams{
		TSCode:    "CU2310.SHF",
		Freq:      MinuteBarFreq1Min,
		StartDate: "2025-01-02 09:00:00",
		EndDate:   "2025-01-02 19:00:00",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFuturesMinuteBarWithoutData(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesMinuteBar(context.Background(), &FuturesMinuteBarParams{
		TSCode:    "CU2310.SHF",
		Freq:      MinuteBarFreq1Min,
		StartDate: "2025-01-02 09:00:00",
		EndDate:   "2025-01-02 19:00:00",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFuturesMinuteBarDecodeError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_time","open","close","high","low","vol","amount","oi"],"items":[["ts_code","trade_time","0.5",2.5,3.5,4.5,1,5.5,6.5]]}}`))
	})

	items, err := api.FuturesMinuteBar(context.Background(), &FuturesMinuteBarParams{
		TSCode:    "CU2310.SHF",
		Freq:      MinuteBarFreq1Min,
		StartDate: "2025-01-02 09:00:00",
		EndDate:   "2025-01-02 19:00:00",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFuturesMinuteBarDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)

		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = body.Params

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["ts_code"]],"has_more":true}}`))
	})

	if _, err := api.FuturesMinuteBar(context.Background(), &FuturesMinuteBarParams{
		TSCode:    "CU2310.SHF",
		Freq:      MinuteBarFreq1Min,
		StartDate: "2025-01-02 09:00:00",
		EndDate:   "2025-01-02 19:00:00",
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

func TestFuturesMinuteBarInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &FuturesMinuteBarParams{
		TSCode:    "CU2310.SHF",
		Freq:      MinuteBarFreq1Min,
		StartDate: "2025-01-02 09:00:00",
		EndDate:   "2025-01-02 19:00:00",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesMinuteBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesMinuteBarNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.FuturesMinuteBar(context.Background(), nil); err == nil {
		t.Fatal("expected an error")
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}
