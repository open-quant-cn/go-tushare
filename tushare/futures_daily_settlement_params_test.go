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

func TestFuturesDailySettlementParams(t *testing.T) {
	var body map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","settle","trading_fee_rate","trading_fee","delivery_fee","b_hedging_margin_rate","s_hedging_margin_rate","long_margin_rate","short_margin_rate","offset_today_fee","exchange","fee_unit","fee_type"],"items":[["ts_code","trade_date",1.5,2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,"exchange","fee_unit","fee_type"]]}}`))
	})

	items, err := api.FuturesDailySettlementParams(context.Background(), &FuturesDailySettlementParams{
		TradeDate: "20250102",
		TSCode:    "CU2501.SHF",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeCFFEX,
		Fields: []string{
			FuturesDailySettlementFieldTSCode,
			FuturesDailySettlementFieldTradeDate,
			FuturesDailySettlementFieldSettle,
			FuturesDailySettlementFieldTradingFeeRate,
			FuturesDailySettlementFieldTradingFee,
			FuturesDailySettlementFieldDeliveryFee,
			FuturesDailySettlementFieldBHedgingMarginRate,
			FuturesDailySettlementFieldSHedgingMarginRate,
			FuturesDailySettlementFieldLongMarginRate,
			FuturesDailySettlementFieldShortMarginRate,
			FuturesDailySettlementFieldOffsetTodayFee,
			FuturesDailySettlementFieldExchange,
			FuturesDailySettlementFieldFeeUnit,
			FuturesDailySettlementFieldFeeType,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fut_settle" {
		t.Fatalf("expected api_name %q, got %v", "fut_settle", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,settle,trading_fee_rate,trading_fee,delivery_fee,b_hedging_margin_rate,s_hedging_margin_rate,long_margin_rate,short_margin_rate,offset_today_fee,exchange,fee_unit,fee_type" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,settle,trading_fee_rate,trading_fee,delivery_fee,b_hedging_margin_rate,s_hedging_margin_rate,long_margin_rate,short_margin_rate,offset_today_fee,exchange,fee_unit,fee_type", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"trade_date": "20250102",
		"ts_code":    "CU2501.SHF",
		"start_date": "20250101",
		"end_date":   "20250110",
		"exchange":   "CFFEX",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FuturesDailySettlementItem{
		TSCode:             "ts_code",
		TradeDate:          "trade_date",
		Settle:             1.5,
		TradingFeeRate:     2.5,
		TradingFee:         3.5,
		DeliveryFee:        4.5,
		BHedgingMarginRate: 5.5,
		SHedgingMarginRate: 6.5,
		LongMarginRate:     7.5,
		ShortMarginRate:    8.5,
		OffsetTodayFee:     9.5,
		Exchange:           "exchange",
		FeeUnit:            "fee_unit",
		FeeType:            "fee_type",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFuturesDailySettlementParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FuturesDailySettlementParams
		want   string
	}{
		{
			name: "every parameter",
			params: FuturesDailySettlementParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeCFFEX,
			},
			want: `{"trade_date":"20250102","ts_code":"CU2501.SHF","start_date":"20250101","end_date":"20250110","exchange":"CFFEX"}`,
		},
		{
			name:   "no parameter",
			params: FuturesDailySettlementParams{},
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

func TestFuturesDailySettlementParamsInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FuturesDailySettlementParams
	}{
		{
			name:   "no parameter",
			params: &FuturesDailySettlementParams{},
		},
		{
			name: "trade_date with dashes",
			params: &FuturesDailySettlementParams{
				TradeDate: "2018-05-02",
				TSCode:    "CU2501.SHF",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "trade_date out of the calendar",
			params: &FuturesDailySettlementParams{
				TradeDate: "20180532",
				TSCode:    "CU2501.SHF",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "start_date with dashes",
			params: &FuturesDailySettlementParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				StartDate: "2018-05-02",
				EndDate:   "20250110",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "start_date out of the calendar",
			params: &FuturesDailySettlementParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				StartDate: "20180532",
				EndDate:   "20250110",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "end_date with dashes",
			params: &FuturesDailySettlementParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				StartDate: "20250101",
				EndDate:   "2018-05-02",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "end_date out of the calendar",
			params: &FuturesDailySettlementParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				StartDate: "20250101",
				EndDate:   "20180532",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "unknown exchange",
			params: &FuturesDailySettlementParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  "XXXX",
			},
		},
		{
			name: "unknown field",
			params: &FuturesDailySettlementParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeCFFEX,
				Fields: []string{
					FuturesDailySettlementFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &FuturesDailySettlementParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				StartDate: "20250101",
				EndDate:   "20250110",
				Exchange:  ExchangeCFFEX,
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesDailySettlementParams(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesDailySettlementParamsAPIError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FuturesDailySettlementParams(context.Background(), &FuturesDailySettlementParams{
		TradeDate: "20250102",
		TSCode:    "CU2501.SHF",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeCFFEX,
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFuturesDailySettlementParamsWithoutData(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesDailySettlementParams(context.Background(), &FuturesDailySettlementParams{
		TradeDate: "20250102",
		TSCode:    "CU2501.SHF",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeCFFEX,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFuturesDailySettlementParamsDecodeError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","settle","trading_fee_rate","trading_fee","delivery_fee","b_hedging_margin_rate","s_hedging_margin_rate","long_margin_rate","short_margin_rate","offset_today_fee","exchange","fee_unit","fee_type"],"items":[["ts_code","trade_date","0.5",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,"exchange","fee_unit","fee_type"]]}}`))
	})

	items, err := api.FuturesDailySettlementParams(context.Background(), &FuturesDailySettlementParams{
		TradeDate: "20250102",
		TSCode:    "CU2501.SHF",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeCFFEX,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFuturesDailySettlementParamsDoesNotPaginate(t *testing.T) {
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

	if _, err := api.FuturesDailySettlementParams(context.Background(), &FuturesDailySettlementParams{
		TradeDate: "20250102",
		TSCode:    "CU2501.SHF",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeCFFEX,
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

func TestFuturesDailySettlementParamsInvalidRequestOption(t *testing.T) {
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

	params := &FuturesDailySettlementParams{
		TradeDate: "20250102",
		TSCode:    "CU2501.SHF",
		StartDate: "20250101",
		EndDate:   "20250110",
		Exchange:  ExchangeCFFEX,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesDailySettlementParams(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesDailySettlementNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.FuturesDailySettlementParams(context.Background(), nil); err == nil {
		t.Fatal("expected an error")
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}
