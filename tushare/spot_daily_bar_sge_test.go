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

func TestSpotDailyBarSGE(t *testing.T) {
	var body map[string]any

	api := newSpotTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","open","high","low","price_avg","change","pct_change","vol","amount","oi","settle_vol","settle_dire"],"items":[["ts_code","trade_date",1.5,2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,"settle_dire"]]}}`))
	})

	items, err := api.SpotDailyBarSGE(context.Background(), &SpotDailyBarSGEParams{
		TSCode:    "Au99.95",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		Fields: []string{
			SpotDailyBarSGEFieldTSCode,
			SpotDailyBarSGEFieldTradeDate,
			SpotDailyBarSGEFieldClose,
			SpotDailyBarSGEFieldOpen,
			SpotDailyBarSGEFieldHigh,
			SpotDailyBarSGEFieldLow,
			SpotDailyBarSGEFieldPriceAvg,
			SpotDailyBarSGEFieldChange,
			SpotDailyBarSGEFieldPctChange,
			SpotDailyBarSGEFieldVol,
			SpotDailyBarSGEFieldAmount,
			SpotDailyBarSGEFieldOI,
			SpotDailyBarSGEFieldSettleVol,
			SpotDailyBarSGEFieldSettleDire,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "sge_daily" {
		t.Fatalf("expected api_name %q, got %v", "sge_daily", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,close,open,high,low,price_avg,change,pct_change,vol,amount,oi,settle_vol,settle_dire" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,close,open,high,low,price_avg,change,pct_change,vol,amount,oi,settle_vol,settle_dire", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":    "Au99.95",
		"trade_date": "20250102",
		"start_date": "20250101",
		"end_date":   "20250110",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &SpotDailyBarSGEItem{
		TSCode:     "ts_code",
		TradeDate:  "trade_date",
		Close:      1.5,
		Open:       2.5,
		High:       3.5,
		Low:        4.5,
		PriceAvg:   5.5,
		Change:     6.5,
		PctChange:  7.5,
		Vol:        8.5,
		Amount:     9.5,
		OI:         10.5,
		SettleVol:  11.5,
		SettleDire: "settle_dire",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestSpotDailyBarSGEParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params SpotDailyBarSGEParams
		want   string
	}{
		{
			name: "every parameter",
			params: SpotDailyBarSGEParams{
				TSCode:    "Au99.95",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
			},
			want: `{"ts_code":"Au99.95","trade_date":"20250102","start_date":"20250101","end_date":"20250110"}`,
		},
		{
			name:   "no parameter",
			params: SpotDailyBarSGEParams{},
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

func TestSpotDailyBarSGEInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newSpotTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *SpotDailyBarSGEParams
	}{
		{
			name: "trade_date with dashes",
			params: &SpotDailyBarSGEParams{
				TSCode:    "Au99.95",
				TradeDate: "2018-05-02",
				StartDate: "20250101",
				EndDate:   "20250110",
			},
		},
		{
			name: "trade_date out of the calendar",
			params: &SpotDailyBarSGEParams{
				TSCode:    "Au99.95",
				TradeDate: "20180532",
				StartDate: "20250101",
				EndDate:   "20250110",
			},
		},
		{
			name: "start_date with dashes",
			params: &SpotDailyBarSGEParams{
				TSCode:    "Au99.95",
				TradeDate: "20250102",
				StartDate: "2018-05-02",
				EndDate:   "20250110",
			},
		},
		{
			name: "start_date out of the calendar",
			params: &SpotDailyBarSGEParams{
				TSCode:    "Au99.95",
				TradeDate: "20250102",
				StartDate: "20180532",
				EndDate:   "20250110",
			},
		},
		{
			name: "end_date with dashes",
			params: &SpotDailyBarSGEParams{
				TSCode:    "Au99.95",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "2018-05-02",
			},
		},
		{
			name: "end_date out of the calendar",
			params: &SpotDailyBarSGEParams{
				TSCode:    "Au99.95",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20180532",
			},
		},
		{
			name: "unknown field",
			params: &SpotDailyBarSGEParams{
				TSCode:    "Au99.95",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				Fields: []string{
					SpotDailyBarSGEFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &SpotDailyBarSGEParams{
				TSCode:    "Au99.95",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SpotDailyBarSGE(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestSpotDailyBarSGEAPIError(t *testing.T) {
	api := newSpotTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SpotDailyBarSGE(context.Background(), &SpotDailyBarSGEParams{
		TSCode:    "Au99.95",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestSpotDailyBarSGEWithoutData(t *testing.T) {
	api := newSpotTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SpotDailyBarSGE(context.Background(), &SpotDailyBarSGEParams{
		TSCode:    "Au99.95",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestSpotDailyBarSGEDecodeError(t *testing.T) {
	api := newSpotTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","open","high","low","price_avg","change","pct_change","vol","amount","oi","settle_vol","settle_dire"],"items":[["ts_code","trade_date","0.5",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,"settle_dire"]]}}`))
	})

	items, err := api.SpotDailyBarSGE(context.Background(), &SpotDailyBarSGEParams{
		TSCode:    "Au99.95",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestSpotDailyBarSGEDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newSpotTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.SpotDailyBarSGE(context.Background(), &SpotDailyBarSGEParams{
		TSCode:    "Au99.95",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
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

func TestSpotDailyBarSGEInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newSpotTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &SpotDailyBarSGEParams{
		TSCode:    "Au99.95",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SpotDailyBarSGE(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestSpotDailyBarSGENilParams(t *testing.T) {
	var calls atomic.Int32

	api := newSpotTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SpotDailyBarSGE(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
}
