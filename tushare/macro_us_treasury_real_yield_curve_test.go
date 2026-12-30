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

func TestUSTreasuryRealYieldCurve(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","y5","y7","y10","y20","y30"],"items":[["20200327",-0.13,-0.2,-0.22,-0.12,-0.03],["20200326",-0.21,-0.24,-0.24,-0.14,-0.05]]}}`))
	})

	items, err := api.USTreasuryRealYieldCurve(context.Background(), &USTreasuryRealYieldCurveParams{
		Date: "20200327",
		Fields: []string{
			USTreasuryRealYieldCurveFieldDate,
			USTreasuryRealYieldCurveFieldY5,
			USTreasuryRealYieldCurveFieldY7,
			USTreasuryRealYieldCurveFieldY10,
			USTreasuryRealYieldCurveFieldY20,
			USTreasuryRealYieldCurveFieldY30,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "us_trycr" {
		t.Fatalf("expected api_name %q, got %v", "us_trycr", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "date,y5,y7,y10,y20,y30" {
		t.Fatalf("expected fields %q, got %v", "date,y5,y7,y10,y20,y30", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["date"]; got != "20200327" {
		t.Fatalf("expected date %q, got %v", "20200327", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Date != "20200327" {
		t.Errorf("expected date %q, got %q", "20200327", first.Date)
	}
	if first.Y5 != -0.13 {
		t.Errorf("expected y5 %v, got %v", -0.13, first.Y5)
	}
	if first.Y7 != -0.2 {
		t.Errorf("expected y7 %v, got %v", -0.2, first.Y7)
	}
	if first.Y10 != -0.22 {
		t.Errorf("expected y10 %v, got %v", -0.22, first.Y10)
	}
	if first.Y20 != -0.12 {
		t.Errorf("expected y20 %v, got %v", -0.12, first.Y20)
	}
	if first.Y30 != -0.03 {
		t.Errorf("expected y30 %v, got %v", -0.03, first.Y30)
	}

	second := items[1]
	if second.Date != "20200326" {
		t.Errorf("expected date %q, got %q", "20200326", second.Date)
	}
	if second.Y5 != -0.21 {
		t.Errorf("expected y5 %v, got %v", -0.21, second.Y5)
	}
	if second.Y7 != -0.24 {
		t.Errorf("expected y7 %v, got %v", -0.24, second.Y7)
	}
	if second.Y10 != -0.24 {
		t.Errorf("expected y10 %v, got %v", -0.24, second.Y10)
	}
	if second.Y20 != -0.14 {
		t.Errorf("expected y20 %v, got %v", -0.14, second.Y20)
	}
	if second.Y30 != -0.05 {
		t.Errorf("expected y30 %v, got %v", -0.05, second.Y30)
	}
}

func TestUSTreasuryRealYieldCurveAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","y5","y7","y10","y20","y30"],"items":[["date",2.5,3.5,4.5,5.5,6.5]]}}`))
	})

	items, err := api.USTreasuryRealYieldCurve(context.Background(), &USTreasuryRealYieldCurveParams{
		Date:   "20200327",
		Fields: UsTreasuryRealYieldCurveFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "date,y5,y7,y10,y20,y30"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &USTreasuryRealYieldCurveItem{
		Date: "date",
		Y5:   2.5,
		Y7:   3.5,
		Y10:  4.5,
		Y20:  5.5,
		Y30:  6.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestUSTreasuryRealYieldCurveAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.USTreasuryRealYieldCurve(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestUSTreasuryRealYieldCurveWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.USTreasuryRealYieldCurve(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestUSTreasuryRealYieldCurveAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.USTreasuryRealYieldCurve(context.Background(), &USTreasuryRealYieldCurveParams{
		Date:      "20200327",
		StartDate: "20200101",
		EndDate:   "20200327",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"date":       "20200327",
		"start_date": "20200101",
		"end_date":   "20200327",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestUSTreasuryRealYieldCurveInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *USTreasuryRealYieldCurveParams
	}{
		{"date with dashes", &USTreasuryRealYieldCurveParams{Date: "2018-05-02"}},
		{"date out of the calendar", &USTreasuryRealYieldCurveParams{Date: "20180532"}},
		{"start_date with dashes", &USTreasuryRealYieldCurveParams{Date: "20200327", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &USTreasuryRealYieldCurveParams{Date: "20200327", StartDate: "20180532"}},
		{"end_date with dashes", &USTreasuryRealYieldCurveParams{Date: "20200327", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &USTreasuryRealYieldCurveParams{Date: "20200327", EndDate: "20180532"}},
		{"unknown field", &USTreasuryRealYieldCurveParams{Date: "20200327", Fields: []string{USTreasuryRealYieldCurveFieldDate, "gross_margin"}}},
		{"empty field", &USTreasuryRealYieldCurveParams{Date: "20200327", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USTreasuryRealYieldCurve(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSTreasuryRealYieldCurveInvalidRequestOption(t *testing.T) {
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

	params := &USTreasuryRealYieldCurveParams{
		Date: "20200327",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USTreasuryRealYieldCurve(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSTreasuryRealYieldCurveDoesNotPaginate(t *testing.T) {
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

	if _, err := api.USTreasuryRealYieldCurve(context.Background(), &USTreasuryRealYieldCurveParams{
		Date: "20200327",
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

func TestUSTreasuryRealYieldCurveDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","y5"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.USTreasuryRealYieldCurve(context.Background(), &USTreasuryRealYieldCurveParams{
		Date: "20200327",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestUSTreasuryRealYieldCurveParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params USTreasuryRealYieldCurveParams
		want   string
	}{
		{
			name: "every parameter",
			params: USTreasuryRealYieldCurveParams{
				Date:      "20200327",
				StartDate: "20200101",
				EndDate:   "20200327",
			},
			want: `{"date":"20200327","start_date":"20200101","end_date":"20200327"}`,
		},
		{
			name:   "no parameter",
			params: USTreasuryRealYieldCurveParams{},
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
