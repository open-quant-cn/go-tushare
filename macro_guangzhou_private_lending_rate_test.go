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

func TestGuangzhouPrivateLendingRate(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","d10_rate","m1_rate","m3_rate","m6_rate","m12_rate","long_rate"],"items":[["20180327",12.0,19.2,19.2,12.77,14.4,12.0],["20180404",12.0,19.2,19.2,13.27,14.4,12.0]]}}`))
	})

	items, err := api.GuangzhouPrivateLendingRate(context.Background(), &GuangzhouPrivateLendingRateParams{
		Date: "20180327",
		Fields: []string{
			GuangzhouPrivateLendingRateFieldDate,
			GuangzhouPrivateLendingRateFieldD10Rate,
			GuangzhouPrivateLendingRateFieldM1Rate,
			GuangzhouPrivateLendingRateFieldM3Rate,
			GuangzhouPrivateLendingRateFieldM6Rate,
			GuangzhouPrivateLendingRateFieldM12Rate,
			GuangzhouPrivateLendingRateFieldLongRate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "gz_index" {
		t.Fatalf("expected api_name %q, got %v", "gz_index", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "date,d10_rate,m1_rate,m3_rate,m6_rate,m12_rate,long_rate" {
		t.Fatalf("expected fields %q, got %v", "date,d10_rate,m1_rate,m3_rate,m6_rate,m12_rate,long_rate", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["date"]; got != "20180327" {
		t.Fatalf("expected date %q, got %v", "20180327", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Date != "20180327" {
		t.Errorf("expected date %q, got %q", "20180327", first.Date)
	}
	if first.D10Rate != 12.0 {
		t.Errorf("expected d10_rate %v, got %v", 12.0, first.D10Rate)
	}
	if first.M1Rate != 19.2 {
		t.Errorf("expected m1_rate %v, got %v", 19.2, first.M1Rate)
	}
	if first.M3Rate != 19.2 {
		t.Errorf("expected m3_rate %v, got %v", 19.2, first.M3Rate)
	}
	if first.M6Rate != 12.77 {
		t.Errorf("expected m6_rate %v, got %v", 12.77, first.M6Rate)
	}
	if first.M12Rate != 14.4 {
		t.Errorf("expected m12_rate %v, got %v", 14.4, first.M12Rate)
	}
	if first.LongRate != 12.0 {
		t.Errorf("expected long_rate %v, got %v", 12.0, first.LongRate)
	}

	second := items[1]
	if second.Date != "20180404" {
		t.Errorf("expected date %q, got %q", "20180404", second.Date)
	}
	if second.D10Rate != 12.0 {
		t.Errorf("expected d10_rate %v, got %v", 12.0, second.D10Rate)
	}
	if second.M1Rate != 19.2 {
		t.Errorf("expected m1_rate %v, got %v", 19.2, second.M1Rate)
	}
	if second.M3Rate != 19.2 {
		t.Errorf("expected m3_rate %v, got %v", 19.2, second.M3Rate)
	}
	if second.M6Rate != 13.27 {
		t.Errorf("expected m6_rate %v, got %v", 13.27, second.M6Rate)
	}
	if second.M12Rate != 14.4 {
		t.Errorf("expected m12_rate %v, got %v", 14.4, second.M12Rate)
	}
	if second.LongRate != 12.0 {
		t.Errorf("expected long_rate %v, got %v", 12.0, second.LongRate)
	}
}

func TestGuangzhouPrivateLendingRateAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","d10_rate","m1_rate","m3_rate","m6_rate","m12_rate","long_rate"],"items":[["date",2.5,3.5,4.5,5.5,6.5,7.5]]}}`))
	})

	items, err := api.GuangzhouPrivateLendingRate(context.Background(), &GuangzhouPrivateLendingRateParams{
		Date:   "20180327",
		Fields: guangzhouPrivateLendingRateFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "date,d10_rate,m1_rate,m3_rate,m6_rate,m12_rate,long_rate"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &GuangzhouPrivateLendingRateItem{
		Date:     "date",
		D10Rate:  2.5,
		M1Rate:   3.5,
		M3Rate:   4.5,
		M6Rate:   5.5,
		M12Rate:  6.5,
		LongRate: 7.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestGuangzhouPrivateLendingRateAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.GuangzhouPrivateLendingRate(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestGuangzhouPrivateLendingRateWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.GuangzhouPrivateLendingRate(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestGuangzhouPrivateLendingRateAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.GuangzhouPrivateLendingRate(context.Background(), &GuangzhouPrivateLendingRateParams{
		Date:      "20180327",
		StartDate: "20180301",
		EndDate:   "20180430",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"date":       "20180327",
		"start_date": "20180301",
		"end_date":   "20180430",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestGuangzhouPrivateLendingRateInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *GuangzhouPrivateLendingRateParams
	}{
		{"date with dashes", &GuangzhouPrivateLendingRateParams{Date: "2018-05-02"}},
		{"date out of the calendar", &GuangzhouPrivateLendingRateParams{Date: "20180532"}},
		{"start_date with dashes", &GuangzhouPrivateLendingRateParams{Date: "20180327", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &GuangzhouPrivateLendingRateParams{Date: "20180327", StartDate: "20180532"}},
		{"end_date with dashes", &GuangzhouPrivateLendingRateParams{Date: "20180327", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &GuangzhouPrivateLendingRateParams{Date: "20180327", EndDate: "20180532"}},
		{"unknown field", &GuangzhouPrivateLendingRateParams{Date: "20180327", Fields: []string{GuangzhouPrivateLendingRateFieldDate, "gross_margin"}}},
		{"empty field", &GuangzhouPrivateLendingRateParams{Date: "20180327", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.GuangzhouPrivateLendingRate(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestGuangzhouPrivateLendingRateInvalidRequestOption(t *testing.T) {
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

	params := &GuangzhouPrivateLendingRateParams{
		Date: "20180327",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.GuangzhouPrivateLendingRate(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestGuangzhouPrivateLendingRateDoesNotPaginate(t *testing.T) {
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

	if _, err := api.GuangzhouPrivateLendingRate(context.Background(), &GuangzhouPrivateLendingRateParams{
		Date: "20180327",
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

func TestGuangzhouPrivateLendingRateDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","d10_rate"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.GuangzhouPrivateLendingRate(context.Background(), &GuangzhouPrivateLendingRateParams{
		Date: "20180327",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestGuangzhouPrivateLendingRateParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params GuangzhouPrivateLendingRateParams
		want   string
	}{
		{
			name: "every parameter",
			params: GuangzhouPrivateLendingRateParams{
				Date:      "20180327",
				StartDate: "20180301",
				EndDate:   "20180430",
			},
			want: `{"date":"20180327","start_date":"20180301","end_date":"20180430"}`,
		},
		{
			name:   "no parameter",
			params: GuangzhouPrivateLendingRateParams{},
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
