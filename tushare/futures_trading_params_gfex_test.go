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

func TestFuturesTradingParamsGFEX(t *testing.T) {
	var body map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","exchange","trade_type","type","spec_buy_rate","spec_buy","hedge_buy_rate","hedge_buy","rise_limit_rate","rise_limit","fall_limit","agent_tot_buy_posi_quota","self_tot_buy_posi_quota","client_buy_posi_quota","self_tot_buy_ser_limit","client_buy_ser_limit"],"items":[["ts_code","trade_date","exchange","trade_type","type",1.5,2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5]]}}`))
	})

	items, err := api.FuturesTradingParamsGFEX(context.Background(), &FuturesTradingParamsGFEXParams{
		TSCode:    "SI2707.GFE",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		Fields: []string{
			FuturesTradingParamsGFEXFieldTSCode,
			FuturesTradingParamsGFEXFieldTradeDate,
			FuturesTradingParamsGFEXFieldExchange,
			FuturesTradingParamsGFEXFieldTradeType,
			FuturesTradingParamsGFEXFieldType,
			FuturesTradingParamsGFEXFieldSpecBuyRate,
			FuturesTradingParamsGFEXFieldSpecBuy,
			FuturesTradingParamsGFEXFieldHedgeBuyRate,
			FuturesTradingParamsGFEXFieldHedgeBuy,
			FuturesTradingParamsGFEXFieldRiseLimitRate,
			FuturesTradingParamsGFEXFieldRiseLimit,
			FuturesTradingParamsGFEXFieldFallLimit,
			FuturesTradingParamsGFEXFieldAgentTotBuyPosiQuota,
			FuturesTradingParamsGFEXFieldSelfTotBuyPosiQuota,
			FuturesTradingParamsGFEXFieldClientBuyPosiQuota,
			FuturesTradingParamsGFEXFieldSelfTotBuySerLimit,
			FuturesTradingParamsGFEXFieldClientBuySerLimit,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fut_trade_param_gfe" {
		t.Fatalf("expected api_name %q, got %v", "fut_trade_param_gfe", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,exchange,trade_type,type,spec_buy_rate,spec_buy,hedge_buy_rate,hedge_buy,rise_limit_rate,rise_limit,fall_limit,agent_tot_buy_posi_quota,self_tot_buy_posi_quota,client_buy_posi_quota,self_tot_buy_ser_limit,client_buy_ser_limit" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,exchange,trade_type,type,spec_buy_rate,spec_buy,hedge_buy_rate,hedge_buy,rise_limit_rate,rise_limit,fall_limit,agent_tot_buy_posi_quota,self_tot_buy_posi_quota,client_buy_posi_quota,self_tot_buy_ser_limit,client_buy_ser_limit", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":    "SI2707.GFE",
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

	want := &FuturesTradingParamsGFEXItem{
		TSCode:               "ts_code",
		TradeDate:            "trade_date",
		Exchange:             "exchange",
		TradeType:            "trade_type",
		Type:                 "type",
		SpecBuyRate:          1.5,
		SpecBuy:              2.5,
		HedgeBuyRate:         3.5,
		HedgeBuy:             4.5,
		RiseLimitRate:        5.5,
		RiseLimit:            6.5,
		FallLimit:            7.5,
		AgentTotBuyPosiQuota: 8.5,
		SelfTotBuyPosiQuota:  9.5,
		ClientBuyPosiQuota:   10.5,
		SelfTotBuySerLimit:   11.5,
		ClientBuySerLimit:    12.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFuturesTradingParamsGFEXParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FuturesTradingParamsGFEXParams
		want   string
	}{
		{
			name: "every parameter",
			params: FuturesTradingParamsGFEXParams{
				TSCode:    "SI2707.GFE",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
			},
			want: `{"ts_code":"SI2707.GFE","trade_date":"20250102","start_date":"20250101","end_date":"20250110"}`,
		},
		{
			name:   "no parameter",
			params: FuturesTradingParamsGFEXParams{},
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

func TestFuturesTradingParamsGFEXInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FuturesTradingParamsGFEXParams
	}{
		{
			name: "trade_date with dashes",
			params: &FuturesTradingParamsGFEXParams{
				TSCode:    "SI2707.GFE",
				TradeDate: "2018-05-02",
				StartDate: "20250101",
				EndDate:   "20250110",
			},
		},
		{
			name: "trade_date out of the calendar",
			params: &FuturesTradingParamsGFEXParams{
				TSCode:    "SI2707.GFE",
				TradeDate: "20180532",
				StartDate: "20250101",
				EndDate:   "20250110",
			},
		},
		{
			name: "start_date with dashes",
			params: &FuturesTradingParamsGFEXParams{
				TSCode:    "SI2707.GFE",
				TradeDate: "20250102",
				StartDate: "2018-05-02",
				EndDate:   "20250110",
			},
		},
		{
			name: "start_date out of the calendar",
			params: &FuturesTradingParamsGFEXParams{
				TSCode:    "SI2707.GFE",
				TradeDate: "20250102",
				StartDate: "20180532",
				EndDate:   "20250110",
			},
		},
		{
			name: "end_date with dashes",
			params: &FuturesTradingParamsGFEXParams{
				TSCode:    "SI2707.GFE",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "2018-05-02",
			},
		},
		{
			name: "end_date out of the calendar",
			params: &FuturesTradingParamsGFEXParams{
				TSCode:    "SI2707.GFE",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20180532",
			},
		},
		{
			name: "unknown field",
			params: &FuturesTradingParamsGFEXParams{
				TSCode:    "SI2707.GFE",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				Fields: []string{
					FuturesTradingParamsGFEXFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &FuturesTradingParamsGFEXParams{
				TSCode:    "SI2707.GFE",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesTradingParamsGFEX(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesTradingParamsGFEXAPIError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FuturesTradingParamsGFEX(context.Background(), &FuturesTradingParamsGFEXParams{
		TSCode:    "SI2707.GFE",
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

func TestFuturesTradingParamsGFEXWithoutData(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesTradingParamsGFEX(context.Background(), &FuturesTradingParamsGFEXParams{
		TSCode:    "SI2707.GFE",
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

func TestFuturesTradingParamsGFEXDecodeError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","exchange","trade_type","type","spec_buy_rate","spec_buy","hedge_buy_rate","hedge_buy","rise_limit_rate","rise_limit","fall_limit","agent_tot_buy_posi_quota","self_tot_buy_posi_quota","client_buy_posi_quota","self_tot_buy_ser_limit","client_buy_ser_limit"],"items":[["ts_code","trade_date","exchange","trade_type","type","0.5",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5]]}}`))
	})

	items, err := api.FuturesTradingParamsGFEX(context.Background(), &FuturesTradingParamsGFEXParams{
		TSCode:    "SI2707.GFE",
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

func TestFuturesTradingParamsGFEXDoesNotPaginate(t *testing.T) {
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

	if _, err := api.FuturesTradingParamsGFEX(context.Background(), &FuturesTradingParamsGFEXParams{
		TSCode:    "SI2707.GFE",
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

func TestFuturesTradingParamsGFEXInvalidRequestOption(t *testing.T) {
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

	params := &FuturesTradingParamsGFEXParams{
		TSCode:    "SI2707.GFE",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesTradingParamsGFEX(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesTradingGFEXNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesTradingParamsGFEX(context.Background(), nil)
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
