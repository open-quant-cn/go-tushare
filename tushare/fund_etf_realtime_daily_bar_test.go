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

func TestFundETFRealtimeDailyBar(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","pre_close","high","open","low","close","vol","amount","num","ask_price1","ask_volume1","bid_price1","bid_volume1","trade_time"],"items":[["ts_code","name",1.5,2.5,3.5,4.5,5.5,1,2,3,6.5,4,7.5,5,"trade_time"]]}}`))
	})

	items, err := api.ETFRealtimeDailyBar(context.Background(), &FundETFRealtimeDailyBarParams{
		TSCode: "159001.SZ",
		Fields: []string{
			FundETFRealtimeDailyBarFieldTSCode,
			FundETFRealtimeDailyBarFieldName,
			FundETFRealtimeDailyBarFieldPreClose,
			FundETFRealtimeDailyBarFieldHigh,
			FundETFRealtimeDailyBarFieldOpen,
			FundETFRealtimeDailyBarFieldLow,
			FundETFRealtimeDailyBarFieldClose,
			FundETFRealtimeDailyBarFieldVol,
			FundETFRealtimeDailyBarFieldAmount,
			FundETFRealtimeDailyBarFieldNum,
			FundETFRealtimeDailyBarFieldAskPrice1,
			FundETFRealtimeDailyBarFieldAskVolume1,
			FundETFRealtimeDailyBarFieldBidPrice1,
			FundETFRealtimeDailyBarFieldBidVolume1,
			FundETFRealtimeDailyBarFieldTradeTime,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "rt_etf_k" {
		t.Fatalf("expected api_name %q, got %v", "rt_etf_k", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,pre_close,high,open,low,close,vol,amount,num,ask_price1,ask_volume1,bid_price1,bid_volume1,trade_time" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,pre_close,high,open,low,close,vol,amount,num,ask_price1,ask_volume1,bid_price1,bid_volume1,trade_time", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code": "159001.SZ",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundETFRealtimeDailyBarItem{
		TSCode:     "ts_code",
		Name:       "name",
		PreClose:   1.5,
		High:       2.5,
		Open:       3.5,
		Low:        4.5,
		Close:      5.5,
		Vol:        1,
		Amount:     2,
		Num:        3,
		AskPrice1:  6.5,
		AskVolume1: 4,
		BidPrice1:  7.5,
		BidVolume1: 5,
		TradeTime:  "trade_time",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundETFRealtimeDailyBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundETFRealtimeDailyBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundETFRealtimeDailyBarParams{
				TSCode: "159001.SZ",
			},
			want: `{"ts_code":"159001.SZ"}`,
		},
		{
			name:   "no parameter",
			params: FundETFRealtimeDailyBarParams{},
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

func TestFundETFRealtimeDailyBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundETFRealtimeDailyBarParams
	}{
		{
			name: "missing ts_code",
			params: &FundETFRealtimeDailyBarParams{
				TSCode: "",
			},
		},
		{
			name: "unknown field",
			params: &FundETFRealtimeDailyBarParams{
				TSCode: "159001.SZ",
				Fields: []string{
					FundETFRealtimeDailyBarFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &FundETFRealtimeDailyBarParams{
				TSCode: "159001.SZ",
				Fields: []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFRealtimeDailyBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFRealtimeDailyBarAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ETFRealtimeDailyBar(context.Background(), &FundETFRealtimeDailyBarParams{
		TSCode: "159001.SZ",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundETFRealtimeDailyBarWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ETFRealtimeDailyBar(context.Background(), &FundETFRealtimeDailyBarParams{
		TSCode: "159001.SZ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundETFRealtimeDailyBarDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","pre_close","high","open","low","close","vol","amount","num","ask_price1","ask_volume1","bid_price1","bid_volume1","trade_time"],"items":[["ts_code","name","0.5",2.5,3.5,4.5,5.5,1,2,3,6.5,4,7.5,5,"trade_time"]]}}`))
	})

	items, err := api.ETFRealtimeDailyBar(context.Background(), &FundETFRealtimeDailyBarParams{
		TSCode: "159001.SZ",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundETFRealtimeDailyBarDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.ETFRealtimeDailyBar(context.Background(), &FundETFRealtimeDailyBarParams{
		TSCode: "159001.SZ",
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

func TestFundETFRealtimeDailyBarInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &FundETFRealtimeDailyBarParams{
		TSCode: "159001.SZ",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFRealtimeDailyBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFRealtimeDailyBarNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ETFRealtimeDailyBar(context.Background(), nil); err == nil {
		t.Fatal("expected an error")
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}
