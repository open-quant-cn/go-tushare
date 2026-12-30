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

func TestOptionContractBasic(t *testing.T) {
	var body map[string]any

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","symbol","exchange","name","per_unit","opt_code","opt_type","call_put","exercise_type","exercise_price","opt_multiplier","s_month","maturity_date","list_price","list_date","delist_date","last_edate","last_ddate","quote_unit","min_price_chg"],"items":[["ts_code","symbol","exchange","name","per_unit","opt_code","opt_type","call_put","exercise_type",1.5,2.5,"s_month","maturity_date",3.5,"list_date","delist_date","last_edate","last_ddate","quote_unit","min_price_chg"]]}}`))
	})

	items, err := api.OptionContractBasic(context.Background(), &OptionContractBasicParams{
		TSCode:   "10012909.SH",
		Exchange: ExchangeSSE,
		ListDate: "20250102",
		OptCode:  "OPP2207.DCE",
		CallPut:  "认购",
		Fields: []string{
			OptionContractBasicFieldTSCode,
			OptionContractBasicFieldSymbol,
			OptionContractBasicFieldExchange,
			OptionContractBasicFieldName,
			OptionContractBasicFieldPerUnit,
			OptionContractBasicFieldOptCode,
			OptionContractBasicFieldOptType,
			OptionContractBasicFieldCallPut,
			OptionContractBasicFieldExerciseType,
			OptionContractBasicFieldExercisePrice,
			OptionContractBasicFieldOptMultiplier,
			OptionContractBasicFieldSMonth,
			OptionContractBasicFieldMaturityDate,
			OptionContractBasicFieldListPrice,
			OptionContractBasicFieldListDate,
			OptionContractBasicFieldDelistDate,
			OptionContractBasicFieldLastEDate,
			OptionContractBasicFieldLastDDate,
			OptionContractBasicFieldQuoteUnit,
			OptionContractBasicFieldMinPriceChg,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "opt_basic" {
		t.Fatalf("expected api_name %q, got %v", "opt_basic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,symbol,exchange,name,per_unit,opt_code,opt_type,call_put,exercise_type,exercise_price,opt_multiplier,s_month,maturity_date,list_price,list_date,delist_date,last_edate,last_ddate,quote_unit,min_price_chg" {
		t.Fatalf("expected fields %q, got %v", "ts_code,symbol,exchange,name,per_unit,opt_code,opt_type,call_put,exercise_type,exercise_price,opt_multiplier,s_month,maturity_date,list_price,list_date,delist_date,last_edate,last_ddate,quote_unit,min_price_chg", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":   "10012909.SH",
		"exchange":  "SSE",
		"list_date": "20250102",
		"opt_code":  "OPP2207.DCE",
		"call_put":  "认购",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &OptionContractBasicItem{
		TSCode:        "ts_code",
		Symbol:        "symbol",
		Exchange:      "exchange",
		Name:          "name",
		PerUnit:       "per_unit",
		OptCode:       "opt_code",
		OptType:       "opt_type",
		CallPut:       "call_put",
		ExerciseType:  "exercise_type",
		ExercisePrice: 1.5,
		OptMultiplier: 2.5,
		SMonth:        "s_month",
		MaturityDate:  "maturity_date",
		ListPrice:     3.5,
		ListDate:      "list_date",
		DelistDate:    "delist_date",
		LastEDate:     "last_edate",
		LastDDate:     "last_ddate",
		QuoteUnit:     "quote_unit",
		MinPriceChg:   "min_price_chg",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestOptionContractBasicParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params OptionContractBasicParams
		want   string
	}{
		{
			name: "every parameter",
			params: OptionContractBasicParams{
				TSCode:   "10012909.SH",
				Exchange: ExchangeSSE,
				ListDate: "20250102",
				OptCode:  "OPP2207.DCE",
				CallPut:  "认购",
			},
			want: `{"ts_code":"10012909.SH","exchange":"SSE","list_date":"20250102","opt_code":"OPP2207.DCE","call_put":"认购"}`,
		},
		{
			name:   "no parameter",
			params: OptionContractBasicParams{},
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

func TestOptionContractBasicInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *OptionContractBasicParams
	}{
		{
			name: "unknown exchange",
			params: &OptionContractBasicParams{
				TSCode:   "10012909.SH",
				Exchange: "XXXX",
				ListDate: "20250102",
				OptCode:  "OPP2207.DCE",
				CallPut:  "认购",
			},
		},
		{
			name: "list_date with dashes",
			params: &OptionContractBasicParams{
				TSCode:   "10012909.SH",
				Exchange: ExchangeSSE,
				ListDate: "2018-05-02",
				OptCode:  "OPP2207.DCE",
				CallPut:  "认购",
			},
		},
		{
			name: "list_date out of the calendar",
			params: &OptionContractBasicParams{
				TSCode:   "10012909.SH",
				Exchange: ExchangeSSE,
				ListDate: "20180532",
				OptCode:  "OPP2207.DCE",
				CallPut:  "认购",
			},
		},
		{
			name: "unknown field",
			params: &OptionContractBasicParams{
				TSCode:   "10012909.SH",
				Exchange: ExchangeSSE,
				ListDate: "20250102",
				OptCode:  "OPP2207.DCE",
				CallPut:  "认购",
				Fields: []string{
					OptionContractBasicFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &OptionContractBasicParams{
				TSCode:   "10012909.SH",
				Exchange: ExchangeSSE,
				ListDate: "20250102",
				OptCode:  "OPP2207.DCE",
				CallPut:  "认购",
				Fields:   []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.OptionContractBasic(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestOptionContractBasicAPIError(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.OptionContractBasic(context.Background(), &OptionContractBasicParams{
		TSCode:   "10012909.SH",
		Exchange: ExchangeSSE,
		ListDate: "20250102",
		OptCode:  "OPP2207.DCE",
		CallPut:  "认购",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestOptionContractBasicWithoutData(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.OptionContractBasic(context.Background(), &OptionContractBasicParams{
		TSCode:   "10012909.SH",
		Exchange: ExchangeSSE,
		ListDate: "20250102",
		OptCode:  "OPP2207.DCE",
		CallPut:  "认购",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestOptionContractBasicDecodeError(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","symbol","exchange","name","per_unit","opt_code","opt_type","call_put","exercise_type","exercise_price","opt_multiplier","s_month","maturity_date","list_price","list_date","delist_date","last_edate","last_ddate","quote_unit","min_price_chg"],"items":[["ts_code","symbol","exchange","name","per_unit","opt_code","opt_type","call_put","exercise_type","0.5",2.5,"s_month","maturity_date",3.5,"list_date","delist_date","last_edate","last_ddate","quote_unit","min_price_chg"]]}}`))
	})

	items, err := api.OptionContractBasic(context.Background(), &OptionContractBasicParams{
		TSCode:   "10012909.SH",
		Exchange: ExchangeSSE,
		ListDate: "20250102",
		OptCode:  "OPP2207.DCE",
		CallPut:  "认购",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestOptionContractBasicDoesNotPaginate(t *testing.T) {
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

	if _, err := api.OptionContractBasic(context.Background(), &OptionContractBasicParams{
		TSCode:   "10012909.SH",
		Exchange: ExchangeSSE,
		ListDate: "20250102",
		OptCode:  "OPP2207.DCE",
		CallPut:  "认购",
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

func TestOptionContractBasicInvalidRequestOption(t *testing.T) {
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

	params := &OptionContractBasicParams{
		TSCode:   "10012909.SH",
		Exchange: ExchangeSSE,
		ListDate: "20250102",
		OptCode:  "OPP2207.DCE",
		CallPut:  "认购",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.OptionContractBasic(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestOptionContractBasicNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.OptionContractBasic(context.Background(), nil)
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
