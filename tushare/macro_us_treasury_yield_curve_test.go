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

func TestUSTreasuryYieldCurve(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","m1","m2","m3","m6","y1","y2","y3","y5","y7","y10","y20","y30"],"items":[["20200327",0.01,0.03,0.03,0.02,0.11,0.25,0.3,0.41,0.6,0.72,1.09,1.29],["20200326",0.01,0.01,0.0,0.04,0.13,0.3,0.36,0.51,0.72,0.83,1.2,1.42]]}}`))
	})

	items, err := api.USTreasuryYieldCurve(context.Background(), &USTreasuryYieldCurveParams{
		Date: "20200327",
		Fields: []string{
			USTreasuryYieldCurveFieldDate,
			USTreasuryYieldCurveFieldM1,
			USTreasuryYieldCurveFieldM2,
			USTreasuryYieldCurveFieldM3,
			USTreasuryYieldCurveFieldM6,
			USTreasuryYieldCurveFieldY1,
			USTreasuryYieldCurveFieldY2,
			USTreasuryYieldCurveFieldY3,
			USTreasuryYieldCurveFieldY5,
			USTreasuryYieldCurveFieldY7,
			USTreasuryYieldCurveFieldY10,
			USTreasuryYieldCurveFieldY20,
			USTreasuryYieldCurveFieldY30,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "us_tycr" {
		t.Fatalf("expected api_name %q, got %v", "us_tycr", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "date,m1,m2,m3,m6,y1,y2,y3,y5,y7,y10,y20,y30" {
		t.Fatalf("expected fields %q, got %v", "date,m1,m2,m3,m6,y1,y2,y3,y5,y7,y10,y20,y30", got)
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
	if first.M1 != 0.01 {
		t.Errorf("expected m1 %v, got %v", 0.01, first.M1)
	}
	if first.M2 != 0.03 {
		t.Errorf("expected m2 %v, got %v", 0.03, first.M2)
	}
	if first.M3 != 0.03 {
		t.Errorf("expected m3 %v, got %v", 0.03, first.M3)
	}
	if first.M6 != 0.02 {
		t.Errorf("expected m6 %v, got %v", 0.02, first.M6)
	}
	if first.Y1 != 0.11 {
		t.Errorf("expected y1 %v, got %v", 0.11, first.Y1)
	}
	if first.Y2 != 0.25 {
		t.Errorf("expected y2 %v, got %v", 0.25, first.Y2)
	}
	if first.Y3 != 0.3 {
		t.Errorf("expected y3 %v, got %v", 0.3, first.Y3)
	}
	if first.Y5 != 0.41 {
		t.Errorf("expected y5 %v, got %v", 0.41, first.Y5)
	}
	if first.Y7 != 0.6 {
		t.Errorf("expected y7 %v, got %v", 0.6, first.Y7)
	}
	if first.Y10 != 0.72 {
		t.Errorf("expected y10 %v, got %v", 0.72, first.Y10)
	}
	if first.Y20 != 1.09 {
		t.Errorf("expected y20 %v, got %v", 1.09, first.Y20)
	}
	if first.Y30 != 1.29 {
		t.Errorf("expected y30 %v, got %v", 1.29, first.Y30)
	}

	second := items[1]
	if second.Date != "20200326" {
		t.Errorf("expected date %q, got %q", "20200326", second.Date)
	}
	if second.M1 != 0.01 {
		t.Errorf("expected m1 %v, got %v", 0.01, second.M1)
	}
	if second.M2 != 0.01 {
		t.Errorf("expected m2 %v, got %v", 0.01, second.M2)
	}
	if second.M3 != 0.0 {
		t.Errorf("expected m3 %v, got %v", 0.0, second.M3)
	}
	if second.M6 != 0.04 {
		t.Errorf("expected m6 %v, got %v", 0.04, second.M6)
	}
	if second.Y1 != 0.13 {
		t.Errorf("expected y1 %v, got %v", 0.13, second.Y1)
	}
	if second.Y2 != 0.3 {
		t.Errorf("expected y2 %v, got %v", 0.3, second.Y2)
	}
	if second.Y3 != 0.36 {
		t.Errorf("expected y3 %v, got %v", 0.36, second.Y3)
	}
	if second.Y5 != 0.51 {
		t.Errorf("expected y5 %v, got %v", 0.51, second.Y5)
	}
	if second.Y7 != 0.72 {
		t.Errorf("expected y7 %v, got %v", 0.72, second.Y7)
	}
	if second.Y10 != 0.83 {
		t.Errorf("expected y10 %v, got %v", 0.83, second.Y10)
	}
	if second.Y20 != 1.2 {
		t.Errorf("expected y20 %v, got %v", 1.2, second.Y20)
	}
	if second.Y30 != 1.42 {
		t.Errorf("expected y30 %v, got %v", 1.42, second.Y30)
	}
}

func TestUSTreasuryYieldCurveAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","m1","m2","m3","m4","m6","y1","y2","y3","y5","y7","y10","y20","y30"],"items":[["date",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5]]}}`))
	})

	items, err := api.USTreasuryYieldCurve(context.Background(), &USTreasuryYieldCurveParams{
		Date:   "20200327",
		Fields: usTreasuryYieldCurveFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "date,m1,m2,m3,m4,m6,y1,y2,y3,y5,y7,y10,y20,y30"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &USTreasuryYieldCurveItem{
		Date: "date",
		M1:   2.5,
		M2:   3.5,
		M3:   4.5,
		M4:   5.5,
		M6:   6.5,
		Y1:   7.5,
		Y2:   8.5,
		Y3:   9.5,
		Y5:   10.5,
		Y7:   11.5,
		Y10:  12.5,
		Y20:  13.5,
		Y30:  14.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestUSTreasuryYieldCurveAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.USTreasuryYieldCurve(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestUSTreasuryYieldCurveWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.USTreasuryYieldCurve(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestUSTreasuryYieldCurveAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.USTreasuryYieldCurve(context.Background(), &USTreasuryYieldCurveParams{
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

func TestUSTreasuryYieldCurveInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *USTreasuryYieldCurveParams
	}{
		{"date with dashes", &USTreasuryYieldCurveParams{Date: "2018-05-02"}},
		{"date out of the calendar", &USTreasuryYieldCurveParams{Date: "20180532"}},
		{"start_date with dashes", &USTreasuryYieldCurveParams{Date: "20200327", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &USTreasuryYieldCurveParams{Date: "20200327", StartDate: "20180532"}},
		{"end_date with dashes", &USTreasuryYieldCurveParams{Date: "20200327", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &USTreasuryYieldCurveParams{Date: "20200327", EndDate: "20180532"}},
		{"unknown field", &USTreasuryYieldCurveParams{Date: "20200327", Fields: []string{USTreasuryYieldCurveFieldDate, "gross_margin"}}},
		{"empty field", &USTreasuryYieldCurveParams{Date: "20200327", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USTreasuryYieldCurve(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSTreasuryYieldCurveInvalidRequestOption(t *testing.T) {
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

	params := &USTreasuryYieldCurveParams{
		Date: "20200327",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USTreasuryYieldCurve(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSTreasuryYieldCurveDoesNotPaginate(t *testing.T) {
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

	if _, err := api.USTreasuryYieldCurve(context.Background(), &USTreasuryYieldCurveParams{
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

func TestUSTreasuryYieldCurveDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","m1"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.USTreasuryYieldCurve(context.Background(), &USTreasuryYieldCurveParams{
		Date: "20200327",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestUSTreasuryYieldCurveParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params USTreasuryYieldCurveParams
		want   string
	}{
		{
			name: "every parameter",
			params: USTreasuryYieldCurveParams{
				Date:      "20200327",
				StartDate: "20200101",
				EndDate:   "20200327",
			},
			want: `{"date":"20200327","start_date":"20200101","end_date":"20200327"}`,
		},
		{
			name:   "no parameter",
			params: USTreasuryYieldCurveParams{},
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
