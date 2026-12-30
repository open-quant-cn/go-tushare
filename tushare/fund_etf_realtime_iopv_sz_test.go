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

func TestFundETFRealtimeIOPVSZ(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_time","ts_code","vol","num","amount","price","iopv","pre_iopv","buy_num","buy_vol","sell_num","sell_vol"],"items":[["trade_time","ts_code",1.5,1,2.5,3.5,4.5,5.5,2,6.5,3,7.5]]}}`))
	})

	items, err := api.ETFRealtimeIOPVSZ(context.Background(), &FundETFRealtimeIOPVSZParams{
		TSCode: "159103.SZ",
		Fields: []string{
			FundETFRealtimeIOPVSZFieldTradeTime,
			FundETFRealtimeIOPVSZFieldTSCode,
			FundETFRealtimeIOPVSZFieldVol,
			FundETFRealtimeIOPVSZFieldNum,
			FundETFRealtimeIOPVSZFieldAmount,
			FundETFRealtimeIOPVSZFieldPrice,
			FundETFRealtimeIOPVSZFieldIopv,
			FundETFRealtimeIOPVSZFieldPreIopv,
			FundETFRealtimeIOPVSZFieldBuyNum,
			FundETFRealtimeIOPVSZFieldBuyVol,
			FundETFRealtimeIOPVSZFieldSellNum,
			FundETFRealtimeIOPVSZFieldSellVol,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "rt_etf_sz_iopv" {
		t.Fatalf("expected api_name %q, got %v", "rt_etf_sz_iopv", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_time,ts_code,vol,num,amount,price,iopv,pre_iopv,buy_num,buy_vol,sell_num,sell_vol" {
		t.Fatalf("expected fields %q, got %v", "trade_time,ts_code,vol,num,amount,price,iopv,pre_iopv,buy_num,buy_vol,sell_num,sell_vol", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code": "159103.SZ",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundETFRealtimeIOPVSZItem{
		TradeTime: "trade_time",
		TSCode:    "ts_code",
		Vol:       1.5,
		Num:       1,
		Amount:    2.5,
		Price:     3.5,
		Iopv:      4.5,
		PreIopv:   5.5,
		BuyNum:    2,
		BuyVol:    6.5,
		SellNum:   3,
		SellVol:   7.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundETFRealtimeIOPVSZParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundETFRealtimeIOPVSZParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundETFRealtimeIOPVSZParams{
				TSCode: "159103.SZ",
			},
			want: `{"ts_code":"159103.SZ"}`,
		},
		{
			name:   "no parameter",
			params: FundETFRealtimeIOPVSZParams{},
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

func TestFundETFRealtimeIOPVSZInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundETFRealtimeIOPVSZParams
	}{
		{
			name: "unknown field",
			params: &FundETFRealtimeIOPVSZParams{
				TSCode: "159103.SZ",
				Fields: []string{
					FundETFRealtimeIOPVSZFieldTradeTime,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &FundETFRealtimeIOPVSZParams{
				TSCode: "159103.SZ",
				Fields: []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFRealtimeIOPVSZ(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFRealtimeIOPVSZAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ETFRealtimeIOPVSZ(context.Background(), &FundETFRealtimeIOPVSZParams{
		TSCode: "159103.SZ",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundETFRealtimeIOPVSZWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ETFRealtimeIOPVSZ(context.Background(), &FundETFRealtimeIOPVSZParams{
		TSCode: "159103.SZ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundETFRealtimeIOPVSZDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_time","ts_code","vol","num","amount","price","iopv","pre_iopv","buy_num","buy_vol","sell_num","sell_vol"],"items":[["trade_time","ts_code","0.5",1,2.5,3.5,4.5,5.5,2,6.5,3,7.5]]}}`))
	})

	items, err := api.ETFRealtimeIOPVSZ(context.Background(), &FundETFRealtimeIOPVSZParams{
		TSCode: "159103.SZ",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundETFRealtimeIOPVSZDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_time"],"items":[["trade_time"]],"has_more":true}}`))
	})

	if _, err := api.ETFRealtimeIOPVSZ(context.Background(), &FundETFRealtimeIOPVSZParams{
		TSCode: "159103.SZ",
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

func TestFundETFRealtimeIOPVSZInvalidRequestOption(t *testing.T) {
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

	params := &FundETFRealtimeIOPVSZParams{
		TSCode: "159103.SZ",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFRealtimeIOPVSZ(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFRealtimeIOPVSZNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ETFRealtimeIOPVSZ(context.Background(), nil)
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
