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

func TestCNYCentralParityRate(t *testing.T) {
	var body map[string]any

	api := newForexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","mid_rate"],"items":[["20261110","CNYUSD",671.67],["20261109","CNYUSD",671.88]]}}`))
	})

	items, err := api.CNYCentralParityRate(context.Background(), &CNYCentralParityRateParams{
		TSCode: "CNYUSD",
		Fields: []string{
			CNYCentralParityRateFieldTradeDate,
			CNYCentralParityRateFieldTSCode,
			CNYCentralParityRateFieldMidRate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fx_midrate" {
		t.Fatalf("expected api_name %q, got %v", "fx_midrate", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,mid_rate" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,mid_rate", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "CNYUSD" {
		t.Fatalf("expected ts_code %q, got %v", "CNYUSD", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20261110" {
		t.Errorf("expected trade_date %q, got %q", "20261110", first.TradeDate)
	}
	if first.TSCode != "CNYUSD" {
		t.Errorf("expected ts_code %q, got %q", "CNYUSD", first.TSCode)
	}
	if first.MidRate != 671.67 {
		t.Errorf("expected mid_rate %v, got %v", 671.67, first.MidRate)
	}

	second := items[1]
	if second.TradeDate != "20261109" {
		t.Errorf("expected trade_date %q, got %q", "20261109", second.TradeDate)
	}
	if second.TSCode != "CNYUSD" {
		t.Errorf("expected ts_code %q, got %q", "CNYUSD", second.TSCode)
	}
	if second.MidRate != 671.88 {
		t.Errorf("expected mid_rate %v, got %v", 671.88, second.MidRate)
	}
}

func TestCNYCentralParityRateAllFields(t *testing.T) {
	var body map[string]any

	api := newForexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","mid_rate"],"items":[["trade_date","ts_code",3.5]]}}`))
	})

	items, err := api.CNYCentralParityRate(context.Background(), &CNYCentralParityRateParams{
		TSCode: "CNYUSD",
		Fields: CnyCentralParityRateFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,mid_rate"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &CNYCentralParityRateItem{
		TradeDate: "trade_date",
		TSCode:    "ts_code",
		MidRate:   3.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestCNYCentralParityRateAPIError(t *testing.T) {
	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.CNYCentralParityRate(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestCNYCentralParityRateWithoutData(t *testing.T) {
	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.CNYCentralParityRate(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestCNYCentralParityRateAllParams(t *testing.T) {
	var body map[string]any

	api := newForexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.CNYCentralParityRate(context.Background(), &CNYCentralParityRateParams{
		TradeDate: "20261110",
		TSCode:    "CNYUSD",
		StartDate: "20260101",
		EndDate:   "20261110",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20261110",
		"ts_code":    "CNYUSD",
		"start_date": "20260101",
		"end_date":   "20261110",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestCNYCentralParityRateInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *CNYCentralParityRateParams
	}{
		{"trade_date with dashes", &CNYCentralParityRateParams{TSCode: "CNYUSD", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &CNYCentralParityRateParams{TSCode: "CNYUSD", TradeDate: "20180532"}},
		{"start_date with dashes", &CNYCentralParityRateParams{TSCode: "CNYUSD", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &CNYCentralParityRateParams{TSCode: "CNYUSD", StartDate: "20180532"}},
		{"end_date with dashes", &CNYCentralParityRateParams{TSCode: "CNYUSD", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &CNYCentralParityRateParams{TSCode: "CNYUSD", EndDate: "20180532"}},
		{"unknown field", &CNYCentralParityRateParams{TSCode: "CNYUSD", Fields: []string{CNYCentralParityRateFieldTradeDate, "gross_margin"}}},
		{"empty field", &CNYCentralParityRateParams{TSCode: "CNYUSD", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNYCentralParityRate(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNYCentralParityRateInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &CNYCentralParityRateParams{
		TSCode: "CNYUSD",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNYCentralParityRate(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNYCentralParityRateDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newForexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.CNYCentralParityRate(context.Background(), &CNYCentralParityRateParams{
		TSCode: "CNYUSD",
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

func TestCNYCentralParityRateDecodeError(t *testing.T) {
	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","mid_rate"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.CNYCentralParityRate(context.Background(), &CNYCentralParityRateParams{
		TSCode: "CNYUSD",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestCNYCentralParityRateParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params CNYCentralParityRateParams
		want   string
	}{
		{
			name: "every parameter",
			params: CNYCentralParityRateParams{
				TradeDate: "20261110",
				TSCode:    "CNYUSD",
				StartDate: "20260101",
				EndDate:   "20261110",
			},
			want: `{"trade_date":"20261110","ts_code":"CNYUSD","start_date":"20260101","end_date":"20261110"}`,
		},
		{
			name:   "no parameter",
			params: CNYCentralParityRateParams{},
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
