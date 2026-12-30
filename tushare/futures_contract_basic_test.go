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

func TestFuturesContractBasic(t *testing.T) {
	var body map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","symbol","exchange","name","fut_code","multiplier","trade_unit","per_unit","quote_unit","quote_unit_desc","d_mode_desc","list_date","delist_date","d_month","last_ddate","trade_time_desc"],"items":[["ts_code","symbol","exchange","name","fut_code",1.5,"trade_unit",2.5,"quote_unit","quote_unit_desc","d_mode_desc","list_date","delist_date","d_month","last_ddate","trade_time_desc"]]}}`))
	})

	items, err := api.FuturesContractBasic(context.Background(), &FuturesContractBasicParams{
		Exchange: ExchangeCFFEX,
		FutType:  FuturesContractBasicFutTypeRegular,
		FutCode:  "AG",
		ListDate: "20250101",
		Fields: []string{
			FuturesContractBasicFieldTSCode,
			FuturesContractBasicFieldSymbol,
			FuturesContractBasicFieldExchange,
			FuturesContractBasicFieldName,
			FuturesContractBasicFieldFutCode,
			FuturesContractBasicFieldMultiplier,
			FuturesContractBasicFieldTradeUnit,
			FuturesContractBasicFieldPerUnit,
			FuturesContractBasicFieldQuoteUnit,
			FuturesContractBasicFieldQuoteUnitDesc,
			FuturesContractBasicFieldDModeDesc,
			FuturesContractBasicFieldListDate,
			FuturesContractBasicFieldDelistDate,
			FuturesContractBasicFieldDMonth,
			FuturesContractBasicFieldLastDDate,
			FuturesContractBasicFieldTradeTimeDesc,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fut_basic" {
		t.Fatalf("expected api_name %q, got %v", "fut_basic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,symbol,exchange,name,fut_code,multiplier,trade_unit,per_unit,quote_unit,quote_unit_desc,d_mode_desc,list_date,delist_date,d_month,last_ddate,trade_time_desc" {
		t.Fatalf("expected fields %q, got %v", "ts_code,symbol,exchange,name,fut_code,multiplier,trade_unit,per_unit,quote_unit,quote_unit_desc,d_mode_desc,list_date,delist_date,d_month,last_ddate,trade_time_desc", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"exchange":  "CFFEX",
		"fut_type":  "1",
		"fut_code":  "AG",
		"list_date": "20250101",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FuturesContractBasicItem{
		TSCode:        "ts_code",
		Symbol:        "symbol",
		Exchange:      "exchange",
		Name:          "name",
		FutCode:       "fut_code",
		Multiplier:    1.5,
		TradeUnit:     "trade_unit",
		PerUnit:       2.5,
		QuoteUnit:     "quote_unit",
		QuoteUnitDesc: "quote_unit_desc",
		DModeDesc:     "d_mode_desc",
		ListDate:      "list_date",
		DelistDate:    "delist_date",
		DMonth:        "d_month",
		LastDDate:     "last_ddate",
		TradeTimeDesc: "trade_time_desc",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFuturesContractBasicParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FuturesContractBasicParams
		want   string
	}{
		{
			name: "every parameter",
			params: FuturesContractBasicParams{
				Exchange: ExchangeCFFEX,
				FutType:  FuturesContractBasicFutTypeRegular,
				FutCode:  "AG",
				ListDate: "20250101",
			},
			want: `{"exchange":"CFFEX","fut_type":"1","fut_code":"AG","list_date":"20250101"}`,
		},
		{
			name:   "no parameter",
			params: FuturesContractBasicParams{},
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

func TestFuturesContractBasicInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FuturesContractBasicParams
	}{
		{
			name: "missing exchange",
			params: &FuturesContractBasicParams{
				Exchange: "",
				FutType:  FuturesContractBasicFutTypeRegular,
				FutCode:  "AG",
				ListDate: "20250101",
			},
		},
		{
			name: "unknown exchange",
			params: &FuturesContractBasicParams{
				Exchange: "XXXX",
				FutType:  FuturesContractBasicFutTypeRegular,
				FutCode:  "AG",
				ListDate: "20250101",
			},
		},
		{
			name: "invalid fut_type",
			params: &FuturesContractBasicParams{
				Exchange: ExchangeCFFEX,
				FutType:  "XXXX",
				FutCode:  "AG",
				ListDate: "20250101",
			},
		},
		{
			name: "list_date with dashes",
			params: &FuturesContractBasicParams{
				Exchange: ExchangeCFFEX,
				FutType:  FuturesContractBasicFutTypeRegular,
				FutCode:  "AG",
				ListDate: "2018-05-02",
			},
		},
		{
			name: "list_date out of the calendar",
			params: &FuturesContractBasicParams{
				Exchange: ExchangeCFFEX,
				FutType:  FuturesContractBasicFutTypeRegular,
				FutCode:  "AG",
				ListDate: "20180532",
			},
		},
		{
			name: "unknown field",
			params: &FuturesContractBasicParams{
				Exchange: ExchangeCFFEX,
				FutType:  FuturesContractBasicFutTypeRegular,
				FutCode:  "AG",
				ListDate: "20250101",
				Fields: []string{
					FuturesContractBasicFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &FuturesContractBasicParams{
				Exchange: ExchangeCFFEX,
				FutType:  FuturesContractBasicFutTypeRegular,
				FutCode:  "AG",
				ListDate: "20250101",
				Fields:   []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesContractBasic(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesContractBasicAPIError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FuturesContractBasic(context.Background(), &FuturesContractBasicParams{
		Exchange: ExchangeCFFEX,
		FutType:  FuturesContractBasicFutTypeRegular,
		FutCode:  "AG",
		ListDate: "20250101",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFuturesContractBasicWithoutData(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesContractBasic(context.Background(), &FuturesContractBasicParams{
		Exchange: ExchangeCFFEX,
		FutType:  FuturesContractBasicFutTypeRegular,
		FutCode:  "AG",
		ListDate: "20250101",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFuturesContractBasicDecodeError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","symbol","exchange","name","fut_code","multiplier","trade_unit","per_unit","quote_unit","quote_unit_desc","d_mode_desc","list_date","delist_date","d_month","last_ddate","trade_time_desc"],"items":[["ts_code","symbol","exchange","name","fut_code","0.5","trade_unit",2.5,"quote_unit","quote_unit_desc","d_mode_desc","list_date","delist_date","d_month","last_ddate","trade_time_desc"]]}}`))
	})

	items, err := api.FuturesContractBasic(context.Background(), &FuturesContractBasicParams{
		Exchange: ExchangeCFFEX,
		FutType:  FuturesContractBasicFutTypeRegular,
		FutCode:  "AG",
		ListDate: "20250101",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFuturesContractBasicDoesNotPaginate(t *testing.T) {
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

	if _, err := api.FuturesContractBasic(context.Background(), &FuturesContractBasicParams{
		Exchange: ExchangeCFFEX,
		FutType:  FuturesContractBasicFutTypeRegular,
		FutCode:  "AG",
		ListDate: "20250101",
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

func TestFuturesContractBasicInvalidRequestOption(t *testing.T) {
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

	params := &FuturesContractBasicParams{
		Exchange: ExchangeCFFEX,
		FutType:  FuturesContractBasicFutTypeRegular,
		FutCode:  "AG",
		ListDate: "20250101",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesContractBasic(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesContractBasicNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.FuturesContractBasic(context.Background(), nil); err == nil {
		t.Fatal("expected an error")
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}
