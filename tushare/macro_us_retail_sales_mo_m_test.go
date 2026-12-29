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

func TestUSRetailSalesMoM(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","category","unit","value"],"items":[["20260901","Retail Sales MoM","percent",0.8],["20260901","Retail Sales Ex Gas and Autos MoM","percent",0.2]]}}`))
	})

	items, err := api.USRetailSalesMoM(context.Background(), &USRetailSalesMoMParams{
		TradeDate: "20260901",
		Fields: []string{
			USRetailSalesMoMFieldTradeDate,
			USRetailSalesMoMFieldCategory,
			USRetailSalesMoMFieldUnit,
			USRetailSalesMoMFieldValue,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "us_rs" {
		t.Fatalf("expected api_name %q, got %v", "us_rs", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,category,unit,value" {
		t.Fatalf("expected fields %q, got %v", "trade_date,category,unit,value", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20260901" {
		t.Fatalf("expected trade_date %q, got %v", "20260901", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20260901" {
		t.Errorf("expected trade_date %q, got %q", "20260901", first.TradeDate)
	}
	if first.Category != "Retail Sales MoM" {
		t.Errorf("expected category %q, got %q", "Retail Sales MoM", first.Category)
	}
	if first.Unit != "percent" {
		t.Errorf("expected unit %q, got %q", "percent", first.Unit)
	}
	if first.Value != 0.8 {
		t.Errorf("expected value %v, got %v", 0.8, first.Value)
	}

	second := items[1]
	if second.TradeDate != "20260901" {
		t.Errorf("expected trade_date %q, got %q", "20260901", second.TradeDate)
	}
	if second.Category != "Retail Sales Ex Gas and Autos MoM" {
		t.Errorf("expected category %q, got %q", "Retail Sales Ex Gas and Autos MoM", second.Category)
	}
	if second.Unit != "percent" {
		t.Errorf("expected unit %q, got %q", "percent", second.Unit)
	}
	if second.Value != 0.2 {
		t.Errorf("expected value %v, got %v", 0.2, second.Value)
	}
}

func TestUSRetailSalesMoMAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","category","unit","value"],"items":[["trade_date","category","unit",4.5]]}}`))
	})

	items, err := api.USRetailSalesMoM(context.Background(), &USRetailSalesMoMParams{
		TradeDate: "20260901",
		Fields:    usRetailSalesMoMFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,category,unit,value"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &USRetailSalesMoMItem{
		TradeDate: "trade_date",
		Category:  "category",
		Unit:      "unit",
		Value:     4.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestUSRetailSalesMoMAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.USRetailSalesMoM(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestUSRetailSalesMoMWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.USRetailSalesMoM(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestUSRetailSalesMoMAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.USRetailSalesMoM(context.Background(), &USRetailSalesMoMParams{
		TradeDate: "20260901",
		StartDate: "20260101",
		EndDate:   "20260901",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20260901",
		"start_date": "20260101",
		"end_date":   "20260901",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestUSRetailSalesMoMInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *USRetailSalesMoMParams
	}{
		{"trade_date with dashes", &USRetailSalesMoMParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &USRetailSalesMoMParams{TradeDate: "20180532"}},
		{"start_date with dashes", &USRetailSalesMoMParams{TradeDate: "20260901", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &USRetailSalesMoMParams{TradeDate: "20260901", StartDate: "20180532"}},
		{"end_date with dashes", &USRetailSalesMoMParams{TradeDate: "20260901", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &USRetailSalesMoMParams{TradeDate: "20260901", EndDate: "20180532"}},
		{"unknown field", &USRetailSalesMoMParams{TradeDate: "20260901", Fields: []string{USRetailSalesMoMFieldTradeDate, "gross_margin"}}},
		{"empty field", &USRetailSalesMoMParams{TradeDate: "20260901", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USRetailSalesMoM(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSRetailSalesMoMInvalidRequestOption(t *testing.T) {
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

	params := &USRetailSalesMoMParams{
		TradeDate: "20260901",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USRetailSalesMoM(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSRetailSalesMoMDoesNotPaginate(t *testing.T) {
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

	if _, err := api.USRetailSalesMoM(context.Background(), &USRetailSalesMoMParams{
		TradeDate: "20260901",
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

func TestUSRetailSalesMoMDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","value"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.USRetailSalesMoM(context.Background(), &USRetailSalesMoMParams{
		TradeDate: "20260901",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestUSRetailSalesMoMParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params USRetailSalesMoMParams
		want   string
	}{
		{
			name: "every parameter",
			params: USRetailSalesMoMParams{
				TradeDate: "20260901",
				StartDate: "20260101",
				EndDate:   "20260901",
			},
			want: `{"trade_date":"20260901","start_date":"20260101","end_date":"20260901"}`,
		},
		{
			name:   "no parameter",
			params: USRetailSalesMoMParams{},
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
