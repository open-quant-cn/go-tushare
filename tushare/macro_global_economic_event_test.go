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

func TestGlobalEconomicEvent(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","time","country","event","value","pre_value","fore_value"],"items":[["20200410","09:30","中国","中国PPI年率(%)(年度)(三月)","-0.4%","-1.1%",""],["20200410","09:30","中国","中国CPI月率(%)(月度)(三月)","0.8%","-0.7%",""]]}}`))
	})

	items, err := api.GlobalEconomicEvent(context.Background(), &GlobalEconomicEventParams{
		Date: "20200410",
		Fields: []string{
			GlobalEconomicEventFieldDate,
			GlobalEconomicEventFieldTime,
			GlobalEconomicEventFieldCountry,
			GlobalEconomicEventFieldEvent,
			GlobalEconomicEventFieldValue,
			GlobalEconomicEventFieldPreValue,
			GlobalEconomicEventFieldForeValue,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "eco_cal" {
		t.Fatalf("expected api_name %q, got %v", "eco_cal", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "date,time,country,event,value,pre_value,fore_value" {
		t.Fatalf("expected fields %q, got %v", "date,time,country,event,value,pre_value,fore_value", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["date"]; got != "20200410" {
		t.Fatalf("expected date %q, got %v", "20200410", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Date != "20200410" {
		t.Errorf("expected date %q, got %q", "20200410", first.Date)
	}
	if first.Time != "09:30" {
		t.Errorf("expected time %q, got %q", "09:30", first.Time)
	}
	if first.Country != "中国" {
		t.Errorf("expected country %q, got %q", "中国", first.Country)
	}
	if first.Event != "中国PPI年率(%)(年度)(三月)" {
		t.Errorf("expected event %q, got %q", "中国PPI年率(%)(年度)(三月)", first.Event)
	}
	if first.Value != "-0.4%" {
		t.Errorf("expected value %q, got %q", "-0.4%", first.Value)
	}
	if first.PreValue != "-1.1%" {
		t.Errorf("expected pre_value %q, got %q", "-1.1%", first.PreValue)
	}
	if first.ForeValue != "" {
		t.Errorf("expected fore_value %q, got %q", "", first.ForeValue)
	}

	second := items[1]
	if second.Date != "20200410" {
		t.Errorf("expected date %q, got %q", "20200410", second.Date)
	}
	if second.Time != "09:30" {
		t.Errorf("expected time %q, got %q", "09:30", second.Time)
	}
	if second.Country != "中国" {
		t.Errorf("expected country %q, got %q", "中国", second.Country)
	}
	if second.Event != "中国CPI月率(%)(月度)(三月)" {
		t.Errorf("expected event %q, got %q", "中国CPI月率(%)(月度)(三月)", second.Event)
	}
	if second.Value != "0.8%" {
		t.Errorf("expected value %q, got %q", "0.8%", second.Value)
	}
	if second.PreValue != "-0.7%" {
		t.Errorf("expected pre_value %q, got %q", "-0.7%", second.PreValue)
	}
	if second.ForeValue != "" {
		t.Errorf("expected fore_value %q, got %q", "", second.ForeValue)
	}
}

func TestGlobalEconomicEventAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","time","currency","country","event","value","pre_value","fore_value"],"items":[["date","time","currency","country","event","value","pre_value","fore_value"]]}}`))
	})

	items, err := api.GlobalEconomicEvent(context.Background(), &GlobalEconomicEventParams{
		Date:   "20200410",
		Fields: GlobalEconomicEventFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "date,time,currency,country,event,value,pre_value,fore_value"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &GlobalEconomicEventItem{
		Date:      "date",
		Time:      "time",
		Currency:  "currency",
		Country:   "country",
		Event:     "event",
		Value:     "value",
		PreValue:  "pre_value",
		ForeValue: "fore_value",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestGlobalEconomicEventAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.GlobalEconomicEvent(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestGlobalEconomicEventWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.GlobalEconomicEvent(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestGlobalEconomicEventAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.GlobalEconomicEvent(context.Background(), &GlobalEconomicEventParams{
		Date:      "20200410",
		StartDate: "20200101",
		EndDate:   "20200410",
		Currency:  "CNY",
		Country:   "中国",
		Event:     "非农",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"date":       "20200410",
		"start_date": "20200101",
		"end_date":   "20200410",
		"currency":   "CNY",
		"country":    "中国",
		"event":      "非农",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestGlobalEconomicEventInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *GlobalEconomicEventParams
	}{
		{"date with dashes", &GlobalEconomicEventParams{Date: "2018-05-02"}},
		{"date out of the calendar", &GlobalEconomicEventParams{Date: "20180532"}},
		{"start_date with dashes", &GlobalEconomicEventParams{Date: "20200410", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &GlobalEconomicEventParams{Date: "20200410", StartDate: "20180532"}},
		{"end_date with dashes", &GlobalEconomicEventParams{Date: "20200410", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &GlobalEconomicEventParams{Date: "20200410", EndDate: "20180532"}},
		{"unknown field", &GlobalEconomicEventParams{Date: "20200410", Fields: []string{GlobalEconomicEventFieldDate, "gross_margin"}}},
		{"empty field", &GlobalEconomicEventParams{Date: "20200410", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.GlobalEconomicEvent(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestGlobalEconomicEventInvalidRequestOption(t *testing.T) {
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

	params := &GlobalEconomicEventParams{
		Date: "20200410",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.GlobalEconomicEvent(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestGlobalEconomicEventDoesNotPaginate(t *testing.T) {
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

	if _, err := api.GlobalEconomicEvent(context.Background(), &GlobalEconomicEventParams{
		Date: "20200410",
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

func TestGlobalEconomicEventDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","date"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.GlobalEconomicEvent(context.Background(), &GlobalEconomicEventParams{
		Date: "20200410",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestGlobalEconomicEventParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params GlobalEconomicEventParams
		want   string
	}{
		{
			name: "every parameter",
			params: GlobalEconomicEventParams{
				Date:      "20200410",
				StartDate: "20200101",
				EndDate:   "20200410",
				Currency:  "CNY",
				Country:   "中国",
				Event:     "非农",
			},
			want: `{"date":"20200410","start_date":"20200101","end_date":"20200410","currency":"CNY","country":"中国","event":"非农"}`,
		},
		{
			name:   "no parameter",
			params: GlobalEconomicEventParams{},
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
