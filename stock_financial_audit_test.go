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

func TestStockFinancialAudit(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","audit_result","audit_fees"],"items":[["600000.SH","20180502","20180331","标准无保留意见",1218.75],["600000.SH","20180830","20180630","带强调事项段的无保留意见",1234.56]]}}`))
	})

	items, err := api.FinancialAudit(context.Background(), &StockFinancialAuditParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockFinancialAuditFieldTSCode,
			StockFinancialAuditFieldAnnDate,
			StockFinancialAuditFieldEndDate,
			StockFinancialAuditFieldAuditResult,
			StockFinancialAuditFieldAuditFees,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fina_audit" {
		t.Fatalf("expected api_name %q, got %v", "fina_audit", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,end_date,audit_result,audit_fees" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,end_date,audit_result,audit_fees", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "600000.SH" {
		t.Fatalf("expected ts_code %q, got %v", "600000.SH", got)
	}

	if _, ok := params["ann_date"]; ok {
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
	if first.AuditResult != "标准无保留意见" {
		t.Errorf("expected audit_result %q, got %q", "标准无保留意见", first.AuditResult)
	}
	if first.AuditFees != 1218.75 {
		t.Errorf("expected audit_fees %v, got %v", 1218.75, first.AuditFees)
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
	if second.AuditResult != "带强调事项段的无保留意见" {
		t.Errorf("expected audit_result %q, got %q", "带强调事项段的无保留意见", second.AuditResult)
	}
	if second.AuditFees != 1234.56 {
		t.Errorf("expected audit_fees %v, got %v", 1234.56, second.AuditFees)
	}
}

func TestStockFinancialAuditAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","audit_result","audit_fees","audit_agency","audit_sign"],"items":[["ts_code","ann_date","end_date","audit_result",5.5,"audit_agency","audit_sign"]]}}`))
	})

	items, err := api.FinancialAudit(context.Background(), &StockFinancialAuditParams{
		TSCode: "600000.SH",
		Fields: stockFinancialAuditFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,end_date,audit_result,audit_fees,audit_agency,audit_sign"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockFinancialAuditItem{
		TSCode:      "ts_code",
		AnnDate:     "ann_date",
		EndDate:     "end_date",
		AuditResult: "audit_result",
		AuditFees:   5.5,
		AuditAgency: "audit_agency",
		AuditSign:   "audit_sign",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockFinancialAuditAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FinancialAudit(context.Background(), &StockFinancialAuditParams{
		TSCode: "600000.SH",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockFinancialAuditWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FinancialAudit(context.Background(), &StockFinancialAuditParams{
		TSCode: "600000.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockFinancialAuditAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.FinancialAudit(context.Background(), &StockFinancialAuditParams{
		TSCode:    "600000.SH",
		AnnDate:   "20180502",
		StartDate: "20180101",
		EndDate:   "20180730",
		Period:    "20180331",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"ann_date":   "20180502",
		"start_date": "20180101",
		"end_date":   "20180730",
		"period":     "20180331",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockFinancialAuditInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockFinancialAuditParams
	}{
		{"no parameter", nil},
		{"missing ts_code", &StockFinancialAuditParams{}},
		{"ts_code without suffix", &StockFinancialAuditParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockFinancialAuditParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockFinancialAuditParams{TSCode: "600000.SH, 600036.SH"}},
		{"ann_date with dashes", &StockFinancialAuditParams{TSCode: "600000.SH", AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &StockFinancialAuditParams{TSCode: "600000.SH", AnnDate: "20180532"}},
		{"start_date with dashes", &StockFinancialAuditParams{TSCode: "600000.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockFinancialAuditParams{TSCode: "600000.SH", StartDate: "20180532"}},
		{"end_date with dashes", &StockFinancialAuditParams{TSCode: "600000.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockFinancialAuditParams{TSCode: "600000.SH", EndDate: "20180532"}},
		{"period with dashes", &StockFinancialAuditParams{TSCode: "600000.SH", Period: "2018-05-02"}},
		{"period out of the calendar", &StockFinancialAuditParams{TSCode: "600000.SH", Period: "20180532"}},
		{"unknown field", &StockFinancialAuditParams{TSCode: "600000.SH", Fields: []string{StockFinancialAuditFieldTSCode, "gross_margin"}}},
		{"empty field", &StockFinancialAuditParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FinancialAudit(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockFinancialAuditInvalidRequestOption(t *testing.T) {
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

	params := &StockFinancialAuditParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FinancialAudit(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockFinancialAuditDoesNotPaginate(t *testing.T) {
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

	if _, err := api.FinancialAudit(context.Background(), &StockFinancialAuditParams{
		TSCode: "600000.SH",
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

func TestStockFinancialAuditDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","audit_fees"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.FinancialAudit(context.Background(), &StockFinancialAuditParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockFinancialAuditParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockFinancialAuditParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockFinancialAuditParams{
				TSCode:    "600000.SH",
				AnnDate:   "20180502",
				StartDate: "20180101",
				EndDate:   "20180730",
				Period:    "20180331",
			},
			want: `{"ts_code":"600000.SH","ann_date":"20180502","start_date":"20180101","end_date":"20180730","period":"20180331"}`,
		},
		{
			name:   "no parameter",
			params: StockFinancialAuditParams{},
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
