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

func TestStockRealtimeDailyBar(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","pre_close","high","open","low","close","vol","amount","num","ask_price1","ask_volume1","bid_price1","bid_volume1","trade_time"],"items":[["ts_code","name",1.5,2.5,3.5,4.5,5.5,1,2,3,6.5,4,7.5,5,"trade_time"]]}}`))
	})

	items, err := api.RealtimeDailyBar(context.Background(), &StockRealtimeDailyBarParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockRealtimeDailyBarFieldTSCode,
			StockRealtimeDailyBarFieldName,
			StockRealtimeDailyBarFieldPreClose,
			StockRealtimeDailyBarFieldHigh,
			StockRealtimeDailyBarFieldOpen,
			StockRealtimeDailyBarFieldLow,
			StockRealtimeDailyBarFieldClose,
			StockRealtimeDailyBarFieldVol,
			StockRealtimeDailyBarFieldAmount,
			StockRealtimeDailyBarFieldNum,
			StockRealtimeDailyBarFieldAskPrice1,
			StockRealtimeDailyBarFieldAskVolume1,
			StockRealtimeDailyBarFieldBidPrice1,
			StockRealtimeDailyBarFieldBidVolume1,
			StockRealtimeDailyBarFieldTradeTime,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "rt_k" {
		t.Fatalf("expected api_name %q, got %v", "rt_k", got)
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
		"ts_code": "600000.SH",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockRealtimeDailyBarItem{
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

func TestStockRealtimeDailyBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockRealtimeDailyBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockRealtimeDailyBarParams{
				TSCode: "600000.SH",
			},
			want: `{"ts_code":"600000.SH"}`,
		},
		{
			name:   "no parameter",
			params: StockRealtimeDailyBarParams{},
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

func TestStockRealtimeDailyBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockRealtimeDailyBarParams
	}{
		{
			name: "missing ts_code",
			params: &StockRealtimeDailyBarParams{
				TSCode: "",
			},
		},
		{
			name: "unknown field",
			params: &StockRealtimeDailyBarParams{
				TSCode: "600000.SH",
				Fields: []string{
					StockRealtimeDailyBarFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &StockRealtimeDailyBarParams{
				TSCode: "600000.SH",
				Fields: []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.RealtimeDailyBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockRealtimeDailyBarAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.RealtimeDailyBar(context.Background(), &StockRealtimeDailyBarParams{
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

func TestStockRealtimeDailyBarWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.RealtimeDailyBar(context.Background(), &StockRealtimeDailyBarParams{
		TSCode: "600000.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockRealtimeDailyBarDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","pre_close","high","open","low","close","vol","amount","num","ask_price1","ask_volume1","bid_price1","bid_volume1","trade_time"],"items":[["ts_code","name","0.5",2.5,3.5,4.5,5.5,1,2,3,6.5,4,7.5,5,"trade_time"]]}}`))
	})

	items, err := api.RealtimeDailyBar(context.Background(), &StockRealtimeDailyBarParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockRealtimeDailyBarDoesNotPaginate(t *testing.T) {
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

	if _, err := api.RealtimeDailyBar(context.Background(), &StockRealtimeDailyBarParams{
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

func TestStockRealtimeDailyBarInvalidRequestOption(t *testing.T) {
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

	params := &StockRealtimeDailyBarParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.RealtimeDailyBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockRealtimeDailyBarNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.RealtimeDailyBar(context.Background(), nil); err == nil {
		t.Fatal("expected an error")
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}
