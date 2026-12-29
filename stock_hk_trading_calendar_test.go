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

func TestHKTradingCalendar(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["cal_date","is_open","pretrade_date"],"items":[["20200708",1,"20200707"],["20200705",0,"20200702"]]}}`))
	})

	items, err := api.HKTradingCalendar(context.Background(), &HKTradingCalendarParams{
		StartDate: "20200101",
		EndDate:   "20200708",
		Fields: []string{
			HKTradingCalendarFieldCalDate,
			HKTradingCalendarFieldIsOpen,
			HKTradingCalendarFieldPretradeDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "hk_tradecal" {
		t.Fatalf("expected api_name %q, got %v", "hk_tradecal", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "cal_date,is_open,pretrade_date" {
		t.Fatalf("expected fields %q, got %v", "cal_date,is_open,pretrade_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["start_date"]; got != "20200101" {
		t.Fatalf("expected start_date %q, got %v", "20200101", got)
	}

	if got := params["end_date"]; got != "20200708" {
		t.Fatalf("expected end_date %q, got %v", "20200708", got)
	}

	if _, ok := params["is_open"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.CalDate != "20200708" {
		t.Errorf("expected cal_date %q, got %q", "20200708", first.CalDate)
	}
	if first.IsOpen != 1 {
		t.Errorf("expected is_open %v, got %v", 1, first.IsOpen)
	}
	if first.PretradeDate != "20200707" {
		t.Errorf("expected pretrade_date %q, got %q", "20200707", first.PretradeDate)
	}

	second := items[1]
	if second.CalDate != "20200705" {
		t.Errorf("expected cal_date %q, got %q", "20200705", second.CalDate)
	}
	if second.IsOpen != 0 {
		t.Errorf("expected is_open %v, got %v", 0, second.IsOpen)
	}
	if second.PretradeDate != "20200702" {
		t.Errorf("expected pretrade_date %q, got %q", "20200702", second.PretradeDate)
	}
}

func TestHKTradingCalendarAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["cal_date","is_open","pretrade_date"],"items":[["cal_date",2,"pretrade_date"]]}}`))
	})

	items, err := api.HKTradingCalendar(context.Background(), &HKTradingCalendarParams{
		StartDate: "20200101",
		EndDate:   "20200708",
		Fields:    hkTradingCalendarFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "cal_date,is_open,pretrade_date"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &HKTradingCalendarItem{
		CalDate:      "cal_date",
		IsOpen:       2,
		PretradeDate: "pretrade_date",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestHKTradingCalendarAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.HKTradingCalendar(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestHKTradingCalendarWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.HKTradingCalendar(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestHKTradingCalendarAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.HKTradingCalendar(context.Background(), &HKTradingCalendarParams{
		StartDate: "20200101",
		EndDate:   "20200708",
		IsOpen:    HKTradingCalendarIsOpenTrading,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"start_date": "20200101",
		"end_date":   "20200708",
		"is_open":    "1",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestHKTradingCalendarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *HKTradingCalendarParams
	}{
		{"start_date with dashes", &HKTradingCalendarParams{EndDate: "20200708", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &HKTradingCalendarParams{EndDate: "20200708", StartDate: "20180532"}},
		{"end_date with dashes", &HKTradingCalendarParams{StartDate: "20200101", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &HKTradingCalendarParams{StartDate: "20200101", EndDate: "20180532"}},
		{"unknown is_open", &HKTradingCalendarParams{StartDate: "20200101", EndDate: "20200708", IsOpen: "2"}},
		{"unknown field", &HKTradingCalendarParams{StartDate: "20200101", EndDate: "20200708", Fields: []string{HKTradingCalendarFieldCalDate, "gross_margin"}}},
		{"empty field", &HKTradingCalendarParams{StartDate: "20200101", EndDate: "20200708", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HKTradingCalendar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestHKTradingCalendarInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &HKTradingCalendarParams{
		StartDate: "20200101",
		EndDate:   "20200708",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HKTradingCalendar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestHKTradingCalendarDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.HKTradingCalendar(context.Background(), &HKTradingCalendarParams{
		StartDate: "20200101",
		EndDate:   "20200708",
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

func TestHKTradingCalendarDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","is_open"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.HKTradingCalendar(context.Background(), &HKTradingCalendarParams{
		StartDate: "20200101",
		EndDate:   "20200708",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestHKTradingCalendarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params HKTradingCalendarParams
		want   string
	}{
		{
			name: "every parameter",
			params: HKTradingCalendarParams{
				StartDate: "20200101",
				EndDate:   "20200708",
				IsOpen:    HKTradingCalendarIsOpenTrading,
			},
			want: `{"start_date":"20200101","end_date":"20200708","is_open":"1"}`,
		},
		{
			name:   "no parameter",
			params: HKTradingCalendarParams{},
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
