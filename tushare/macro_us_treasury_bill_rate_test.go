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

func TestUSTreasuryBillRate(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","w4_bd","w4_ce","w8_bd","w8_ce","w13_bd","w13_ce","w26_bd","w26_ce","w52_bd","w52_ce"],"items":[["20200327",0.01,0.01,0.03,0.03,0.03,0.03,0.02,0.02,0.11,0.11],["20200326",0.01,0.01,0.01,0.01,-0.05,-0.05,0.04,0.04,0.13,0.13]]}}`))
	})

	items, err := api.USTreasuryBillRate(context.Background(), &USTreasuryBillRateParams{
		Date: "20200327",
		Fields: []string{
			USTreasuryBillRateFieldDate,
			USTreasuryBillRateFieldW4Bd,
			USTreasuryBillRateFieldW4Ce,
			USTreasuryBillRateFieldW8Bd,
			USTreasuryBillRateFieldW8Ce,
			USTreasuryBillRateFieldW13Bd,
			USTreasuryBillRateFieldW13Ce,
			USTreasuryBillRateFieldW26Bd,
			USTreasuryBillRateFieldW26Ce,
			USTreasuryBillRateFieldW52Bd,
			USTreasuryBillRateFieldW52Ce,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "us_tbr" {
		t.Fatalf("expected api_name %q, got %v", "us_tbr", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "date,w4_bd,w4_ce,w8_bd,w8_ce,w13_bd,w13_ce,w26_bd,w26_ce,w52_bd,w52_ce" {
		t.Fatalf("expected fields %q, got %v", "date,w4_bd,w4_ce,w8_bd,w8_ce,w13_bd,w13_ce,w26_bd,w26_ce,w52_bd,w52_ce", got)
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
	if first.W4Bd != 0.01 {
		t.Errorf("expected w4_bd %v, got %v", 0.01, first.W4Bd)
	}
	if first.W4Ce != 0.01 {
		t.Errorf("expected w4_ce %v, got %v", 0.01, first.W4Ce)
	}
	if first.W8Bd != 0.03 {
		t.Errorf("expected w8_bd %v, got %v", 0.03, first.W8Bd)
	}
	if first.W8Ce != 0.03 {
		t.Errorf("expected w8_ce %v, got %v", 0.03, first.W8Ce)
	}
	if first.W13Bd != 0.03 {
		t.Errorf("expected w13_bd %v, got %v", 0.03, first.W13Bd)
	}
	if first.W13Ce != 0.03 {
		t.Errorf("expected w13_ce %v, got %v", 0.03, first.W13Ce)
	}
	if first.W26Bd != 0.02 {
		t.Errorf("expected w26_bd %v, got %v", 0.02, first.W26Bd)
	}
	if first.W26Ce != 0.02 {
		t.Errorf("expected w26_ce %v, got %v", 0.02, first.W26Ce)
	}
	if first.W52Bd != 0.11 {
		t.Errorf("expected w52_bd %v, got %v", 0.11, first.W52Bd)
	}
	if first.W52Ce != 0.11 {
		t.Errorf("expected w52_ce %v, got %v", 0.11, first.W52Ce)
	}

	second := items[1]
	if second.Date != "20200326" {
		t.Errorf("expected date %q, got %q", "20200326", second.Date)
	}
	if second.W4Bd != 0.01 {
		t.Errorf("expected w4_bd %v, got %v", 0.01, second.W4Bd)
	}
	if second.W4Ce != 0.01 {
		t.Errorf("expected w4_ce %v, got %v", 0.01, second.W4Ce)
	}
	if second.W8Bd != 0.01 {
		t.Errorf("expected w8_bd %v, got %v", 0.01, second.W8Bd)
	}
	if second.W8Ce != 0.01 {
		t.Errorf("expected w8_ce %v, got %v", 0.01, second.W8Ce)
	}
	if second.W13Bd != -0.05 {
		t.Errorf("expected w13_bd %v, got %v", -0.05, second.W13Bd)
	}
	if second.W13Ce != -0.05 {
		t.Errorf("expected w13_ce %v, got %v", -0.05, second.W13Ce)
	}
	if second.W26Bd != 0.04 {
		t.Errorf("expected w26_bd %v, got %v", 0.04, second.W26Bd)
	}
	if second.W26Ce != 0.04 {
		t.Errorf("expected w26_ce %v, got %v", 0.04, second.W26Ce)
	}
	if second.W52Bd != 0.13 {
		t.Errorf("expected w52_bd %v, got %v", 0.13, second.W52Bd)
	}
	if second.W52Ce != 0.13 {
		t.Errorf("expected w52_ce %v, got %v", 0.13, second.W52Ce)
	}
}

func TestUSTreasuryBillRateAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","w4_bd","w4_ce","w8_bd","w8_ce","w13_bd","w13_ce","w17_bd","w17_ce","w26_bd","w26_ce","w52_bd","w52_ce"],"items":[["date",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5]]}}`))
	})

	items, err := api.USTreasuryBillRate(context.Background(), &USTreasuryBillRateParams{
		Date:   "20200327",
		Fields: UsTreasuryBillRateFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "date,w4_bd,w4_ce,w8_bd,w8_ce,w13_bd,w13_ce,w17_bd,w17_ce,w26_bd,w26_ce,w52_bd,w52_ce"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &USTreasuryBillRateItem{
		Date:  "date",
		W4Bd:  2.5,
		W4Ce:  3.5,
		W8Bd:  4.5,
		W8Ce:  5.5,
		W13Bd: 6.5,
		W13Ce: 7.5,
		W17Bd: 8.5,
		W17Ce: 9.5,
		W26Bd: 10.5,
		W26Ce: 11.5,
		W52Bd: 12.5,
		W52Ce: 13.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestUSTreasuryBillRateAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.USTreasuryBillRate(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestUSTreasuryBillRateWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.USTreasuryBillRate(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestUSTreasuryBillRateAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.USTreasuryBillRate(context.Background(), &USTreasuryBillRateParams{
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

func TestUSTreasuryBillRateInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *USTreasuryBillRateParams
	}{
		{"date with dashes", &USTreasuryBillRateParams{Date: "2018-05-02"}},
		{"date out of the calendar", &USTreasuryBillRateParams{Date: "20180532"}},
		{"start_date with dashes", &USTreasuryBillRateParams{Date: "20200327", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &USTreasuryBillRateParams{Date: "20200327", StartDate: "20180532"}},
		{"end_date with dashes", &USTreasuryBillRateParams{Date: "20200327", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &USTreasuryBillRateParams{Date: "20200327", EndDate: "20180532"}},
		{"unknown field", &USTreasuryBillRateParams{Date: "20200327", Fields: []string{USTreasuryBillRateFieldDate, "gross_margin"}}},
		{"empty field", &USTreasuryBillRateParams{Date: "20200327", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USTreasuryBillRate(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSTreasuryBillRateInvalidRequestOption(t *testing.T) {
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

	params := &USTreasuryBillRateParams{
		Date: "20200327",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USTreasuryBillRate(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSTreasuryBillRateDoesNotPaginate(t *testing.T) {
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

	if _, err := api.USTreasuryBillRate(context.Background(), &USTreasuryBillRateParams{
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

func TestUSTreasuryBillRateDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","w4_bd"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.USTreasuryBillRate(context.Background(), &USTreasuryBillRateParams{
		Date: "20200327",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestUSTreasuryBillRateParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params USTreasuryBillRateParams
		want   string
	}{
		{
			name: "every parameter",
			params: USTreasuryBillRateParams{
				Date:      "20200327",
				StartDate: "20200101",
				EndDate:   "20200327",
			},
			want: `{"date":"20200327","start_date":"20200101","end_date":"20200327"}`,
		},
		{
			name:   "no parameter",
			params: USTreasuryBillRateParams{},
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
