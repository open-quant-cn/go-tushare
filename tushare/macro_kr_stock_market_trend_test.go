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

func TestKRStockMarketTrend(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","category","metric","kospi"],"items":[["20261103","Stock Price Index","Daily Index",5648.79],["20261103","Stock Price Index","Change from the Previous Day",-210.29]]}}`))
	})

	items, err := api.KRStockMarketTrend(context.Background(), &KRStockMarketTrendParams{
		TradeDate: "20261103",
		Fields: []string{
			KRStockMarketTrendFieldTradeDate,
			KRStockMarketTrendFieldCategory,
			KRStockMarketTrendFieldMetric,
			KRStockMarketTrendFieldKospi,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stk_trend_kofia" {
		t.Fatalf("expected api_name %q, got %v", "stk_trend_kofia", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,category,metric,kospi" {
		t.Fatalf("expected fields %q, got %v", "trade_date,category,metric,kospi", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20261103" {
		t.Fatalf("expected trade_date %q, got %v", "20261103", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20261103" {
		t.Errorf("expected trade_date %q, got %q", "20261103", first.TradeDate)
	}
	if first.Category != "Stock Price Index" {
		t.Errorf("expected category %q, got %q", "Stock Price Index", first.Category)
	}
	if first.Metric != "Daily Index" {
		t.Errorf("expected metric %q, got %q", "Daily Index", first.Metric)
	}
	if first.Kospi != 5648.79 {
		t.Errorf("expected kospi %v, got %v", 5648.79, first.Kospi)
	}

	second := items[1]
	if second.TradeDate != "20261103" {
		t.Errorf("expected trade_date %q, got %q", "20261103", second.TradeDate)
	}
	if second.Category != "Stock Price Index" {
		t.Errorf("expected category %q, got %q", "Stock Price Index", second.Category)
	}
	if second.Metric != "Change from the Previous Day" {
		t.Errorf("expected metric %q, got %q", "Change from the Previous Day", second.Metric)
	}
	if second.Kospi != -210.29 {
		t.Errorf("expected kospi %v, got %v", -210.29, second.Kospi)
	}
}

func TestKRStockMarketTrendAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","category","metric","kospi","kosdaq","k_otc"],"items":[["trade_date","category","metric",4.5,5.5,6.5]]}}`))
	})

	items, err := api.KRStockMarketTrend(context.Background(), &KRStockMarketTrendParams{
		TradeDate: "20261103",
		Fields:    KrStockMarketTrendFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,category,metric,kospi,kosdaq,k_otc"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &KRStockMarketTrendItem{
		TradeDate: "trade_date",
		Category:  "category",
		Metric:    "metric",
		Kospi:     4.5,
		Kosdaq:    5.5,
		KOtc:      6.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestKRStockMarketTrendAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.KRStockMarketTrend(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestKRStockMarketTrendWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.KRStockMarketTrend(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestKRStockMarketTrendAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.KRStockMarketTrend(context.Background(), &KRStockMarketTrendParams{
		TradeDate: "20261103",
		StartDate: "20260101",
		EndDate:   "20261103",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20261103",
		"start_date": "20260101",
		"end_date":   "20261103",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestKRStockMarketTrendInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *KRStockMarketTrendParams
	}{
		{"trade_date with dashes", &KRStockMarketTrendParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &KRStockMarketTrendParams{TradeDate: "20180532"}},
		{"start_date with dashes", &KRStockMarketTrendParams{TradeDate: "20261103", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &KRStockMarketTrendParams{TradeDate: "20261103", StartDate: "20180532"}},
		{"end_date with dashes", &KRStockMarketTrendParams{TradeDate: "20261103", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &KRStockMarketTrendParams{TradeDate: "20261103", EndDate: "20180532"}},
		{"unknown field", &KRStockMarketTrendParams{TradeDate: "20261103", Fields: []string{KRStockMarketTrendFieldTradeDate, "gross_margin"}}},
		{"empty field", &KRStockMarketTrendParams{TradeDate: "20261103", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KRStockMarketTrend(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKRStockMarketTrendInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &KRStockMarketTrendParams{
		TradeDate: "20261103",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KRStockMarketTrend(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKRStockMarketTrendDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.KRStockMarketTrend(context.Background(), &KRStockMarketTrendParams{
		TradeDate: "20261103",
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

func TestKRStockMarketTrendDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","kospi"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.KRStockMarketTrend(context.Background(), &KRStockMarketTrendParams{
		TradeDate: "20261103",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestKRStockMarketTrendParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params KRStockMarketTrendParams
		want   string
	}{
		{
			name: "every parameter",
			params: KRStockMarketTrendParams{
				TradeDate: "20261103",
				StartDate: "20260101",
				EndDate:   "20261103",
			},
			want: `{"trade_date":"20261103","start_date":"20260101","end_date":"20261103"}`,
		},
		{
			name:   "no parameter",
			params: KRStockMarketTrendParams{},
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
