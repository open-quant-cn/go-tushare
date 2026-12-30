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

func TestStockDailyPriceLimitUpLadder(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","trade_date","nums"],"items":[["000833.SZ","粤桂股份","20241125","11"],["002611.SZ","东方精工","20241125","8"]]}}`))
	})

	items, err := api.DailyPriceLimitUpLadder(context.Background(), &StockDailyPriceLimitUpLadderParams{
		TradeDate: "20241125",
		Fields: []string{
			StockDailyPriceLimitUpLadderFieldTSCode,
			StockDailyPriceLimitUpLadderFieldName,
			StockDailyPriceLimitUpLadderFieldTradeDate,
			StockDailyPriceLimitUpLadderFieldNums,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "limit_step" {
		t.Fatalf("expected api_name %q, got %v", "limit_step", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,trade_date,nums" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,trade_date,nums", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20241125" {
		t.Fatalf("expected trade_date %q, got %v", "20241125", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "000833.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000833.SZ", first.TSCode)
	}
	if first.Name != "粤桂股份" {
		t.Errorf("expected name %q, got %q", "粤桂股份", first.Name)
	}
	if first.TradeDate != "20241125" {
		t.Errorf("expected trade_date %q, got %q", "20241125", first.TradeDate)
	}
	if first.Nums != "11" {
		t.Errorf("expected nums %q, got %q", "11", first.Nums)
	}

	second := items[1]
	if second.TSCode != "002611.SZ" {
		t.Errorf("expected ts_code %q, got %q", "002611.SZ", second.TSCode)
	}
	if second.Name != "东方精工" {
		t.Errorf("expected name %q, got %q", "东方精工", second.Name)
	}
	if second.TradeDate != "20241125" {
		t.Errorf("expected trade_date %q, got %q", "20241125", second.TradeDate)
	}
	if second.Nums != "8" {
		t.Errorf("expected nums %q, got %q", "8", second.Nums)
	}
}

func TestStockDailyPriceLimitUpLadderAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","trade_date","nums"],"items":[["ts_code","name","trade_date","nums"]]}}`))
	})

	items, err := api.DailyPriceLimitUpLadder(context.Background(), &StockDailyPriceLimitUpLadderParams{
		TradeDate: "20241125",
		Fields:    StockDailyPriceLimitUpLadderFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,trade_date,nums"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyPriceLimitUpLadderItem{
		TSCode:    "ts_code",
		Name:      "name",
		TradeDate: "trade_date",
		Nums:      "nums",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyPriceLimitUpLadderAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyPriceLimitUpLadder(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyPriceLimitUpLadderWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyPriceLimitUpLadder(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyPriceLimitUpLadderAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyPriceLimitUpLadder(context.Background(), &StockDailyPriceLimitUpLadderParams{
		TradeDate: "20241125",
		TSCode:    "600000.SH",
		StartDate: "20241124",
		EndDate:   "20241125",
		Nums:      "2,3",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20241125",
		"ts_code":    "600000.SH",
		"start_date": "20241124",
		"end_date":   "20241125",
		"nums":       "2,3",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyPriceLimitUpLadderInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyPriceLimitUpLadderParams
	}{
		{"trade_date with dashes", &StockDailyPriceLimitUpLadderParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyPriceLimitUpLadderParams{TradeDate: "20180532"}},
		{"ts_code without suffix", &StockDailyPriceLimitUpLadderParams{TradeDate: "20241125", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockDailyPriceLimitUpLadderParams{TradeDate: "20241125", TSCode: "600000.HK"}},
		{"ts_code with a space", &StockDailyPriceLimitUpLadderParams{TradeDate: "20241125", TSCode: "600000.SH, 600036.SH"}},
		{"start_date with dashes", &StockDailyPriceLimitUpLadderParams{TradeDate: "20241125", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyPriceLimitUpLadderParams{TradeDate: "20241125", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyPriceLimitUpLadderParams{TradeDate: "20241125", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyPriceLimitUpLadderParams{TradeDate: "20241125", EndDate: "20180532"}},
		{"unknown field", &StockDailyPriceLimitUpLadderParams{TradeDate: "20241125", Fields: []string{StockDailyPriceLimitUpLadderFieldTSCode, "gross_margin"}}},
		{"empty field", &StockDailyPriceLimitUpLadderParams{TradeDate: "20241125", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyPriceLimitUpLadder(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyPriceLimitUpLadderInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyPriceLimitUpLadderParams{
		TradeDate: "20241125",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyPriceLimitUpLadder(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyPriceLimitUpLadderDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyPriceLimitUpLadder(context.Background(), &StockDailyPriceLimitUpLadderParams{
		TradeDate: "20241125",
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

func TestStockDailyPriceLimitUpLadderDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.DailyPriceLimitUpLadder(context.Background(), &StockDailyPriceLimitUpLadderParams{
		TradeDate: "20241125",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyPriceLimitUpLadderParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyPriceLimitUpLadderParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyPriceLimitUpLadderParams{
				TradeDate: "20241125",
				TSCode:    "600000.SH",
				StartDate: "20241124",
				EndDate:   "20241125",
				Nums:      "2,3",
			},
			want: `{"trade_date":"20241125","ts_code":"600000.SH","start_date":"20241124","end_date":"20241125","nums":"2,3"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyPriceLimitUpLadderParams{},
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
