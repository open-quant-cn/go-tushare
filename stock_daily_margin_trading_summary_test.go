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

func TestStockDailyMarginTradingSummary(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","exchange_id","rzye","rzmre","rzrqye"],"items":[["20180802","SZSE",349505400000,13475490000,350588800000],["20180802","SSE",531174600000,14845840000,537204200000]]}}`))
	})

	items, err := api.DailyMarginTradingSummary(context.Background(), &StockDailyMarginTradingSummaryParams{
		TradeDate: "20180802",
		Fields: []string{
			StockDailyMarginTradingSummaryFieldTradeDate,
			StockDailyMarginTradingSummaryFieldExchangeID,
			StockDailyMarginTradingSummaryFieldRzye,
			StockDailyMarginTradingSummaryFieldRzmre,
			StockDailyMarginTradingSummaryFieldRzrqye,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "margin" {
		t.Fatalf("expected api_name %q, got %v", "margin", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,exchange_id,rzye,rzmre,rzrqye" {
		t.Fatalf("expected fields %q, got %v", "trade_date,exchange_id,rzye,rzmre,rzrqye", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20180802" {
		t.Fatalf("expected trade_date %q, got %v", "20180802", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20180802" {
		t.Errorf("expected trade_date %q, got %q", "20180802", first.TradeDate)
	}
	if first.ExchangeID != "SZSE" {
		t.Errorf("expected exchange_id %q, got %q", "SZSE", first.ExchangeID)
	}
	if first.Rzye != 349505400000 {
		t.Errorf("expected rzye %v, got %v", 349505400000, first.Rzye)
	}
	if first.Rzmre != 13475490000 {
		t.Errorf("expected rzmre %v, got %v", 13475490000, first.Rzmre)
	}
	if first.Rzrqye != 350588800000 {
		t.Errorf("expected rzrqye %v, got %v", 350588800000, first.Rzrqye)
	}

	second := items[1]
	if second.TradeDate != "20180802" {
		t.Errorf("expected trade_date %q, got %q", "20180802", second.TradeDate)
	}
	if second.ExchangeID != "SSE" {
		t.Errorf("expected exchange_id %q, got %q", "SSE", second.ExchangeID)
	}
	if second.Rzye != 531174600000 {
		t.Errorf("expected rzye %v, got %v", 531174600000, second.Rzye)
	}
	if second.Rzmre != 14845840000 {
		t.Errorf("expected rzmre %v, got %v", 14845840000, second.Rzmre)
	}
	if second.Rzrqye != 537204200000 {
		t.Errorf("expected rzrqye %v, got %v", 537204200000, second.Rzrqye)
	}
}

func TestStockDailyMarginTradingSummaryAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","exchange_id","rzye","rzmre","rzche","rqye","rqmcl","rzrqye","rqyl"],"items":[["trade_date","exchange_id",3.5,4.5,5.5,6.5,7.5,8.5,9.5]]}}`))
	})

	items, err := api.DailyMarginTradingSummary(context.Background(), &StockDailyMarginTradingSummaryParams{
		TradeDate: "20180802",
		Fields:    stockDailyMarginTradingSummaryFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,exchange_id,rzye,rzmre,rzche,rqye,rqmcl,rzrqye,rqyl"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyMarginTradingSummaryItem{
		TradeDate:  "trade_date",
		ExchangeID: "exchange_id",
		Rzye:       3.5,
		Rzmre:      4.5,
		Rzche:      5.5,
		Rqye:       6.5,
		Rqmcl:      7.5,
		Rzrqye:     8.5,
		Rqyl:       9.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyMarginTradingSummaryAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyMarginTradingSummary(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyMarginTradingSummaryWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyMarginTradingSummary(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyMarginTradingSummaryAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyMarginTradingSummary(context.Background(), &StockDailyMarginTradingSummaryParams{
		TradeDate:  "20180802",
		StartDate:  "20180801",
		EndDate:    "20180802",
		ExchangeID: ExchangeSSE,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date":  "20180802",
		"start_date":  "20180801",
		"end_date":    "20180802",
		"exchange_id": "SSE",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyMarginTradingSummaryInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyMarginTradingSummaryParams
	}{
		{"trade_date with dashes", &StockDailyMarginTradingSummaryParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyMarginTradingSummaryParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockDailyMarginTradingSummaryParams{TradeDate: "20180802", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyMarginTradingSummaryParams{TradeDate: "20180802", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyMarginTradingSummaryParams{TradeDate: "20180802", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyMarginTradingSummaryParams{TradeDate: "20180802", EndDate: "20180532"}},
		{"unknown exchange_id", &StockDailyMarginTradingSummaryParams{TradeDate: "20180802", ExchangeID: "CFFEX"}},
		{"unknown field", &StockDailyMarginTradingSummaryParams{TradeDate: "20180802", Fields: []string{StockDailyMarginTradingSummaryFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockDailyMarginTradingSummaryParams{TradeDate: "20180802", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyMarginTradingSummary(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyMarginTradingSummaryInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyMarginTradingSummaryParams{
		TradeDate: "20180802",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyMarginTradingSummary(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyMarginTradingSummaryDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["600000.SH"]],"has_more":true}}`))
	})

	if _, err := api.DailyMarginTradingSummary(context.Background(), &StockDailyMarginTradingSummaryParams{
		TradeDate: "20180802",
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

func TestStockDailyMarginTradingSummaryDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","rzye"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyMarginTradingSummary(context.Background(), &StockDailyMarginTradingSummaryParams{
		TradeDate: "20180802",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyMarginTradingSummaryParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyMarginTradingSummaryParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyMarginTradingSummaryParams{
				TradeDate:  "20180802",
				StartDate:  "20180801",
				EndDate:    "20180802",
				ExchangeID: ExchangeSSE,
			},
			want: `{"trade_date":"20180802","start_date":"20180801","end_date":"20180802","exchange_id":"SSE"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyMarginTradingSummaryParams{},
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
