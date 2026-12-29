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

func TestSHIBOR(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","on","1w","2w","1m","3m","6m","9m","1y"],"items":[["20181101",2.547,2.673,2.691,2.696,2.976,3.297,3.504,3.55],["20181031",2.37,2.715,2.73,2.689,2.963,3.298,3.504,3.55]]}}`))
	})

	items, err := api.SHIBOR(context.Background(), &SHIBORParams{
		Date: "20181101",
		Fields: []string{
			SHIBORFieldDate,
			SHIBORFieldOvernight,
			SHIBORFieldOneWeek,
			SHIBORFieldTwoWeek,
			SHIBORFieldOneMonth,
			SHIBORFieldThreeMonth,
			SHIBORFieldSixMonth,
			SHIBORFieldNineMonth,
			SHIBORFieldOneYear,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "shibor" {
		t.Fatalf("expected api_name %q, got %v", "shibor", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "date,on,1w,2w,1m,3m,6m,9m,1y" {
		t.Fatalf("expected fields %q, got %v", "date,on,1w,2w,1m,3m,6m,9m,1y", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["date"]; got != "20181101" {
		t.Fatalf("expected date %q, got %v", "20181101", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Date != "20181101" {
		t.Errorf("expected date %q, got %q", "20181101", first.Date)
	}
	if first.Overnight != 2.547 {
		t.Errorf("expected on %v, got %v", 2.547, first.Overnight)
	}
	if first.OneWeek != 2.673 {
		t.Errorf("expected 1w %v, got %v", 2.673, first.OneWeek)
	}
	if first.TwoWeek != 2.691 {
		t.Errorf("expected 2w %v, got %v", 2.691, first.TwoWeek)
	}
	if first.OneMonth != 2.696 {
		t.Errorf("expected 1m %v, got %v", 2.696, first.OneMonth)
	}
	if first.ThreeMonth != 2.976 {
		t.Errorf("expected 3m %v, got %v", 2.976, first.ThreeMonth)
	}
	if first.SixMonth != 3.297 {
		t.Errorf("expected 6m %v, got %v", 3.297, first.SixMonth)
	}
	if first.NineMonth != 3.504 {
		t.Errorf("expected 9m %v, got %v", 3.504, first.NineMonth)
	}
	if first.OneYear != 3.55 {
		t.Errorf("expected 1y %v, got %v", 3.55, first.OneYear)
	}

	second := items[1]
	if second.Date != "20181031" {
		t.Errorf("expected date %q, got %q", "20181031", second.Date)
	}
	if second.Overnight != 2.37 {
		t.Errorf("expected on %v, got %v", 2.37, second.Overnight)
	}
	if second.OneWeek != 2.715 {
		t.Errorf("expected 1w %v, got %v", 2.715, second.OneWeek)
	}
	if second.TwoWeek != 2.73 {
		t.Errorf("expected 2w %v, got %v", 2.73, second.TwoWeek)
	}
	if second.OneMonth != 2.689 {
		t.Errorf("expected 1m %v, got %v", 2.689, second.OneMonth)
	}
	if second.ThreeMonth != 2.963 {
		t.Errorf("expected 3m %v, got %v", 2.963, second.ThreeMonth)
	}
	if second.SixMonth != 3.298 {
		t.Errorf("expected 6m %v, got %v", 3.298, second.SixMonth)
	}
	if second.NineMonth != 3.504 {
		t.Errorf("expected 9m %v, got %v", 3.504, second.NineMonth)
	}
	if second.OneYear != 3.55 {
		t.Errorf("expected 1y %v, got %v", 3.55, second.OneYear)
	}
}

func TestSHIBORAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","on","1w","2w","1m","3m","6m","9m","1y"],"items":[["date",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5]]}}`))
	})

	items, err := api.SHIBOR(context.Background(), &SHIBORParams{
		Date:   "20181101",
		Fields: shiborFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "date,on,1w,2w,1m,3m,6m,9m,1y"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &SHIBORItem{
		Date:       "date",
		Overnight:  2.5,
		OneWeek:    3.5,
		TwoWeek:    4.5,
		OneMonth:   5.5,
		ThreeMonth: 6.5,
		SixMonth:   7.5,
		NineMonth:  8.5,
		OneYear:    9.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestSHIBORAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SHIBOR(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestSHIBORWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SHIBOR(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestSHIBORAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SHIBOR(context.Background(), &SHIBORParams{
		Date:      "20181101",
		StartDate: "20180101",
		EndDate:   "20181101",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"date":       "20181101",
		"start_date": "20180101",
		"end_date":   "20181101",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestSHIBORInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *SHIBORParams
	}{
		{"date with dashes", &SHIBORParams{Date: "2018-05-02"}},
		{"date out of the calendar", &SHIBORParams{Date: "20180532"}},
		{"start_date with dashes", &SHIBORParams{Date: "20181101", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &SHIBORParams{Date: "20181101", StartDate: "20180532"}},
		{"end_date with dashes", &SHIBORParams{Date: "20181101", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &SHIBORParams{Date: "20181101", EndDate: "20180532"}},
		{"unknown field", &SHIBORParams{Date: "20181101", Fields: []string{SHIBORFieldDate, "gross_margin"}}},
		{"empty field", &SHIBORParams{Date: "20181101", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SHIBOR(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestSHIBORInvalidRequestOption(t *testing.T) {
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

	params := &SHIBORParams{
		Date: "20181101",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SHIBOR(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestSHIBORDoesNotPaginate(t *testing.T) {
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

	if _, err := api.SHIBOR(context.Background(), &SHIBORParams{
		Date: "20181101",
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

func TestSHIBORDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","on"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.SHIBOR(context.Background(), &SHIBORParams{
		Date: "20181101",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestSHIBORParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params SHIBORParams
		want   string
	}{
		{
			name: "every parameter",
			params: SHIBORParams{
				Date:      "20181101",
				StartDate: "20180101",
				EndDate:   "20181101",
			},
			want: `{"date":"20181101","start_date":"20180101","end_date":"20181101"}`,
		},
		{
			name:   "no parameter",
			params: SHIBORParams{},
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
