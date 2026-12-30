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

func TestStockExchangeWatchlist(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","start_date","end_date","type"],"items":[["600000.SH","浦发银行","20180501","20180502","重点提示"],["600000.SH","万科A","20180801","20180802","重点提示"]]}}`))
	})

	items, err := api.ExchangeWatchlist(context.Background(), &StockExchangeWatchlistParams{
		Fields: []string{
			StockExchangeWatchlistFieldTSCode,
			StockExchangeWatchlistFieldName,
			StockExchangeWatchlistFieldStartDate,
			StockExchangeWatchlistFieldEndDate,
			StockExchangeWatchlistFieldType,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stk_alert" {
		t.Fatalf("expected api_name %q, got %v", "stk_alert", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,start_date,end_date,type" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,start_date,end_date,type", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.Name != "浦发银行" {
		t.Errorf("expected name %q, got %q", "浦发银行", first.Name)
	}
	if first.StartDate != "20180501" {
		t.Errorf("expected start_date %q, got %q", "20180501", first.StartDate)
	}
	if first.EndDate != "20180502" {
		t.Errorf("expected end_date %q, got %q", "20180502", first.EndDate)
	}
	if first.Type != "重点提示" {
		t.Errorf("expected type %q, got %q", "重点提示", first.Type)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.Name != "万科A" {
		t.Errorf("expected name %q, got %q", "万科A", second.Name)
	}
	if second.StartDate != "20180801" {
		t.Errorf("expected start_date %q, got %q", "20180801", second.StartDate)
	}
	if second.EndDate != "20180802" {
		t.Errorf("expected end_date %q, got %q", "20180802", second.EndDate)
	}
	if second.Type != "重点提示" {
		t.Errorf("expected type %q, got %q", "重点提示", second.Type)
	}
}

func TestStockExchangeWatchlistAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","start_date","end_date","type"],"items":[["ts_code","name","start_date","end_date","type"]]}}`))
	})

	items, err := api.ExchangeWatchlist(context.Background(), &StockExchangeWatchlistParams{
		Fields: StockExchangeWatchlistFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,start_date,end_date,type"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockExchangeWatchlistItem{
		TSCode:    "ts_code",
		Name:      "name",
		StartDate: "start_date",
		EndDate:   "end_date",
		Type:      "type",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockExchangeWatchlistAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ExchangeWatchlist(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockExchangeWatchlistWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ExchangeWatchlist(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockExchangeWatchlistAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ExchangeWatchlist(context.Background(), &StockExchangeWatchlistParams{
		TSCode:    "600000.SH",
		TradeDate: "20180502",
		StartDate: "20180101",
		EndDate:   "20180730",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"trade_date": "20180502",
		"start_date": "20180101",
		"end_date":   "20180730",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockExchangeWatchlistInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockExchangeWatchlistParams
	}{
		{"ts_code without suffix", &StockExchangeWatchlistParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockExchangeWatchlistParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockExchangeWatchlistParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockExchangeWatchlistParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockExchangeWatchlistParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockExchangeWatchlistParams{StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockExchangeWatchlistParams{StartDate: "20180532"}},
		{"end_date with dashes", &StockExchangeWatchlistParams{EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockExchangeWatchlistParams{EndDate: "20180532"}},
		{"unknown field", &StockExchangeWatchlistParams{Fields: []string{StockExchangeWatchlistFieldTSCode, "gross_margin"}}},
		{"empty field", &StockExchangeWatchlistParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ExchangeWatchlist(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockExchangeWatchlistInvalidRequestOption(t *testing.T) {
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

	params := &StockExchangeWatchlistParams{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ExchangeWatchlist(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockExchangeWatchlistDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ExchangeWatchlist(context.Background(), &StockExchangeWatchlistParams{}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockExchangeWatchlistDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name"],"items":[["600000.SH",20180502]]}}`))
	})

	items, err := api.ExchangeWatchlist(context.Background(), &StockExchangeWatchlistParams{})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockExchangeWatchlistParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockExchangeWatchlistParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockExchangeWatchlistParams{
				TSCode:    "600000.SH",
				TradeDate: "20180502",
				StartDate: "20180101",
				EndDate:   "20180730",
			},
			want: `{"ts_code":"600000.SH","trade_date":"20180502","start_date":"20180101","end_date":"20180730"}`,
		},
		{
			name:   "no parameter",
			params: StockExchangeWatchlistParams{},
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
