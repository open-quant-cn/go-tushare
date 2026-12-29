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

func TestIndexMonthlyWeight(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["index_code","con_code","trade_date","weight"],"items":[["399300.SZ","000001.SZ","20180903",0.8656],["399300.SZ","000002.SZ","20180903",1.133]]}}`))
	})

	items, err := api.MonthlyWeight(context.Background(), &IndexMonthlyWeightParams{
		IndexCode: "399300.SZ",
		Fields: []string{
			IndexMonthlyWeightFieldIndexCode,
			IndexMonthlyWeightFieldConCode,
			IndexMonthlyWeightFieldTradeDate,
			IndexMonthlyWeightFieldWeight,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "index_weight" {
		t.Fatalf("expected api_name %q, got %v", "index_weight", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "index_code,con_code,trade_date,weight" {
		t.Fatalf("expected fields %q, got %v", "index_code,con_code,trade_date,weight", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["index_code"]; got != "399300.SZ" {
		t.Fatalf("expected index_code %q, got %v", "399300.SZ", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.IndexCode != "399300.SZ" {
		t.Errorf("expected index_code %q, got %q", "399300.SZ", first.IndexCode)
	}
	if first.ConCode != "000001.SZ" {
		t.Errorf("expected con_code %q, got %q", "000001.SZ", first.ConCode)
	}
	if first.TradeDate != "20180903" {
		t.Errorf("expected trade_date %q, got %q", "20180903", first.TradeDate)
	}
	if first.Weight != 0.8656 {
		t.Errorf("expected weight %v, got %v", 0.8656, first.Weight)
	}

	second := items[1]
	if second.IndexCode != "399300.SZ" {
		t.Errorf("expected index_code %q, got %q", "399300.SZ", second.IndexCode)
	}
	if second.ConCode != "000002.SZ" {
		t.Errorf("expected con_code %q, got %q", "000002.SZ", second.ConCode)
	}
	if second.TradeDate != "20180903" {
		t.Errorf("expected trade_date %q, got %q", "20180903", second.TradeDate)
	}
	if second.Weight != 1.133 {
		t.Errorf("expected weight %v, got %v", 1.133, second.Weight)
	}
}

func TestIndexMonthlyWeightAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["index_code","con_code","trade_date","weight"],"items":[["index_code","con_code","trade_date",4.5]]}}`))
	})

	items, err := api.MonthlyWeight(context.Background(), &IndexMonthlyWeightParams{
		IndexCode: "399300.SZ",
		Fields:    indexMonthlyWeightFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "index_code,con_code,trade_date,weight"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &IndexMonthlyWeightItem{
		IndexCode: "index_code",
		ConCode:   "con_code",
		TradeDate: "trade_date",
		Weight:    4.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestIndexMonthlyWeightAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.MonthlyWeight(context.Background(), &IndexMonthlyWeightParams{
		IndexCode: "399300.SZ",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexMonthlyWeightWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.MonthlyWeight(context.Background(), &IndexMonthlyWeightParams{
		IndexCode: "399300.SZ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexMonthlyWeightAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.MonthlyWeight(context.Background(), &IndexMonthlyWeightParams{
		IndexCode: "399300.SZ",
		TradeDate: "20180930",
		StartDate: "20180901",
		EndDate:   "20180930",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"index_code": "399300.SZ",
		"trade_date": "20180930",
		"start_date": "20180901",
		"end_date":   "20180930",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexMonthlyWeightInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexMonthlyWeightParams
	}{
		{"no parameter", nil},
		{"trade_date with dashes", &IndexMonthlyWeightParams{IndexCode: "399300.SZ", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &IndexMonthlyWeightParams{IndexCode: "399300.SZ", TradeDate: "20180532"}},
		{"start_date with dashes", &IndexMonthlyWeightParams{IndexCode: "399300.SZ", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &IndexMonthlyWeightParams{IndexCode: "399300.SZ", StartDate: "20180532"}},
		{"end_date with dashes", &IndexMonthlyWeightParams{IndexCode: "399300.SZ", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &IndexMonthlyWeightParams{IndexCode: "399300.SZ", EndDate: "20180532"}},
		{"unknown field", &IndexMonthlyWeightParams{IndexCode: "399300.SZ", Fields: []string{IndexMonthlyWeightFieldIndexCode, "gross_margin"}}},
		{"empty field", &IndexMonthlyWeightParams{IndexCode: "399300.SZ", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.MonthlyWeight(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexMonthlyWeightInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &IndexMonthlyWeightParams{
		IndexCode: "399300.SZ",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.MonthlyWeight(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexMonthlyWeightDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.MonthlyWeight(context.Background(), &IndexMonthlyWeightParams{
		IndexCode: "399300.SZ",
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

func TestIndexMonthlyWeightDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","weight"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.MonthlyWeight(context.Background(), &IndexMonthlyWeightParams{
		IndexCode: "399300.SZ",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexMonthlyWeightParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexMonthlyWeightParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexMonthlyWeightParams{
				IndexCode: "399300.SZ",
				TradeDate: "20180930",
				StartDate: "20180901",
				EndDate:   "20180930",
			},
			want: `{"index_code":"399300.SZ","trade_date":"20180930","start_date":"20180901","end_date":"20180930"}`,
		},
		{
			name:   "no parameter",
			params: IndexMonthlyWeightParams{},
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
