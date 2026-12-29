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

func TestHIBOR(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","on","1w","2w","1m","2m","3m","6m"],"items":[["20181130",1.525,1.10125,1.08,1.20286,1.8303,2.03786,2.32821],["20181129",0.76143,0.95643,1.01036,1.12357,1.80493,2.01018,2.31643]]}}`))
	})

	items, err := api.HIBOR(context.Background(), &HIBORParams{
		Date: "20181130",
		Fields: []string{
			HIBORFieldDate,
			HIBORFieldOvernight,
			HIBORFieldOneWeek,
			HIBORFieldTwoWeek,
			HIBORFieldOneMonth,
			HIBORFieldTwoMonth,
			HIBORFieldThreeMonth,
			HIBORFieldSixMonth,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "hibor" {
		t.Fatalf("expected api_name %q, got %v", "hibor", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "date,on,1w,2w,1m,2m,3m,6m" {
		t.Fatalf("expected fields %q, got %v", "date,on,1w,2w,1m,2m,3m,6m", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["date"]; got != "20181130" {
		t.Fatalf("expected date %q, got %v", "20181130", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Date != "20181130" {
		t.Errorf("expected date %q, got %q", "20181130", first.Date)
	}
	if first.Overnight != 1.525 {
		t.Errorf("expected on %v, got %v", 1.525, first.Overnight)
	}
	if first.OneWeek != 1.10125 {
		t.Errorf("expected 1w %v, got %v", 1.10125, first.OneWeek)
	}
	if first.TwoWeek != 1.08 {
		t.Errorf("expected 2w %v, got %v", 1.08, first.TwoWeek)
	}
	if first.OneMonth != 1.20286 {
		t.Errorf("expected 1m %v, got %v", 1.20286, first.OneMonth)
	}
	if first.TwoMonth != 1.8303 {
		t.Errorf("expected 2m %v, got %v", 1.8303, first.TwoMonth)
	}
	if first.ThreeMonth != 2.03786 {
		t.Errorf("expected 3m %v, got %v", 2.03786, first.ThreeMonth)
	}
	if first.SixMonth != 2.32821 {
		t.Errorf("expected 6m %v, got %v", 2.32821, first.SixMonth)
	}

	second := items[1]
	if second.Date != "20181129" {
		t.Errorf("expected date %q, got %q", "20181129", second.Date)
	}
	if second.Overnight != 0.76143 {
		t.Errorf("expected on %v, got %v", 0.76143, second.Overnight)
	}
	if second.OneWeek != 0.95643 {
		t.Errorf("expected 1w %v, got %v", 0.95643, second.OneWeek)
	}
	if second.TwoWeek != 1.01036 {
		t.Errorf("expected 2w %v, got %v", 1.01036, second.TwoWeek)
	}
	if second.OneMonth != 1.12357 {
		t.Errorf("expected 1m %v, got %v", 1.12357, second.OneMonth)
	}
	if second.TwoMonth != 1.80493 {
		t.Errorf("expected 2m %v, got %v", 1.80493, second.TwoMonth)
	}
	if second.ThreeMonth != 2.01018 {
		t.Errorf("expected 3m %v, got %v", 2.01018, second.ThreeMonth)
	}
	if second.SixMonth != 2.31643 {
		t.Errorf("expected 6m %v, got %v", 2.31643, second.SixMonth)
	}
}

func TestHIBORAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","on","1w","2w","1m","2m","3m","6m","12m"],"items":[["date",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5]]}}`))
	})

	items, err := api.HIBOR(context.Background(), &HIBORParams{
		Date:   "20181130",
		Fields: hiborFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "date,on,1w,2w,1m,2m,3m,6m,12m"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &HIBORItem{
		Date:        "date",
		Overnight:   2.5,
		OneWeek:     3.5,
		TwoWeek:     4.5,
		OneMonth:    5.5,
		TwoMonth:    6.5,
		ThreeMonth:  7.5,
		SixMonth:    8.5,
		TwelveMonth: 9.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestHIBORAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.HIBOR(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestHIBORWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.HIBOR(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestHIBORAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.HIBOR(context.Background(), &HIBORParams{
		Date:      "20181130",
		StartDate: "20180101",
		EndDate:   "20181130",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"date":       "20181130",
		"start_date": "20180101",
		"end_date":   "20181130",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestHIBORInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *HIBORParams
	}{
		{"date with dashes", &HIBORParams{Date: "2018-05-02"}},
		{"date out of the calendar", &HIBORParams{Date: "20180532"}},
		{"start_date with dashes", &HIBORParams{Date: "20181130", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &HIBORParams{Date: "20181130", StartDate: "20180532"}},
		{"end_date with dashes", &HIBORParams{Date: "20181130", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &HIBORParams{Date: "20181130", EndDate: "20180532"}},
		{"unknown field", &HIBORParams{Date: "20181130", Fields: []string{HIBORFieldDate, "gross_margin"}}},
		{"empty field", &HIBORParams{Date: "20181130", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HIBOR(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestHIBORInvalidRequestOption(t *testing.T) {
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

	params := &HIBORParams{
		Date: "20181130",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HIBOR(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestHIBORDoesNotPaginate(t *testing.T) {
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

	if _, err := api.HIBOR(context.Background(), &HIBORParams{
		Date: "20181130",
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

func TestHIBORDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","on"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.HIBOR(context.Background(), &HIBORParams{
		Date: "20181130",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestHIBORParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params HIBORParams
		want   string
	}{
		{
			name: "every parameter",
			params: HIBORParams{
				Date:      "20181130",
				StartDate: "20180101",
				EndDate:   "20181130",
			},
			want: `{"date":"20181130","start_date":"20180101","end_date":"20181130"}`,
		},
		{
			name:   "no parameter",
			params: HIBORParams{},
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
