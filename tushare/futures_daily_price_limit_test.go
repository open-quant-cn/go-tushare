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

func TestFuturesDailyPriceLimit(t *testing.T) {
	var body map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","up_limit","down_limit","m_ratio","cont","exchange"],"items":[["trade_date","ts_code","name",1.5,2.5,3.5,"cont","exchange"]]}}`))
	})

	items, err := api.FuturesDailyPriceLimit(context.Background(), &FuturesDailyPriceLimitParams{
		TSCode:    "CU2501.SHF",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		Cont:      "CU",
		Exchange:  ExchangeCFFEX,
		Fields: []string{
			FuturesDailyPriceLimitFieldTradeDate,
			FuturesDailyPriceLimitFieldTSCode,
			FuturesDailyPriceLimitFieldName,
			FuturesDailyPriceLimitFieldUpLimit,
			FuturesDailyPriceLimitFieldDownLimit,
			FuturesDailyPriceLimitFieldMRatio,
			FuturesDailyPriceLimitFieldCont,
			FuturesDailyPriceLimitFieldExchange,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "ft_limit" {
		t.Fatalf("expected api_name %q, got %v", "ft_limit", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,name,up_limit,down_limit,m_ratio,cont,exchange" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,name,up_limit,down_limit,m_ratio,cont,exchange", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":    "CU2501.SHF",
		"trade_date": "20250102",
		"start_date": "20250101",
		"end_date":   "20250110",
		"cont":       "CU",
		"exchange":   "CFFEX",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FuturesDailyPriceLimitItem{
		TradeDate: "trade_date",
		TSCode:    "ts_code",
		Name:      "name",
		UpLimit:   1.5,
		DownLimit: 2.5,
		MRatio:    3.5,
		Cont:      "cont",
		Exchange:  "exchange",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFuturesDailyPriceLimitParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FuturesDailyPriceLimitParams
		want   string
	}{
		{
			name: "every parameter",
			params: FuturesDailyPriceLimitParams{
				TSCode:    "CU2501.SHF",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				Cont:      "CU",
				Exchange:  ExchangeCFFEX,
			},
			want: `{"ts_code":"CU2501.SHF","trade_date":"20250102","start_date":"20250101","end_date":"20250110","cont":"CU","exchange":"CFFEX"}`,
		},
		{
			name:   "no parameter",
			params: FuturesDailyPriceLimitParams{},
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

func TestFuturesDailyPriceLimitInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FuturesDailyPriceLimitParams
	}{
		{
			name: "trade_date with dashes",
			params: &FuturesDailyPriceLimitParams{
				TSCode:    "CU2501.SHF",
				TradeDate: "2018-05-02",
				StartDate: "20250101",
				EndDate:   "20250110",
				Cont:      "CU",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "trade_date out of the calendar",
			params: &FuturesDailyPriceLimitParams{
				TSCode:    "CU2501.SHF",
				TradeDate: "20180532",
				StartDate: "20250101",
				EndDate:   "20250110",
				Cont:      "CU",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "start_date with dashes",
			params: &FuturesDailyPriceLimitParams{
				TSCode:    "CU2501.SHF",
				TradeDate: "20250102",
				StartDate: "2018-05-02",
				EndDate:   "20250110",
				Cont:      "CU",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "start_date out of the calendar",
			params: &FuturesDailyPriceLimitParams{
				TSCode:    "CU2501.SHF",
				TradeDate: "20250102",
				StartDate: "20180532",
				EndDate:   "20250110",
				Cont:      "CU",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "end_date with dashes",
			params: &FuturesDailyPriceLimitParams{
				TSCode:    "CU2501.SHF",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "2018-05-02",
				Cont:      "CU",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "end_date out of the calendar",
			params: &FuturesDailyPriceLimitParams{
				TSCode:    "CU2501.SHF",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20180532",
				Cont:      "CU",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "unknown exchange",
			params: &FuturesDailyPriceLimitParams{
				TSCode:    "CU2501.SHF",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				Cont:      "CU",
				Exchange:  "XXXX",
			},
		},
		{
			name: "unknown field",
			params: &FuturesDailyPriceLimitParams{
				TSCode:    "CU2501.SHF",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				Cont:      "CU",
				Exchange:  ExchangeCFFEX,
				Fields: []string{
					FuturesDailyPriceLimitFieldTradeDate,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &FuturesDailyPriceLimitParams{
				TSCode:    "CU2501.SHF",
				TradeDate: "20250102",
				StartDate: "20250101",
				EndDate:   "20250110",
				Cont:      "CU",
				Exchange:  ExchangeCFFEX,
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesDailyPriceLimit(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesDailyPriceLimitAPIError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FuturesDailyPriceLimit(context.Background(), &FuturesDailyPriceLimitParams{
		TSCode:    "CU2501.SHF",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		Cont:      "CU",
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

func TestFuturesDailyPriceLimitWithoutData(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesDailyPriceLimit(context.Background(), &FuturesDailyPriceLimitParams{
		TSCode:    "CU2501.SHF",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		Cont:      "CU",
		Exchange:  ExchangeCFFEX,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFuturesDailyPriceLimitDecodeError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","up_limit","down_limit","m_ratio","cont","exchange"],"items":[["trade_date","ts_code","name","0.5",2.5,3.5,"cont","exchange"]]}}`))
	})

	items, err := api.FuturesDailyPriceLimit(context.Background(), &FuturesDailyPriceLimitParams{
		TSCode:    "CU2501.SHF",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		Cont:      "CU",
		Exchange:  ExchangeCFFEX,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFuturesDailyPriceLimitDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date"],"items":[["trade_date"]],"has_more":true}}`))
	})

	if _, err := api.FuturesDailyPriceLimit(context.Background(), &FuturesDailyPriceLimitParams{
		TSCode:    "CU2501.SHF",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		Cont:      "CU",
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

func TestFuturesDailyPriceLimitInvalidRequestOption(t *testing.T) {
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

	params := &FuturesDailyPriceLimitParams{
		TSCode:    "CU2501.SHF",
		TradeDate: "20250102",
		StartDate: "20250101",
		EndDate:   "20250110",
		Cont:      "CU",
		Exchange:  ExchangeCFFEX,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesDailyPriceLimit(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesDailyPriceLimitNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesDailyPriceLimit(context.Background(), nil)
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
