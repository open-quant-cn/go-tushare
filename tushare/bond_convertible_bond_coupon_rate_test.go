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

func TestConvertibleBondCouponRate(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","rate_freq","rate_start_date","rate_end_date","coupon_rate"],"items":[["123046.SZ",1,"20200319","20210318",0.5],["123046.SZ",1,"20210319","20220318",0.7]]}}`))
	})

	items, err := api.ConvertibleBondCouponRate(context.Background(), &ConvertibleBondCouponRateParams{
		TSCode: "123046.SZ",
		Fields: []string{
			ConvertibleBondCouponRateFieldTSCode,
			ConvertibleBondCouponRateFieldRateFreq,
			ConvertibleBondCouponRateFieldRateStartDate,
			ConvertibleBondCouponRateFieldRateEndDate,
			ConvertibleBondCouponRateFieldCouponRate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cb_rate" {
		t.Fatalf("expected api_name %q, got %v", "cb_rate", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,rate_freq,rate_start_date,rate_end_date,coupon_rate" {
		t.Fatalf("expected fields %q, got %v", "ts_code,rate_freq,rate_start_date,rate_end_date,coupon_rate", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "123046.SZ" {
		t.Fatalf("expected ts_code %q, got %v", "123046.SZ", got)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "123046.SZ" {
		t.Errorf("expected ts_code %q, got %q", "123046.SZ", first.TSCode)
	}
	if first.RateFreq != 1 {
		t.Errorf("expected rate_freq %v, got %v", 1, first.RateFreq)
	}
	if first.RateStartDate != "20200319" {
		t.Errorf("expected rate_start_date %q, got %q", "20200319", first.RateStartDate)
	}
	if first.RateEndDate != "20210318" {
		t.Errorf("expected rate_end_date %q, got %q", "20210318", first.RateEndDate)
	}
	if first.CouponRate != 0.5 {
		t.Errorf("expected coupon_rate %v, got %v", 0.5, first.CouponRate)
	}

	second := items[1]
	if second.TSCode != "123046.SZ" {
		t.Errorf("expected ts_code %q, got %q", "123046.SZ", second.TSCode)
	}
	if second.RateFreq != 1 {
		t.Errorf("expected rate_freq %v, got %v", 1, second.RateFreq)
	}
	if second.RateStartDate != "20210319" {
		t.Errorf("expected rate_start_date %q, got %q", "20210319", second.RateStartDate)
	}
	if second.RateEndDate != "20220318" {
		t.Errorf("expected rate_end_date %q, got %q", "20220318", second.RateEndDate)
	}
	if second.CouponRate != 0.7 {
		t.Errorf("expected coupon_rate %v, got %v", 0.7, second.CouponRate)
	}
}

func TestConvertibleBondCouponRateAllFields(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","rate_freq","rate_start_date","rate_end_date","coupon_rate"],"items":[["ts_code",2,"rate_start_date","rate_end_date",5.5]]}}`))
	})

	items, err := api.ConvertibleBondCouponRate(context.Background(), &ConvertibleBondCouponRateParams{
		TSCode: "123046.SZ",
		Fields: ConvertibleBondCouponRateFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,rate_freq,rate_start_date,rate_end_date,coupon_rate"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &ConvertibleBondCouponRateItem{
		TSCode:        "ts_code",
		RateFreq:      2,
		RateStartDate: "rate_start_date",
		RateEndDate:   "rate_end_date",
		CouponRate:    5.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestConvertibleBondCouponRateAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ConvertibleBondCouponRate(context.Background(), &ConvertibleBondCouponRateParams{
		TSCode: "123046.SZ",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestConvertibleBondCouponRateWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ConvertibleBondCouponRate(context.Background(), &ConvertibleBondCouponRateParams{
		TSCode: "123046.SZ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestConvertibleBondCouponRateAllParams(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ConvertibleBondCouponRate(context.Background(), &ConvertibleBondCouponRateParams{
		TSCode: "123046.SZ",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code": "123046.SZ",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestConvertibleBondCouponRateInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *ConvertibleBondCouponRateParams
	}{
		{"no parameter", nil},
		{"missing ts_code", &ConvertibleBondCouponRateParams{}},
		{"ts_code without suffix", &ConvertibleBondCouponRateParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &ConvertibleBondCouponRateParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &ConvertibleBondCouponRateParams{TSCode: "600000.SH, 600036.SH"}},
		{"unknown field", &ConvertibleBondCouponRateParams{TSCode: "123046.SZ", Fields: []string{ConvertibleBondCouponRateFieldTSCode, "gross_margin"}}},
		{"empty field", &ConvertibleBondCouponRateParams{TSCode: "123046.SZ", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondCouponRate(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondCouponRateInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &ConvertibleBondCouponRateParams{
		TSCode: "123046.SZ",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondCouponRate(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondCouponRateDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.ConvertibleBondCouponRate(context.Background(), &ConvertibleBondCouponRateParams{
		TSCode: "123046.SZ",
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

func TestConvertibleBondCouponRateDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","rate_freq"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ConvertibleBondCouponRate(context.Background(), &ConvertibleBondCouponRateParams{
		TSCode: "123046.SZ",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestConvertibleBondCouponRateParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params ConvertibleBondCouponRateParams
		want   string
	}{
		{
			name: "every parameter",
			params: ConvertibleBondCouponRateParams{
				TSCode: "123046.SZ",
			},
			want: `{"ts_code":"123046.SZ"}`,
		},
		{
			name:   "no parameter",
			params: ConvertibleBondCouponRateParams{},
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
