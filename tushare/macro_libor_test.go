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

func TestLIBOR(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","curr_type","on","1w","1m","2m","3m","6m"],"items":[["20181130","USD",2.1775,2.22131,2.34694,2.51006,2.73613,2.89463],["20181129","USD",2.18275,2.22881,2.34925,2.51125,2.73813,2.88519]]}}`))
	})

	items, err := api.LIBOR(context.Background(), &LIBORParams{
		Date: "20181130",
		Fields: []string{
			LIBORFieldDate,
			LIBORFieldCurrType,
			LIBORFieldOvernight,
			LIBORFieldOneWeek,
			LIBORFieldOneMonth,
			LIBORFieldTwoMonth,
			LIBORFieldThreeMonth,
			LIBORFieldSixMonth,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "libor" {
		t.Fatalf("expected api_name %q, got %v", "libor", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "date,curr_type,on,1w,1m,2m,3m,6m" {
		t.Fatalf("expected fields %q, got %v", "date,curr_type,on,1w,1m,2m,3m,6m", got)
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
	if first.CurrType != "USD" {
		t.Errorf("expected curr_type %q, got %q", "USD", first.CurrType)
	}
	if first.Overnight != 2.1775 {
		t.Errorf("expected on %v, got %v", 2.1775, first.Overnight)
	}
	if first.OneWeek != 2.22131 {
		t.Errorf("expected 1w %v, got %v", 2.22131, first.OneWeek)
	}
	if first.OneMonth != 2.34694 {
		t.Errorf("expected 1m %v, got %v", 2.34694, first.OneMonth)
	}
	if first.TwoMonth != 2.51006 {
		t.Errorf("expected 2m %v, got %v", 2.51006, first.TwoMonth)
	}
	if first.ThreeMonth != 2.73613 {
		t.Errorf("expected 3m %v, got %v", 2.73613, first.ThreeMonth)
	}
	if first.SixMonth != 2.89463 {
		t.Errorf("expected 6m %v, got %v", 2.89463, first.SixMonth)
	}

	second := items[1]
	if second.Date != "20181129" {
		t.Errorf("expected date %q, got %q", "20181129", second.Date)
	}
	if second.CurrType != "USD" {
		t.Errorf("expected curr_type %q, got %q", "USD", second.CurrType)
	}
	if second.Overnight != 2.18275 {
		t.Errorf("expected on %v, got %v", 2.18275, second.Overnight)
	}
	if second.OneWeek != 2.22881 {
		t.Errorf("expected 1w %v, got %v", 2.22881, second.OneWeek)
	}
	if second.OneMonth != 2.34925 {
		t.Errorf("expected 1m %v, got %v", 2.34925, second.OneMonth)
	}
	if second.TwoMonth != 2.51125 {
		t.Errorf("expected 2m %v, got %v", 2.51125, second.TwoMonth)
	}
	if second.ThreeMonth != 2.73813 {
		t.Errorf("expected 3m %v, got %v", 2.73813, second.ThreeMonth)
	}
	if second.SixMonth != 2.88519 {
		t.Errorf("expected 6m %v, got %v", 2.88519, second.SixMonth)
	}
}

func TestLIBORAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","curr_type","on","1w","1m","2m","3m","6m","12m"],"items":[["date","curr_type",3.5,4.5,5.5,6.5,7.5,8.5,9.5]]}}`))
	})

	items, err := api.LIBOR(context.Background(), &LIBORParams{
		Date:   "20181130",
		Fields: LiborFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "date,curr_type,on,1w,1m,2m,3m,6m,12m"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &LIBORItem{
		Date:        "date",
		CurrType:    "curr_type",
		Overnight:   3.5,
		OneWeek:     4.5,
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

func TestLIBORAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.LIBOR(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestLIBORWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.LIBOR(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestLIBORAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.LIBOR(context.Background(), &LIBORParams{
		Date:      "20181130",
		StartDate: "20180101",
		EndDate:   "20181130",
		CurrType:  LIBORCurrTypeUSD,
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
		"curr_type":  "USD",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestLIBORInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *LIBORParams
	}{
		{"date with dashes", &LIBORParams{Date: "2018-05-02"}},
		{"date out of the calendar", &LIBORParams{Date: "20180532"}},
		{"start_date with dashes", &LIBORParams{Date: "20181130", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &LIBORParams{Date: "20181130", StartDate: "20180532"}},
		{"end_date with dashes", &LIBORParams{Date: "20181130", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &LIBORParams{Date: "20181130", EndDate: "20180532"}},
		{"unknown curr_type", &LIBORParams{Date: "20181130", CurrType: "CNY"}},
		{"unknown field", &LIBORParams{Date: "20181130", Fields: []string{LIBORFieldDate, "gross_margin"}}},
		{"empty field", &LIBORParams{Date: "20181130", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.LIBOR(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestLIBORInvalidRequestOption(t *testing.T) {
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

	params := &LIBORParams{
		Date: "20181130",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.LIBOR(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestLIBORDoesNotPaginate(t *testing.T) {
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

	if _, err := api.LIBOR(context.Background(), &LIBORParams{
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

func TestLIBORDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","on"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.LIBOR(context.Background(), &LIBORParams{
		Date: "20181130",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestLIBORParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params LIBORParams
		want   string
	}{
		{
			name: "every parameter",
			params: LIBORParams{
				Date:      "20181130",
				StartDate: "20180101",
				EndDate:   "20181130",
				CurrType:  LIBORCurrTypeUSD,
			},
			want: `{"date":"20181130","start_date":"20180101","end_date":"20181130","curr_type":"USD"}`,
		},
		{
			name:   "no parameter",
			params: LIBORParams{},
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
