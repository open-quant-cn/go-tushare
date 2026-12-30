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

func TestHKAdjustedDailyBar(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","open","high","low","pre_close","change","pct_change","vol","amount","vwap","adj_factor","turnover_ratio","free_share","total_share","free_mv","total_mv"],"items":[["ts_code","trade_date",1.5,2.5,3.5,4.5,5.5,6.5,7.5,1,8.5,9.5,10.5,11.5,2,3,12.5,13.5]]}}`))
	})

	items, err := api.HKAdjustedDailyBar(context.Background(), &HKAdjustedDailyBarParams{
		TSCode:    "00001.HK",
		TradeDate: "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
		Fields: []string{
			HKAdjustedDailyBarFieldTSCode,
			HKAdjustedDailyBarFieldTradeDate,
			HKAdjustedDailyBarFieldClose,
			HKAdjustedDailyBarFieldOpen,
			HKAdjustedDailyBarFieldHigh,
			HKAdjustedDailyBarFieldLow,
			HKAdjustedDailyBarFieldPreClose,
			HKAdjustedDailyBarFieldChange,
			HKAdjustedDailyBarFieldPctChange,
			HKAdjustedDailyBarFieldVol,
			HKAdjustedDailyBarFieldAmount,
			HKAdjustedDailyBarFieldVwap,
			HKAdjustedDailyBarFieldAdjFactor,
			HKAdjustedDailyBarFieldTurnoverRatio,
			HKAdjustedDailyBarFieldFreeShare,
			HKAdjustedDailyBarFieldTotalShare,
			HKAdjustedDailyBarFieldFreeMv,
			HKAdjustedDailyBarFieldTotalMv,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "hk_daily_adj" {
		t.Fatalf("expected api_name %q, got %v", "hk_daily_adj", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,close,open,high,low,pre_close,change,pct_change,vol,amount,vwap,adj_factor,turnover_ratio,free_share,total_share,free_mv,total_mv" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,close,open,high,low,pre_close,change,pct_change,vol,amount,vwap,adj_factor,turnover_ratio,free_share,total_share,free_mv,total_mv", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":    "00001.HK",
		"trade_date": "20250102",
		"start_date": "20250102",
		"end_date":   "20250131",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &HKAdjustedDailyBarItem{
		TSCode:        "ts_code",
		TradeDate:     "trade_date",
		Close:         1.5,
		Open:          2.5,
		High:          3.5,
		Low:           4.5,
		PreClose:      5.5,
		Change:        6.5,
		PctChange:     7.5,
		Vol:           1,
		Amount:        8.5,
		Vwap:          9.5,
		AdjFactor:     10.5,
		TurnoverRatio: 11.5,
		FreeShare:     2,
		TotalShare:    3,
		FreeMv:        12.5,
		TotalMv:       13.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestHKAdjustedDailyBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params HKAdjustedDailyBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: HKAdjustedDailyBarParams{
				TSCode:    "00001.HK",
				TradeDate: "20250102",
				StartDate: "20250102",
				EndDate:   "20250131",
			},
			want: `{"ts_code":"00001.HK","trade_date":"20250102","start_date":"20250102","end_date":"20250131"}`,
		},
		{
			name:   "no parameter",
			params: HKAdjustedDailyBarParams{},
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

func TestHKAdjustedDailyBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *HKAdjustedDailyBarParams
	}{
		{
			name: "trade_date with dashes",
			params: &HKAdjustedDailyBarParams{
				TSCode:    "00001.HK",
				TradeDate: "2018-05-02",
				StartDate: "20250102",
				EndDate:   "20250131",
			},
		},
		{
			name: "trade_date out of the calendar",
			params: &HKAdjustedDailyBarParams{
				TSCode:    "00001.HK",
				TradeDate: "20180532",
				StartDate: "20250102",
				EndDate:   "20250131",
			},
		},
		{
			name: "start_date with dashes",
			params: &HKAdjustedDailyBarParams{
				TSCode:    "00001.HK",
				TradeDate: "20250102",
				StartDate: "2018-05-02",
				EndDate:   "20250131",
			},
		},
		{
			name: "start_date out of the calendar",
			params: &HKAdjustedDailyBarParams{
				TSCode:    "00001.HK",
				TradeDate: "20250102",
				StartDate: "20180532",
				EndDate:   "20250131",
			},
		},
		{
			name: "end_date with dashes",
			params: &HKAdjustedDailyBarParams{
				TSCode:    "00001.HK",
				TradeDate: "20250102",
				StartDate: "20250102",
				EndDate:   "2018-05-02",
			},
		},
		{
			name: "end_date out of the calendar",
			params: &HKAdjustedDailyBarParams{
				TSCode:    "00001.HK",
				TradeDate: "20250102",
				StartDate: "20250102",
				EndDate:   "20180532",
			},
		},
		{
			name: "unknown field",
			params: &HKAdjustedDailyBarParams{
				TSCode:    "00001.HK",
				TradeDate: "20250102",
				StartDate: "20250102",
				EndDate:   "20250131",
				Fields: []string{
					HKAdjustedDailyBarFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &HKAdjustedDailyBarParams{
				TSCode:    "00001.HK",
				TradeDate: "20250102",
				StartDate: "20250102",
				EndDate:   "20250131",
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HKAdjustedDailyBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestHKAdjustedDailyBarAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.HKAdjustedDailyBar(context.Background(), &HKAdjustedDailyBarParams{
		TSCode:    "00001.HK",
		TradeDate: "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestHKAdjustedDailyBarWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.HKAdjustedDailyBar(context.Background(), &HKAdjustedDailyBarParams{
		TSCode:    "00001.HK",
		TradeDate: "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestHKAdjustedDailyBarDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","open","high","low","pre_close","change","pct_change","vol","amount","vwap","adj_factor","turnover_ratio","free_share","total_share","free_mv","total_mv"],"items":[["ts_code","trade_date","0.5",2.5,3.5,4.5,5.5,6.5,7.5,1,8.5,9.5,10.5,11.5,2,3,12.5,13.5]]}}`))
	})

	items, err := api.HKAdjustedDailyBar(context.Background(), &HKAdjustedDailyBarParams{
		TSCode:    "00001.HK",
		TradeDate: "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestHKAdjustedDailyBarDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["ts_code"]],"has_more":true}}`))
	})

	if _, err := api.HKAdjustedDailyBar(context.Background(), &HKAdjustedDailyBarParams{
		TSCode:    "00001.HK",
		TradeDate: "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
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

func TestHKAdjustedDailyBarInvalidRequestOption(t *testing.T) {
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

	params := &HKAdjustedDailyBarParams{
		TSCode:    "00001.HK",
		TradeDate: "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HKAdjustedDailyBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestHKAdjustedDailyBarNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.HKAdjustedDailyBar(context.Background(), nil)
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
