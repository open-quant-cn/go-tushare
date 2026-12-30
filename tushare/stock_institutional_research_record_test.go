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

func TestStockInstitutionalResearchRecord(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","surv_date","rece_mode","rece_org"],"items":[["002223.SZ","鱼跃医疗","20211024","电话会议","宝盈基金"],["002223.SZ","鱼跃医疗","20211024","特定对象调研","贝莱德资产管理"]]}}`))
	})

	items, err := api.InstitutionalResearchRecord(context.Background(), &StockInstitutionalResearchRecordParams{
		TSCode: "002223.SZ",
		Fields: []string{
			StockInstitutionalResearchRecordFieldTSCode,
			StockInstitutionalResearchRecordFieldName,
			StockInstitutionalResearchRecordFieldSurvDate,
			StockInstitutionalResearchRecordFieldReceMode,
			StockInstitutionalResearchRecordFieldReceOrg,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stk_surv" {
		t.Fatalf("expected api_name %q, got %v", "stk_surv", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,surv_date,rece_mode,rece_org" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,surv_date,rece_mode,rece_org", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "002223.SZ" {
		t.Fatalf("expected ts_code %q, got %v", "002223.SZ", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "002223.SZ" {
		t.Errorf("expected ts_code %q, got %q", "002223.SZ", first.TSCode)
	}
	if first.Name != "鱼跃医疗" {
		t.Errorf("expected name %q, got %q", "鱼跃医疗", first.Name)
	}
	if first.SurvDate != "20211024" {
		t.Errorf("expected surv_date %q, got %q", "20211024", first.SurvDate)
	}
	if first.ReceMode != "电话会议" {
		t.Errorf("expected rece_mode %q, got %q", "电话会议", first.ReceMode)
	}
	if first.ReceOrg != "宝盈基金" {
		t.Errorf("expected rece_org %q, got %q", "宝盈基金", first.ReceOrg)
	}

	second := items[1]
	if second.TSCode != "002223.SZ" {
		t.Errorf("expected ts_code %q, got %q", "002223.SZ", second.TSCode)
	}
	if second.Name != "鱼跃医疗" {
		t.Errorf("expected name %q, got %q", "鱼跃医疗", second.Name)
	}
	if second.SurvDate != "20211024" {
		t.Errorf("expected surv_date %q, got %q", "20211024", second.SurvDate)
	}
	if second.ReceMode != "特定对象调研" {
		t.Errorf("expected rece_mode %q, got %q", "特定对象调研", second.ReceMode)
	}
	if second.ReceOrg != "贝莱德资产管理" {
		t.Errorf("expected rece_org %q, got %q", "贝莱德资产管理", second.ReceOrg)
	}
}

func TestStockInstitutionalResearchRecordAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","surv_date","fund_visitors","rece_place","rece_mode","rece_org","org_type","comp_rece","content"],"items":[["ts_code","name","surv_date","fund_visitors","rece_place","rece_mode","rece_org","org_type","comp_rece","content"]]}}`))
	})

	items, err := api.InstitutionalResearchRecord(context.Background(), &StockInstitutionalResearchRecordParams{
		TSCode: "002223.SZ",
		Fields: StockInstitutionalResearchRecordFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,surv_date,fund_visitors,rece_place,rece_mode,rece_org,org_type,comp_rece,content"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockInstitutionalResearchRecordItem{
		TSCode:       "ts_code",
		Name:         "name",
		SurvDate:     "surv_date",
		FundVisitors: "fund_visitors",
		RecePlace:    "rece_place",
		ReceMode:     "rece_mode",
		ReceOrg:      "rece_org",
		OrgType:      "org_type",
		CompRece:     "comp_rece",
		Content:      "content",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockInstitutionalResearchRecordAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.InstitutionalResearchRecord(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockInstitutionalResearchRecordWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.InstitutionalResearchRecord(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockInstitutionalResearchRecordAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.InstitutionalResearchRecord(context.Background(), &StockInstitutionalResearchRecordParams{
		TSCode:    "002223.SZ",
		TradeDate: "20211024",
		StartDate: "20211001",
		EndDate:   "20211024",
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
		"ts_code":    "002223.SZ",
		"trade_date": "20211024",
		"start_date": "20211001",
		"end_date":   "20211024",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockInstitutionalResearchRecordInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockInstitutionalResearchRecordParams
	}{
		{"ts_code without suffix", &StockInstitutionalResearchRecordParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockInstitutionalResearchRecordParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockInstitutionalResearchRecordParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockInstitutionalResearchRecordParams{TSCode: "002223.SZ", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockInstitutionalResearchRecordParams{TSCode: "002223.SZ", TradeDate: "20180532"}},
		{"start_date with dashes", &StockInstitutionalResearchRecordParams{TSCode: "002223.SZ", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockInstitutionalResearchRecordParams{TSCode: "002223.SZ", StartDate: "20180532"}},
		{"end_date with dashes", &StockInstitutionalResearchRecordParams{TSCode: "002223.SZ", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockInstitutionalResearchRecordParams{TSCode: "002223.SZ", EndDate: "20180532"}},
		{"unknown field", &StockInstitutionalResearchRecordParams{TSCode: "002223.SZ", Fields: []string{StockInstitutionalResearchRecordFieldTSCode, "gross_margin"}}},
		{"empty field", &StockInstitutionalResearchRecordParams{TSCode: "002223.SZ", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.InstitutionalResearchRecord(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockInstitutionalResearchRecordInvalidRequestOption(t *testing.T) {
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

	params := &StockInstitutionalResearchRecordParams{
		TSCode: "002223.SZ",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.InstitutionalResearchRecord(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockInstitutionalResearchRecordPaginates(t *testing.T) {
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

		writeTestPage(t, w, stockInstitutionalResearchRecordPageSize, calls.Add(1) == 1)
	})

	items, err := api.InstitutionalResearchRecord(context.Background(), &StockInstitutionalResearchRecordParams{
		TSCode: "002223.SZ",
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*stockInstitutionalResearchRecordPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockInstitutionalResearchRecordPageSize, len(items))
	}

	if got := params[0]["limit"]; got != float64(stockInstitutionalResearchRecordPageSize) {
		t.Errorf("expected limit %d on the first page, got %v", stockInstitutionalResearchRecordPageSize, got)
	}
	if _, ok := params[0]["offset"]; ok {
		t.Errorf("expected no offset on the first page, got %v", params[0]["offset"])
	}
	if got := params[1]["offset"]; got != float64(stockInstitutionalResearchRecordPageSize) {
		t.Errorf("expected offset %d on the second page, got %v", stockInstitutionalResearchRecordPageSize, got)
	}
}

func TestStockInstitutionalResearchRecordStopsOnShortPage(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockInstitutionalResearchRecordPageSize-1, true)
	})

	items, err := api.InstitutionalResearchRecord(context.Background(), &StockInstitutionalResearchRecordParams{
		TSCode: "002223.SZ",
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	if len(items) != stockInstitutionalResearchRecordPageSize-1 {
		t.Fatalf("expected %d items, got %d", stockInstitutionalResearchRecordPageSize-1, len(items))
	}
}

func TestStockInstitutionalResearchRecordMaxPages(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockInstitutionalResearchRecordPageSize, true)
	})

	items, err := api.InstitutionalResearchRecord(context.Background(), &StockInstitutionalResearchRecordParams{
		TSCode: "002223.SZ",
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

	if len(items) != 2*stockInstitutionalResearchRecordPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockInstitutionalResearchRecordPageSize, len(items))
	}
}

func TestStockInstitutionalResearchRecordDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name"],"items":[["600000.SH",20180502]]}}`))
	})

	items, err := api.InstitutionalResearchRecord(context.Background(), &StockInstitutionalResearchRecordParams{
		TSCode: "002223.SZ",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockInstitutionalResearchRecordParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockInstitutionalResearchRecordParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockInstitutionalResearchRecordParams{
				TSCode:    "002223.SZ",
				TradeDate: "20211024",
				StartDate: "20211001",
				EndDate:   "20211024",
			},
			want: `{"ts_code":"002223.SZ","trade_date":"20211024","start_date":"20211001","end_date":"20211024"}`,
		},
		{
			name:   "no parameter",
			params: StockInstitutionalResearchRecordParams{},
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
