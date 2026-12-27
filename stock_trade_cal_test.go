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

func TestTradeCalender(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["exchange","cal_date","is_open","pretrade_date"],"items":[["SSE","20180101","0",null],["SSE","20180102","1","20171229"]]}}`))
	})

	items, err := api.TradeCalender(context.Background(), &TradeCalenderParams{
		Exchange:  ExchangeSSE,
		StartDate: "20180101",
		EndDate:   "20180102",
		Fields: []string{
			TradeCalenderFieldExchange,
			TradeCalenderFieldCalDate,
			TradeCalenderFieldIsOpen,
			TradeCalenderFieldPretradeDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "trade_cal" {
		t.Fatalf("expected api_name %q, got %v", "trade_cal", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "exchange,cal_date,is_open,pretrade_date" {
		t.Fatalf("expected fields %q, got %v", "exchange,cal_date,is_open,pretrade_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["exchange"]; got != "SSE" {
		t.Fatalf("expected exchange %q, got %v", "SSE", got)
	}

	if got := params["start_date"]; got != "20180101" {
		t.Fatalf("expected start_date %q, got %v", "20180101", got)
	}

	if got := params["end_date"]; got != "20180102" {
		t.Fatalf("expected end_date %q, got %v", "20180102", got)
	}

	if _, ok := params["is_open"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Exchange != ExchangeSSE {
		t.Errorf("expected exchange %q, got %q", ExchangeSSE, first.Exchange)
	}
	if first.CalDate != "20180101" {
		t.Errorf("expected cal_date %q, got %q", "20180101", first.CalDate)
	}
	if first.IsOpen != TradeCalenderIsOpenClosed {
		t.Errorf("expected is_open %q, got %q", TradeCalenderIsOpenClosed, first.IsOpen)
	}
	if first.PretradeDate != "" {
		t.Errorf("expected an empty pretrade_date, got %q", first.PretradeDate)
	}

	second := items[1]
	if second.CalDate != "20180102" {
		t.Errorf("expected cal_date %q, got %q", "20180102", second.CalDate)
	}
	if second.IsOpen != TradeCalenderIsOpenTrading {
		t.Errorf("expected is_open %q, got %q", TradeCalenderIsOpenTrading, second.IsOpen)
	}
	if second.PretradeDate != "20171229" {
		t.Errorf("expected pretrade_date %q, got %q", "20171229", second.PretradeDate)
	}
}

func TestTradeCalenderAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.TradeCalender(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestTradeCalenderWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.TradeCalender(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestTradeCalenderAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.TradeCalender(context.Background(), &TradeCalenderParams{
		Exchange:  ExchangeCFFEX,
		StartDate: "20180101",
		EndDate:   "20181231",
		IsOpen:    TradeCalenderIsOpenTrading,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}
	delete(params, "limit")
	delete(params, "offset")

	want := map[string]any{
		"exchange":   "CFFEX",
		"start_date": "20180101",
		"end_date":   "20181231",
		"is_open":    "1",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestTradeCalenderInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *TradeCalenderParams
	}{
		{"unknown exchange", &TradeCalenderParams{Exchange: "HKEX"}},
		{"exchange not supported by trade_cal", &TradeCalenderParams{Exchange: ExchangeBSE}},
		{"start_date with dashes", &TradeCalenderParams{StartDate: "2018-01-01"}},
		{"start_date with seven digits", &TradeCalenderParams{StartDate: "2018011"}},
		{"start_date out of the calendar", &TradeCalenderParams{StartDate: "20180230"}},
		{"end_date with a time", &TradeCalenderParams{EndDate: "20180101 00:00:00"}},
		{"end_date out of the calendar", &TradeCalenderParams{EndDate: "20181301"}},
		{"unknown is_open", &TradeCalenderParams{IsOpen: "2"}},
		{"unknown field", &TradeCalenderParams{Fields: []string{TradeCalenderFieldCalDate, "ts_code"}}},
		{"empty field", &TradeCalenderParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.TradeCalender(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestTradeCalenderInvalidRequestOption(t *testing.T) {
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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.TradeCalender(context.Background(), nil, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestTradeCalenderPaginates(t *testing.T) {
	var calls atomic.Int32
	var params []map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = append(params, body.Params)

		writeTestPage(t, w, tradeCalenderPageSize, calls.Add(1) == 1)
	})

	items, err := api.TradeCalender(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*tradeCalenderPageSize {
		t.Fatalf("expected %d items, got %d", 2*tradeCalenderPageSize, len(items))
	}

	if got := params[0]["limit"]; got != float64(tradeCalenderPageSize) {
		t.Errorf("expected limit %d on the first page, got %v", tradeCalenderPageSize, got)
	}
	if _, ok := params[0]["offset"]; ok {
		t.Errorf("expected no offset on the first page, got %v", params[0]["offset"])
	}
	if got := params[1]["offset"]; got != float64(tradeCalenderPageSize) {
		t.Errorf("expected offset %d on the second page, got %v", tradeCalenderPageSize, got)
	}
}

func TestTradeCalenderStopsOnEmptyPage(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			writeTestPage(t, w, tradeCalenderPageSize, true)
			return
		}

		writeTestPage(t, w, 0, true)
	})

	items, err := api.TradeCalender(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != tradeCalenderPageSize {
		t.Fatalf("expected %d items, got %d", tradeCalenderPageSize, len(items))
	}
}

func TestTradeCalenderStopsOnShortPage(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, tradeCalenderPageSize-1, true)
	})

	items, err := api.TradeCalender(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	if len(items) != tradeCalenderPageSize-1 {
		t.Fatalf("expected %d items, got %d", tradeCalenderPageSize-1, len(items))
	}
}

func TestTradeCalenderMaxPages(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, tradeCalenderPageSize, true)
	})

	items, err := api.TradeCalender(context.Background(), nil, &RequestOption{
		RateLimit: &RateLimitConfig{},
		MaxPages:  1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	if len(items) != tradeCalenderPageSize {
		t.Fatalf("expected %d items, got %d", tradeCalenderPageSize, len(items))
	}
}

func TestTradeCalenderDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["cal_date","is_open"],"items":[["20180101",1]]}}`))
	})

	items, err := api.TradeCalender(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestTradeCalenderParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params TradeCalenderParams
		want   string
	}{
		{
			name: "every parameter",
			params: TradeCalenderParams{
				Exchange:  ExchangeSSE,
				StartDate: "20180101",
				EndDate:   "20181231",
				IsOpen:    TradeCalenderIsOpenTrading,
				Fields:    []string{TradeCalenderFieldCalDate, TradeCalenderFieldIsOpen},
			},
			want: `{"exchange":"SSE","start_date":"20180101","end_date":"20181231","is_open":"1"}`,
		},
		{
			name:   "no parameter",
			params: TradeCalenderParams{},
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
