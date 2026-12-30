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

func TestStockDividend(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","end_date","ann_date","div_proc","cash_div"],"items":[["600000.SH","20171231","20180502","预案",0.5],["600000.SH","20180630","20180830","实施",0.25]]}}`))
	})

	items, err := api.Dividend(context.Background(), &StockDividendParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockDividendFieldTSCode,
			StockDividendFieldEndDate,
			StockDividendFieldAnnDate,
			StockDividendFieldDivProc,
			StockDividendFieldCashDiv,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "dividend" {
		t.Fatalf("expected api_name %q, got %v", "dividend", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,end_date,ann_date,div_proc,cash_div" {
		t.Fatalf("expected fields %q, got %v", "ts_code,end_date,ann_date,div_proc,cash_div", got)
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
	if first.EndDate != "20171231" {
		t.Errorf("expected end_date %q, got %q", "20171231", first.EndDate)
	}
	if first.AnnDate != "20180502" {
		t.Errorf("expected ann_date %q, got %q", "20180502", first.AnnDate)
	}
	if first.DivProc != "预案" {
		t.Errorf("expected div_proc %q, got %q", "预案", first.DivProc)
	}
	if first.CashDiv != 0.5 {
		t.Errorf("expected cash_div %v, got %v", 0.5, first.CashDiv)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.EndDate != "20180630" {
		t.Errorf("expected end_date %q, got %q", "20180630", second.EndDate)
	}
	if second.AnnDate != "20180830" {
		t.Errorf("expected ann_date %q, got %q", "20180830", second.AnnDate)
	}
	if second.DivProc != "实施" {
		t.Errorf("expected div_proc %q, got %q", "实施", second.DivProc)
	}
	if second.CashDiv != 0.25 {
		t.Errorf("expected cash_div %v, got %v", 0.25, second.CashDiv)
	}
}

func TestStockDividendAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","end_date","ann_date","div_proc","stk_div","stk_bo_rate","stk_co_rate","cash_div","cash_div_tax","record_date","ex_date","pay_date","div_listdate","imp_ann_date","base_date","base_share"],"items":[["ts_code","end_date","ann_date","div_proc",5.5,6.5,7.5,8.5,9.5,"record_date","ex_date","pay_date","div_listdate","imp_ann_date","base_date",16.5]]}}`))
	})

	items, err := api.Dividend(context.Background(), &StockDividendParams{
		TSCode: "600000.SH",
		Fields: StockDividendFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,end_date,ann_date,div_proc,stk_div,stk_bo_rate,stk_co_rate,cash_div,cash_div_tax,record_date,ex_date,pay_date,div_listdate,imp_ann_date,base_date,base_share"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDividendItem{
		TSCode:      "ts_code",
		EndDate:     "end_date",
		AnnDate:     "ann_date",
		DivProc:     "div_proc",
		StkDiv:      5.5,
		StkBoRate:   6.5,
		StkCoRate:   7.5,
		CashDiv:     8.5,
		CashDivTax:  9.5,
		RecordDate:  "record_date",
		ExDate:      "ex_date",
		PayDate:     "pay_date",
		DivListdate: "div_listdate",
		ImpAnnDate:  "imp_ann_date",
		BaseDate:    "base_date",
		BaseShare:   16.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDividendAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.Dividend(context.Background(), &StockDividendParams{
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

func TestStockDividendWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.Dividend(context.Background(), &StockDividendParams{
		TSCode: "600000.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDividendAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.Dividend(context.Background(), &StockDividendParams{
		TSCode:     "600000.SH",
		AnnDate:    "20180502",
		RecordDate: "20180510",
		ExDate:     "20180511",
		ImpAnnDate: "20180515",
		DivProc:    "预案",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":      "600000.SH",
		"ann_date":     "20180502",
		"record_date":  "20180510",
		"ex_date":      "20180511",
		"imp_ann_date": "20180515",
		"div_proc":     "预案",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDividendInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDividendParams
	}{
		{"no parameter", nil},
		{"ts_code without suffix", &StockDividendParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockDividendParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockDividendParams{TSCode: "600000.SH, 600036.SH"}},
		{"ann_date with dashes", &StockDividendParams{TSCode: "600000.SH", AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &StockDividendParams{TSCode: "600000.SH", AnnDate: "20180532"}},
		{"ann_date before the first date", &StockDividendParams{TSCode: "600000.SH", AnnDate: "19991231"}},
		{"record_date with dashes", &StockDividendParams{TSCode: "600000.SH", RecordDate: "2018-05-02"}},
		{"record_date out of the calendar", &StockDividendParams{TSCode: "600000.SH", RecordDate: "20180532"}},
		{"record_date before the first date", &StockDividendParams{TSCode: "600000.SH", RecordDate: "19991231"}},
		{"ex_date with dashes", &StockDividendParams{TSCode: "600000.SH", ExDate: "2018-05-02"}},
		{"ex_date out of the calendar", &StockDividendParams{TSCode: "600000.SH", ExDate: "20180532"}},
		{"ex_date before the first date", &StockDividendParams{TSCode: "600000.SH", ExDate: "19991231"}},
		{"imp_ann_date with dashes", &StockDividendParams{TSCode: "600000.SH", ImpAnnDate: "2018-05-02"}},
		{"imp_ann_date out of the calendar", &StockDividendParams{TSCode: "600000.SH", ImpAnnDate: "20180532"}},
		{"imp_ann_date before the first date", &StockDividendParams{TSCode: "600000.SH", ImpAnnDate: "19991231"}},
		{"unknown field", &StockDividendParams{TSCode: "600000.SH", Fields: []string{StockDividendFieldTSCode, "gross_margin"}}},
		{"empty field", &StockDividendParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.Dividend(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDividendInvalidRequestOption(t *testing.T) {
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

	params := &StockDividendParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.Dividend(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDividendDoesNotPaginate(t *testing.T) {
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

	if _, err := api.Dividend(context.Background(), &StockDividendParams{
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

func TestStockDividendDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","stk_div"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.Dividend(context.Background(), &StockDividendParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDividendParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDividendParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDividendParams{
				TSCode:     "600000.SH",
				AnnDate:    "20180502",
				RecordDate: "20180510",
				ExDate:     "20180511",
				ImpAnnDate: "20180515",
				DivProc:    "预案",
			},
			want: `{"ts_code":"600000.SH","ann_date":"20180502","record_date":"20180510","ex_date":"20180511","imp_ann_date":"20180515","div_proc":"预案"}`,
		},
		{
			name:   "no parameter",
			params: StockDividendParams{},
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
