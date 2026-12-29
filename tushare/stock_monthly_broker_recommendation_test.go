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

func TestStockMonthlyBrokerRecommendation(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","broker","ts_code","name"],"items":[["202106","东兴证券","000066.SZ","中国长城"],["202106","东兴证券","000708.SZ","中信特钢"]]}}`))
	})

	items, err := api.MonthlyBrokerRecommendation(context.Background(), &StockMonthlyBrokerRecommendationParams{
		Month: "202106",
		Fields: []string{
			StockMonthlyBrokerRecommendationFieldMonth,
			StockMonthlyBrokerRecommendationFieldBroker,
			StockMonthlyBrokerRecommendationFieldTSCode,
			StockMonthlyBrokerRecommendationFieldName,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "broker_recommend" {
		t.Fatalf("expected api_name %q, got %v", "broker_recommend", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "month,broker,ts_code,name" {
		t.Fatalf("expected fields %q, got %v", "month,broker,ts_code,name", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["month"]; got != "202106" {
		t.Fatalf("expected month %q, got %v", "202106", got)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Month != "202106" {
		t.Errorf("expected month %q, got %q", "202106", first.Month)
	}
	if first.Broker != "东兴证券" {
		t.Errorf("expected broker %q, got %q", "东兴证券", first.Broker)
	}
	if first.TSCode != "000066.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000066.SZ", first.TSCode)
	}
	if first.Name != "中国长城" {
		t.Errorf("expected name %q, got %q", "中国长城", first.Name)
	}

	second := items[1]
	if second.Month != "202106" {
		t.Errorf("expected month %q, got %q", "202106", second.Month)
	}
	if second.Broker != "东兴证券" {
		t.Errorf("expected broker %q, got %q", "东兴证券", second.Broker)
	}
	if second.TSCode != "000708.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000708.SZ", second.TSCode)
	}
	if second.Name != "中信特钢" {
		t.Errorf("expected name %q, got %q", "中信特钢", second.Name)
	}
}

func TestStockMonthlyBrokerRecommendationAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","broker","ts_code","name"],"items":[["month","broker","ts_code","name"]]}}`))
	})

	items, err := api.MonthlyBrokerRecommendation(context.Background(), &StockMonthlyBrokerRecommendationParams{
		Month:  "202106",
		Fields: stockMonthlyBrokerRecommendationFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "month,broker,ts_code,name"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockMonthlyBrokerRecommendationItem{
		Month:  "month",
		Broker: "broker",
		TSCode: "ts_code",
		Name:   "name",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockMonthlyBrokerRecommendationAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.MonthlyBrokerRecommendation(context.Background(), &StockMonthlyBrokerRecommendationParams{
		Month: "202106",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockMonthlyBrokerRecommendationWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.MonthlyBrokerRecommendation(context.Background(), &StockMonthlyBrokerRecommendationParams{
		Month: "202106",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockMonthlyBrokerRecommendationAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.MonthlyBrokerRecommendation(context.Background(), &StockMonthlyBrokerRecommendationParams{
		Month: "202106",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"month": "202106",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockMonthlyBrokerRecommendationInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockMonthlyBrokerRecommendationParams
	}{
		{"no parameter", nil},
		{"missing month", &StockMonthlyBrokerRecommendationParams{}},
		{"month with a dash", &StockMonthlyBrokerRecommendationParams{Month: "2021-06"}},
		{"month out of the calendar", &StockMonthlyBrokerRecommendationParams{Month: "202113"}},
		{"month with a day", &StockMonthlyBrokerRecommendationParams{Month: "20210601"}},
		{"unknown field", &StockMonthlyBrokerRecommendationParams{Month: "202106", Fields: []string{StockMonthlyBrokerRecommendationFieldMonth, "gross_margin"}}},
		{"empty field", &StockMonthlyBrokerRecommendationParams{Month: "202106", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.MonthlyBrokerRecommendation(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockMonthlyBrokerRecommendationInvalidRequestOption(t *testing.T) {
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

	params := &StockMonthlyBrokerRecommendationParams{
		Month: "202106",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.MonthlyBrokerRecommendation(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockMonthlyBrokerRecommendationDoesNotPaginate(t *testing.T) {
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

	if _, err := api.MonthlyBrokerRecommendation(context.Background(), &StockMonthlyBrokerRecommendationParams{
		Month: "202106",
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

func TestStockMonthlyBrokerRecommendationDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","month"],"items":[["600000.SH",20180502]]}}`))
	})

	items, err := api.MonthlyBrokerRecommendation(context.Background(), &StockMonthlyBrokerRecommendationParams{
		Month: "202106",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockMonthlyBrokerRecommendationParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockMonthlyBrokerRecommendationParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockMonthlyBrokerRecommendationParams{
				Month: "202106",
			},
			want: `{"month":"202106"}`,
		},
		{
			name:   "no parameter",
			params: StockMonthlyBrokerRecommendationParams{},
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
