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

func TestUSTreasuryLongTermRate(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","ltc","cmt","e_factor"],"items":[["20200327",1.19,1.09,0.0],["20200326",1.32,1.2,0.0]]}}`))
	})

	items, err := api.USTreasuryLongTermRate(context.Background(), &USTreasuryLongTermRateParams{
		Date: "20200327",
		Fields: []string{
			USTreasuryLongTermRateFieldDate,
			USTreasuryLongTermRateFieldLtc,
			USTreasuryLongTermRateFieldCmt,
			USTreasuryLongTermRateFieldEFactor,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "us_tltr" {
		t.Fatalf("expected api_name %q, got %v", "us_tltr", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "date,ltc,cmt,e_factor" {
		t.Fatalf("expected fields %q, got %v", "date,ltc,cmt,e_factor", got)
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
	if first.Ltc != 1.19 {
		t.Errorf("expected ltc %v, got %v", 1.19, first.Ltc)
	}
	if first.Cmt != 1.09 {
		t.Errorf("expected cmt %v, got %v", 1.09, first.Cmt)
	}
	if first.EFactor != 0.0 {
		t.Errorf("expected e_factor %v, got %v", 0.0, first.EFactor)
	}

	second := items[1]
	if second.Date != "20200326" {
		t.Errorf("expected date %q, got %q", "20200326", second.Date)
	}
	if second.Ltc != 1.32 {
		t.Errorf("expected ltc %v, got %v", 1.32, second.Ltc)
	}
	if second.Cmt != 1.2 {
		t.Errorf("expected cmt %v, got %v", 1.2, second.Cmt)
	}
	if second.EFactor != 0.0 {
		t.Errorf("expected e_factor %v, got %v", 0.0, second.EFactor)
	}
}

func TestUSTreasuryLongTermRateAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","ltc","cmt","e_factor"],"items":[["date",2.5,3.5,4.5]]}}`))
	})

	items, err := api.USTreasuryLongTermRate(context.Background(), &USTreasuryLongTermRateParams{
		Date:   "20200327",
		Fields: UsTreasuryLongTermRateFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "date,ltc,cmt,e_factor"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &USTreasuryLongTermRateItem{
		Date:    "date",
		Ltc:     2.5,
		Cmt:     3.5,
		EFactor: 4.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestUSTreasuryLongTermRateAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.USTreasuryLongTermRate(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestUSTreasuryLongTermRateWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.USTreasuryLongTermRate(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestUSTreasuryLongTermRateAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.USTreasuryLongTermRate(context.Background(), &USTreasuryLongTermRateParams{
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

func TestUSTreasuryLongTermRateInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *USTreasuryLongTermRateParams
	}{
		{"date with dashes", &USTreasuryLongTermRateParams{Date: "2018-05-02"}},
		{"date out of the calendar", &USTreasuryLongTermRateParams{Date: "20180532"}},
		{"start_date with dashes", &USTreasuryLongTermRateParams{Date: "20200327", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &USTreasuryLongTermRateParams{Date: "20200327", StartDate: "20180532"}},
		{"end_date with dashes", &USTreasuryLongTermRateParams{Date: "20200327", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &USTreasuryLongTermRateParams{Date: "20200327", EndDate: "20180532"}},
		{"unknown field", &USTreasuryLongTermRateParams{Date: "20200327", Fields: []string{USTreasuryLongTermRateFieldDate, "gross_margin"}}},
		{"empty field", &USTreasuryLongTermRateParams{Date: "20200327", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USTreasuryLongTermRate(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSTreasuryLongTermRateInvalidRequestOption(t *testing.T) {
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

	params := &USTreasuryLongTermRateParams{
		Date: "20200327",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USTreasuryLongTermRate(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSTreasuryLongTermRateDoesNotPaginate(t *testing.T) {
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

	if _, err := api.USTreasuryLongTermRate(context.Background(), &USTreasuryLongTermRateParams{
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

func TestUSTreasuryLongTermRateDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ltc"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.USTreasuryLongTermRate(context.Background(), &USTreasuryLongTermRateParams{
		Date: "20200327",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestUSTreasuryLongTermRateParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params USTreasuryLongTermRateParams
		want   string
	}{
		{
			name: "every parameter",
			params: USTreasuryLongTermRateParams{
				Date:      "20200327",
				StartDate: "20200101",
				EndDate:   "20200327",
			},
			want: `{"date":"20200327","start_date":"20200101","end_date":"20200327"}`,
		},
		{
			name:   "no parameter",
			params: USTreasuryLongTermRateParams{},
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
