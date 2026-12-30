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

func TestOptionDailyBar(t *testing.T) {
	var body map[string]any

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","exchange","pre_settle","pre_close","open","high","low","close","settle","vol","amount","oi"],"items":[["ts_code","trade_date","exchange",1.5,2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5]]}}`))
	})

	items, err := api.OptionDailyBar(context.Background(), &OptionDailyBarParams{
		TSCode:    "10012909.SH",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeSSE,
		Fields: []string{
			OptionDailyBarFieldTSCode,
			OptionDailyBarFieldTradeDate,
			OptionDailyBarFieldExchange,
			OptionDailyBarFieldPreSettle,
			OptionDailyBarFieldPreClose,
			OptionDailyBarFieldOpen,
			OptionDailyBarFieldHigh,
			OptionDailyBarFieldLow,
			OptionDailyBarFieldClose,
			OptionDailyBarFieldSettle,
			OptionDailyBarFieldVol,
			OptionDailyBarFieldAmount,
			OptionDailyBarFieldOI,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "opt_daily" {
		t.Fatalf("expected api_name %q, got %v", "opt_daily", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,exchange,pre_settle,pre_close,open,high,low,close,settle,vol,amount,oi" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,exchange,pre_settle,pre_close,open,high,low,close,settle,vol,amount,oi", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":    "10012909.SH",
		"trade_date": "20250102",
		"start_date": "20250101",
		"end_date":   "20250110",
		"exchange":   "SSE",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &OptionDailyBarItem{
		TSCode:    "ts_code",
		TradeDate: "trade_date",
		Exchange:  "exchange",
		PreSettle: 1.5,
		PreClose:  2.5,
		Open:      3.5,
		High:      4.5,
		Low:       5.5,
		Close:     6.5,
		Settle:    7.5,
		Vol:       8.5,
		Amount:    9.5,
		OI:        10.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestOptionDailyBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params OptionDailyBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: OptionDailyBarParams{
				TSCode:    "10012909.SH",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeSSE,
			},
			want: `{"ts_code":"10012909.SH","trade_date":"20250102","start_date":"20250101","end_date":"20250110","exchange":"SSE"}`,
		},
		{
			name:   "no parameter",
			params: OptionDailyBarParams{},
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

func TestOptionDailyBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *OptionDailyBarParams
	}{
		{
			name:   "no parameter",
			params: &OptionDailyBarParams{},
		},
		{
			name: "trade_date with dashes",
			params: &OptionDailyBarParams{
				TSCode:    "10012909.SH",
				TradeDate: "2018-05-02",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeSSE,
			},
		},
		{
			name: "trade_date out of the calendar",
			params: &OptionDailyBarParams{
				TSCode:    "10012909.SH",
				TradeDate: "20180532",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeSSE,
			},
		},
		{
			name: "start_date with dashes",
			params: &OptionDailyBarParams{
				TSCode:    "10012909.SH",
				TradeDate: "20250102",
				StartDate: "2018-05-02",
				EndDate:   "20250110",
				Exchange:  ExchangeSSE,
			},
		},
		{
			name: "start_date out of the calendar",
			params: &OptionDailyBarParams{
				TSCode:    "10012909.SH",
				TradeDate: "20250102",
				StartDate: "20180532",
				EndDate:   "20250110",
				Exchange:  ExchangeSSE,
			},
		},
		{
			name: "end_date with dashes",
			params: &OptionDailyBarParams{
				TSCode:    "10012909.SH",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "2018-05-02",
				Exchange:  ExchangeSSE,
			},
		},
		{
			name: "end_date out of the calendar",
			params: &OptionDailyBarParams{
				TSCode:    "10012909.SH",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20180532",
				Exchange:  ExchangeSSE,
			},
		},
		{
			name: "unknown exchange",
			params: &OptionDailyBarParams{
				TSCode:    "10012909.SH",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  "XXXX",
			},
		},
		{
			name: "unknown field",
			params: &OptionDailyBarParams{
				TSCode:    "10012909.SH",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeSSE,
				Fields: []string{
					OptionDailyBarFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &OptionDailyBarParams{
				TSCode:    "10012909.SH",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeSSE,
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.OptionDailyBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestOptionDailyBarAPIError(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.OptionDailyBar(context.Background(), &OptionDailyBarParams{
		TSCode:    "10012909.SH",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeSSE,
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestOptionDailyBarWithoutData(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.OptionDailyBar(context.Background(), &OptionDailyBarParams{
		TSCode:    "10012909.SH",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeSSE,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestOptionDailyBarDecodeError(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","exchange","pre_settle","pre_close","open","high","low","close","settle","vol","amount","oi"],"items":[["ts_code","trade_date","exchange","0.5",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5]]}}`))
	})

	items, err := api.OptionDailyBar(context.Background(), &OptionDailyBarParams{
		TSCode:    "10012909.SH",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeSSE,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestOptionDailyBarDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.OptionDailyBar(context.Background(), &OptionDailyBarParams{
		TSCode:    "10012909.SH",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeSSE,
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

func TestOptionDailyBarInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &OptionDailyBarParams{
		TSCode:    "10012909.SH",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeSSE,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.OptionDailyBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestOptionDailyBarNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.OptionDailyBar(context.Background(), nil); err == nil {
		t.Fatal("expected an error")
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}
