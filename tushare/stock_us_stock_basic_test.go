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

func TestUSStockBasic(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","classify","list_status","list_date","exchange"],"items":[["ZBRA","EQ","L","19910815","NASDAQ"],["YPF","ADR","L","19930628","NYSE"]]}}`))
	})

	items, err := api.USStockBasic(context.Background(), &USStockBasicParams{
		TSCode: "ZBRA",
		Fields: []string{
			USStockBasicFieldTSCode,
			USStockBasicFieldClassify,
			USStockBasicFieldListStatus,
			USStockBasicFieldListDate,
			USStockBasicFieldExchange,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "us_basic" {
		t.Fatalf("expected api_name %q, got %v", "us_basic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,classify,list_status,list_date,exchange" {
		t.Fatalf("expected fields %q, got %v", "ts_code,classify,list_status,list_date,exchange", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "ZBRA" {
		t.Fatalf("expected ts_code %q, got %v", "ZBRA", got)
	}

	if _, ok := params["classify"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "ZBRA" {
		t.Errorf("expected ts_code %q, got %q", "ZBRA", first.TSCode)
	}
	if first.Classify != "EQ" {
		t.Errorf("expected classify %q, got %q", "EQ", first.Classify)
	}
	if first.ListStatus != "L" {
		t.Errorf("expected list_status %q, got %q", "L", first.ListStatus)
	}
	if first.ListDate != "19910815" {
		t.Errorf("expected list_date %q, got %q", "19910815", first.ListDate)
	}
	if first.Exchange != "NASDAQ" {
		t.Errorf("expected exchange %q, got %q", "NASDAQ", first.Exchange)
	}

	second := items[1]
	if second.TSCode != "YPF" {
		t.Errorf("expected ts_code %q, got %q", "YPF", second.TSCode)
	}
	if second.Classify != "ADR" {
		t.Errorf("expected classify %q, got %q", "ADR", second.Classify)
	}
	if second.ListStatus != "L" {
		t.Errorf("expected list_status %q, got %q", "L", second.ListStatus)
	}
	if second.ListDate != "19930628" {
		t.Errorf("expected list_date %q, got %q", "19930628", second.ListDate)
	}
	if second.Exchange != "NYSE" {
		t.Errorf("expected exchange %q, got %q", "NYSE", second.Exchange)
	}
}

func TestUSStockBasicAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","enname","classify","list_status","list_date","delist_date","exchange"],"items":[["ts_code","name","enname","classify","list_status","list_date","delist_date","exchange"]]}}`))
	})

	items, err := api.USStockBasic(context.Background(), &USStockBasicParams{
		TSCode: "ZBRA",
		Fields: usStockBasicFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,enname,classify,list_status,list_date,delist_date,exchange"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &USStockBasicItem{
		TSCode:     "ts_code",
		Name:       "name",
		Enname:     "enname",
		Classify:   "classify",
		ListStatus: "list_status",
		ListDate:   "list_date",
		DelistDate: "delist_date",
		Exchange:   "exchange",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestUSStockBasicAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.USStockBasic(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestUSStockBasicWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.USStockBasic(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestUSStockBasicAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.USStockBasic(context.Background(), &USStockBasicParams{
		TSCode:     "ZBRA",
		Classify:   USStockBasicClassifyEQ,
		ListStatus: USStockBasicListStatusListed,
		Exchange:   "NASDAQ",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	delete(params, "limit")
	delete(params, "offset")

	want := map[string]any{
		"ts_code":     "ZBRA",
		"classify":    "EQ",
		"list_stauts": "L",
		"exchange":    "NASDAQ",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestUSStockBasicInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *USStockBasicParams
	}{
		{"unknown classify", &USStockBasicParams{TSCode: "ZBRA", Classify: "XX"}},
		{"unknown list_stauts", &USStockBasicParams{TSCode: "ZBRA", ListStatus: "X"}},
		{"unknown field", &USStockBasicParams{TSCode: "ZBRA", Fields: []string{USStockBasicFieldTSCode, "gross_margin"}}},
		{"empty field", &USStockBasicParams{TSCode: "ZBRA", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USStockBasic(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSStockBasicInvalidRequestOption(t *testing.T) {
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

	params := &USStockBasicParams{
		TSCode: "ZBRA",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USStockBasic(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSStockBasicPaginates(t *testing.T) {
	var calls atomic.Int32
	var params []map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = append(params, body.Params)

		writeTestPage(t, w, usStockBasicPageSize, calls.Add(1) == 1)
	})

	items, err := api.USStockBasic(context.Background(), &USStockBasicParams{
		TSCode: "ZBRA",
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*usStockBasicPageSize {
		t.Fatalf("expected %d items, got %d", 2*usStockBasicPageSize, len(items))
	}

	if got := params[0]["limit"]; got != float64(usStockBasicPageSize) {
		t.Errorf("expected limit %d on the first page, got %v", usStockBasicPageSize, got)
	}
	if _, ok := params[0]["offset"]; ok {
		t.Errorf("expected no offset on the first page, got %v", params[0]["offset"])
	}
	if got := params[1]["offset"]; got != float64(usStockBasicPageSize) {
		t.Errorf("expected offset %d on the second page, got %v", usStockBasicPageSize, got)
	}
}

func TestUSStockBasicStopsOnShortPage(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, usStockBasicPageSize-1, true)
	})

	items, err := api.USStockBasic(context.Background(), &USStockBasicParams{
		TSCode: "ZBRA",
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	if len(items) != usStockBasicPageSize-1 {
		t.Fatalf("expected %d items, got %d", usStockBasicPageSize-1, len(items))
	}
}

func TestUSStockBasicMaxPages(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, usStockBasicPageSize, true)
	})

	items, err := api.USStockBasic(context.Background(), &USStockBasicParams{
		TSCode: "ZBRA",
	}, &RequestOption{
		RateLimit: &RateLimitConfig{},
		MaxPages:  2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*usStockBasicPageSize {
		t.Fatalf("expected %d items, got %d", 2*usStockBasicPageSize, len(items))
	}
}

func TestUSStockBasicDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.USStockBasic(context.Background(), &USStockBasicParams{
		TSCode: "ZBRA",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestUSStockBasicParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params USStockBasicParams
		want   string
	}{
		{
			name: "every parameter",
			params: USStockBasicParams{
				TSCode:     "ZBRA",
				Classify:   USStockBasicClassifyEQ,
				ListStatus: USStockBasicListStatusListed,
				Exchange:   "NASDAQ",
			},
			want: `{"ts_code":"ZBRA","classify":"EQ","list_stauts":"L","exchange":"NASDAQ"}`,
		},
		{
			name:   "no parameter",
			params: USStockBasicParams{},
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
