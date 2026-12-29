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

func TestStockFinancialDisclosureSchedule(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","pre_date","actual_date"],"items":[["600000.SH","20180502","20180331","20180425","20180428"],["600000.SH","20180830","20180630","20180820","20180825"]]}}`))
	})

	items, err := api.FinancialDisclosureSchedule(context.Background(), &StockFinancialDisclosureScheduleParams{
		Fields: []string{
			StockFinancialDisclosureScheduleFieldTSCode,
			StockFinancialDisclosureScheduleFieldAnnDate,
			StockFinancialDisclosureScheduleFieldEndDate,
			StockFinancialDisclosureScheduleFieldPreDate,
			StockFinancialDisclosureScheduleFieldActualDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "disclosure_date" {
		t.Fatalf("expected api_name %q, got %v", "disclosure_date", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,end_date,pre_date,actual_date" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,end_date,pre_date,actual_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.AnnDate != "20180502" {
		t.Errorf("expected ann_date %q, got %q", "20180502", first.AnnDate)
	}
	if first.EndDate != "20180331" {
		t.Errorf("expected end_date %q, got %q", "20180331", first.EndDate)
	}
	if first.PreDate != "20180425" {
		t.Errorf("expected pre_date %q, got %q", "20180425", first.PreDate)
	}
	if first.ActualDate != "20180428" {
		t.Errorf("expected actual_date %q, got %q", "20180428", first.ActualDate)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.AnnDate != "20180830" {
		t.Errorf("expected ann_date %q, got %q", "20180830", second.AnnDate)
	}
	if second.EndDate != "20180630" {
		t.Errorf("expected end_date %q, got %q", "20180630", second.EndDate)
	}
	if second.PreDate != "20180820" {
		t.Errorf("expected pre_date %q, got %q", "20180820", second.PreDate)
	}
	if second.ActualDate != "20180825" {
		t.Errorf("expected actual_date %q, got %q", "20180825", second.ActualDate)
	}
}

func TestStockFinancialDisclosureScheduleAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","pre_date","actual_date","modify_date"],"items":[["ts_code","ann_date","end_date","pre_date","actual_date","modify_date"]]}}`))
	})

	items, err := api.FinancialDisclosureSchedule(context.Background(), &StockFinancialDisclosureScheduleParams{
		Fields: stockFinancialDisclosureScheduleFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,end_date,pre_date,actual_date,modify_date"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockFinancialDisclosureScheduleItem{
		TSCode:     "ts_code",
		AnnDate:    "ann_date",
		EndDate:    "end_date",
		PreDate:    "pre_date",
		ActualDate: "actual_date",
		ModifyDate: "modify_date",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockFinancialDisclosureScheduleAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FinancialDisclosureSchedule(context.Background(), &StockFinancialDisclosureScheduleParams{})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockFinancialDisclosureScheduleWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FinancialDisclosureSchedule(context.Background(), &StockFinancialDisclosureScheduleParams{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockFinancialDisclosureScheduleAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.FinancialDisclosureSchedule(context.Background(), &StockFinancialDisclosureScheduleParams{
		TSCode:     "600000.SH",
		EndDate:    "20180331",
		PreDate:    "20180425",
		AnnDate:    "20180502",
		ActualDate: "20180428",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":     "600000.SH",
		"end_date":    "20180331",
		"pre_date":    "20180425",
		"ann_date":    "20180502",
		"actual_date": "20180428",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockFinancialDisclosureScheduleInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockFinancialDisclosureScheduleParams
	}{
		{"ts_code without suffix", &StockFinancialDisclosureScheduleParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockFinancialDisclosureScheduleParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockFinancialDisclosureScheduleParams{TSCode: "600000.SH, 600036.SH"}},
		{"end_date with dashes", &StockFinancialDisclosureScheduleParams{EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockFinancialDisclosureScheduleParams{EndDate: "20180532"}},
		{"pre_date with dashes", &StockFinancialDisclosureScheduleParams{PreDate: "2018-05-02"}},
		{"pre_date out of the calendar", &StockFinancialDisclosureScheduleParams{PreDate: "20180532"}},
		{"ann_date with dashes", &StockFinancialDisclosureScheduleParams{AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &StockFinancialDisclosureScheduleParams{AnnDate: "20180532"}},
		{"actual_date with dashes", &StockFinancialDisclosureScheduleParams{ActualDate: "2018-05-02"}},
		{"actual_date out of the calendar", &StockFinancialDisclosureScheduleParams{ActualDate: "20180532"}},
		{"unknown field", &StockFinancialDisclosureScheduleParams{Fields: []string{StockFinancialDisclosureScheduleFieldTSCode, "gross_margin"}}},
		{"empty field", &StockFinancialDisclosureScheduleParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FinancialDisclosureSchedule(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockFinancialDisclosureScheduleInvalidRequestOption(t *testing.T) {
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

	params := &StockFinancialDisclosureScheduleParams{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FinancialDisclosureSchedule(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockFinancialDisclosureScheduleDoesNotPaginate(t *testing.T) {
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

	if _, err := api.FinancialDisclosureSchedule(context.Background(), &StockFinancialDisclosureScheduleParams{}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockFinancialDisclosureScheduleDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date"],"items":[["600000.SH",20180502]]}}`))
	})

	items, err := api.FinancialDisclosureSchedule(context.Background(), &StockFinancialDisclosureScheduleParams{})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockFinancialDisclosureScheduleParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockFinancialDisclosureScheduleParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockFinancialDisclosureScheduleParams{
				TSCode:     "600000.SH",
				EndDate:    "20180331",
				PreDate:    "20180425",
				AnnDate:    "20180502",
				ActualDate: "20180428",
			},
			want: `{"ts_code":"600000.SH","end_date":"20180331","pre_date":"20180425","ann_date":"20180502","actual_date":"20180428"}`,
		},
		{
			name:   "no parameter",
			params: StockFinancialDisclosureScheduleParams{},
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

func TestStockFinancialDisclosureScheduleNilParams(t *testing.T) {
	var calls atomic.Int32
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FinancialDisclosureSchedule(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if len(params) != 0 {
		t.Fatalf("expected no parameter, got %v", params)
	}
}
