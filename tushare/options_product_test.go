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

func TestOptionProduct(t *testing.T) {
	var body map[string]any

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","undl_code","ulacode","undl_name","opt_name","effect_date","out_date","exchange","call_put","opt_type","contract_size","order_unit","expire_month_rule","strike_rule","exercise_type","settle_type","exercise_date_desc","trade_time_desc","tick","price_limit_rule","opt_status","contract_size_unit"],"items":[["ts_code","undl_code","ulacode","undl_name","opt_name","effect_date","out_date","exchange","call_put","opt_type",1.5,"order_unit","expire_month_rule","strike_rule","exercise_type","settle_type","exercise_date_desc","trade_time_desc",2.5,"price_limit_rule","opt_status","contract_size_unit"]]}}`))
	})

	items, err := api.OptionProduct(context.Background(), &OptionProductParams{
		TSCode:    "510300.SH",
		OptStatus: OptionProductStatusNormal,
		Exchange:  ExchangeSSE,
		Fields: []string{
			OptionProductFieldTSCode,
			OptionProductFieldUndlCode,
			OptionProductFieldUlaCode,
			OptionProductFieldUndlName,
			OptionProductFieldOptName,
			OptionProductFieldEffectDate,
			OptionProductFieldOutDate,
			OptionProductFieldExchange,
			OptionProductFieldCallPut,
			OptionProductFieldOptType,
			OptionProductFieldContractSize,
			OptionProductFieldOrderUnit,
			OptionProductFieldExpireMonthRule,
			OptionProductFieldStrikeRule,
			OptionProductFieldExerciseType,
			OptionProductFieldSettleType,
			OptionProductFieldExerciseDateDesc,
			OptionProductFieldTradeTimeDesc,
			OptionProductFieldTick,
			OptionProductFieldPriceLimitRule,
			OptionProductFieldOptStatus,
			OptionProductFieldContractSizeUnit,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "opt_undl" {
		t.Fatalf("expected api_name %q, got %v", "opt_undl", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,undl_code,ulacode,undl_name,opt_name,effect_date,out_date,exchange,call_put,opt_type,contract_size,order_unit,expire_month_rule,strike_rule,exercise_type,settle_type,exercise_date_desc,trade_time_desc,tick,price_limit_rule,opt_status,contract_size_unit" {
		t.Fatalf("expected fields %q, got %v", "ts_code,undl_code,ulacode,undl_name,opt_name,effect_date,out_date,exchange,call_put,opt_type,contract_size,order_unit,expire_month_rule,strike_rule,exercise_type,settle_type,exercise_date_desc,trade_time_desc,tick,price_limit_rule,opt_status,contract_size_unit", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":    "510300.SH",
		"opt_status": "L",
		"exchange":   "SSE",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &OptionProductItem{
		TSCode:           "ts_code",
		UndlCode:         "undl_code",
		UlaCode:          "ulacode",
		UndlName:         "undl_name",
		OptName:          "opt_name",
		EffectDate:       "effect_date",
		OutDate:          "out_date",
		Exchange:         "exchange",
		CallPut:          "call_put",
		OptType:          "opt_type",
		ContractSize:     1.5,
		OrderUnit:        "order_unit",
		ExpireMonthRule:  "expire_month_rule",
		StrikeRule:       "strike_rule",
		ExerciseType:     "exercise_type",
		SettleType:       "settle_type",
		ExerciseDateDesc: "exercise_date_desc",
		TradeTimeDesc:    "trade_time_desc",
		Tick:             2.5,
		PriceLimitRule:   "price_limit_rule",
		OptStatus:        "opt_status",
		ContractSizeUnit: "contract_size_unit",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestOptionProductParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params OptionProductParams
		want   string
	}{
		{
			name: "every parameter",
			params: OptionProductParams{
				TSCode:    "510300.SH",
				OptStatus: OptionProductStatusNormal,
				Exchange:  ExchangeSSE,
			},
			want: `{"ts_code":"510300.SH","opt_status":"L","exchange":"SSE"}`,
		},
		{
			name:   "no parameter",
			params: OptionProductParams{},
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

func TestOptionProductInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *OptionProductParams
	}{
		{
			name: "invalid opt_status",
			params: &OptionProductParams{
				TSCode:    "510300.SH",
				OptStatus: "XXXX",
				Exchange:  ExchangeSSE,
			},
		},
		{
			name: "unknown exchange",
			params: &OptionProductParams{
				TSCode:    "510300.SH",
				OptStatus: OptionProductStatusNormal,
				Exchange:  "XXXX",
			},
		},
		{
			name: "unknown field",
			params: &OptionProductParams{
				TSCode:    "510300.SH",
				OptStatus: OptionProductStatusNormal,
				Exchange:  ExchangeSSE,
				Fields: []string{
					OptionProductFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &OptionProductParams{
				TSCode:    "510300.SH",
				OptStatus: OptionProductStatusNormal,
				Exchange:  ExchangeSSE,
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.OptionProduct(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestOptionProductAPIError(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.OptionProduct(context.Background(), &OptionProductParams{
		TSCode:    "510300.SH",
		OptStatus: OptionProductStatusNormal,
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

func TestOptionProductWithoutData(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.OptionProduct(context.Background(), &OptionProductParams{
		TSCode:    "510300.SH",
		OptStatus: OptionProductStatusNormal,
		Exchange:  ExchangeSSE,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestOptionProductDecodeError(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","undl_code","ulacode","undl_name","opt_name","effect_date","out_date","exchange","call_put","opt_type","contract_size","order_unit","expire_month_rule","strike_rule","exercise_type","settle_type","exercise_date_desc","trade_time_desc","tick","price_limit_rule","opt_status","contract_size_unit"],"items":[["ts_code","undl_code","ulacode","undl_name","opt_name","effect_date","out_date","exchange","call_put","opt_type","0.5","order_unit","expire_month_rule","strike_rule","exercise_type","settle_type","exercise_date_desc","trade_time_desc",2.5,"price_limit_rule","opt_status","contract_size_unit"]]}}`))
	})

	items, err := api.OptionProduct(context.Background(), &OptionProductParams{
		TSCode:    "510300.SH",
		OptStatus: OptionProductStatusNormal,
		Exchange:  ExchangeSSE,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestOptionProductDoesNotPaginate(t *testing.T) {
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

	if _, err := api.OptionProduct(context.Background(), &OptionProductParams{
		TSCode:    "510300.SH",
		OptStatus: OptionProductStatusNormal,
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

func TestOptionProductInvalidRequestOption(t *testing.T) {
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

	params := &OptionProductParams{
		TSCode:    "510300.SH",
		OptStatus: OptionProductStatusNormal,
		Exchange:  ExchangeSSE,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.OptionProduct(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestOptionProductNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.OptionProduct(context.Background(), nil)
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
