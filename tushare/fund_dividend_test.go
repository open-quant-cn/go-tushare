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

func TestFundDividend(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","imp_anndate","base_date","div_proc","record_date","ex_date","pay_date","div_cash","base_unit","ear_distr","ear_amount"],"items":[["161618.OF","20181018","20181018","20180928","实施","20181022","20181022","20181024",0.017,14982.274,5018943.83,0.0],["161619.OF","20181018","20181018","20180928","实施","20181022","20181022","20181024",0.015,2894.7015,823800.02,0.0]]}}`))
	})

	items, err := api.Dividend(context.Background(), &FundDividendParams{
		AnnDate: "20181018",
		Fields: []string{
			FundDividendFieldTSCode,
			FundDividendFieldAnnDate,
			FundDividendFieldImpAnndate,
			FundDividendFieldBaseDate,
			FundDividendFieldDivProc,
			FundDividendFieldRecordDate,
			FundDividendFieldExDate,
			FundDividendFieldPayDate,
			FundDividendFieldDivCash,
			FundDividendFieldBaseUnit,
			FundDividendFieldEarDistr,
			FundDividendFieldEarAmount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_div" {
		t.Fatalf("expected api_name %q, got %v", "fund_div", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,imp_anndate,base_date,div_proc,record_date,ex_date,pay_date,div_cash,base_unit,ear_distr,ear_amount" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,imp_anndate,base_date,div_proc,record_date,ex_date,pay_date,div_cash,base_unit,ear_distr,ear_amount", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ann_date"]; got != "20181018" {
		t.Fatalf("expected ann_date %q, got %v", "20181018", got)
	}

	if _, ok := params["ex_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "161618.OF" {
		t.Errorf("expected ts_code %q, got %q", "161618.OF", first.TSCode)
	}
	if first.AnnDate != "20181018" {
		t.Errorf("expected ann_date %q, got %q", "20181018", first.AnnDate)
	}
	if first.ImpAnndate != "20181018" {
		t.Errorf("expected imp_anndate %q, got %q", "20181018", first.ImpAnndate)
	}
	if first.BaseDate != "20180928" {
		t.Errorf("expected base_date %q, got %q", "20180928", first.BaseDate)
	}
	if first.DivProc != "实施" {
		t.Errorf("expected div_proc %q, got %q", "实施", first.DivProc)
	}
	if first.RecordDate != "20181022" {
		t.Errorf("expected record_date %q, got %q", "20181022", first.RecordDate)
	}
	if first.ExDate != "20181022" {
		t.Errorf("expected ex_date %q, got %q", "20181022", first.ExDate)
	}
	if first.PayDate != "20181024" {
		t.Errorf("expected pay_date %q, got %q", "20181024", first.PayDate)
	}
	if first.DivCash != 0.017 {
		t.Errorf("expected div_cash %v, got %v", 0.017, first.DivCash)
	}
	if first.BaseUnit != 14982.274 {
		t.Errorf("expected base_unit %v, got %v", 14982.274, first.BaseUnit)
	}
	if first.EarDistr != 5018943.83 {
		t.Errorf("expected ear_distr %v, got %v", 5018943.83, first.EarDistr)
	}
	if first.EarAmount != 0.0 {
		t.Errorf("expected ear_amount %v, got %v", 0.0, first.EarAmount)
	}

	second := items[1]
	if second.TSCode != "161619.OF" {
		t.Errorf("expected ts_code %q, got %q", "161619.OF", second.TSCode)
	}
	if second.AnnDate != "20181018" {
		t.Errorf("expected ann_date %q, got %q", "20181018", second.AnnDate)
	}
	if second.ImpAnndate != "20181018" {
		t.Errorf("expected imp_anndate %q, got %q", "20181018", second.ImpAnndate)
	}
	if second.BaseDate != "20180928" {
		t.Errorf("expected base_date %q, got %q", "20180928", second.BaseDate)
	}
	if second.DivProc != "实施" {
		t.Errorf("expected div_proc %q, got %q", "实施", second.DivProc)
	}
	if second.RecordDate != "20181022" {
		t.Errorf("expected record_date %q, got %q", "20181022", second.RecordDate)
	}
	if second.ExDate != "20181022" {
		t.Errorf("expected ex_date %q, got %q", "20181022", second.ExDate)
	}
	if second.PayDate != "20181024" {
		t.Errorf("expected pay_date %q, got %q", "20181024", second.PayDate)
	}
	if second.DivCash != 0.015 {
		t.Errorf("expected div_cash %v, got %v", 0.015, second.DivCash)
	}
	if second.BaseUnit != 2894.7015 {
		t.Errorf("expected base_unit %v, got %v", 2894.7015, second.BaseUnit)
	}
	if second.EarDistr != 823800.02 {
		t.Errorf("expected ear_distr %v, got %v", 823800.02, second.EarDistr)
	}
	if second.EarAmount != 0.0 {
		t.Errorf("expected ear_amount %v, got %v", 0.0, second.EarAmount)
	}
}

func TestFundDividendAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","imp_anndate","base_date","div_proc","record_date","ex_date","pay_date","earpay_date","net_ex_date","div_cash","base_unit","ear_distr","ear_amount","account_date","base_year"],"items":[["ts_code","ann_date","imp_anndate","base_date","div_proc","record_date","ex_date","pay_date","earpay_date","net_ex_date",11.5,12.5,13.5,14.5,"account_date","base_year"]]}}`))
	})

	items, err := api.Dividend(context.Background(), &FundDividendParams{
		AnnDate: "20181018",
		Fields:  FundDividendFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,imp_anndate,base_date,div_proc,record_date,ex_date,pay_date,earpay_date,net_ex_date,div_cash,base_unit,ear_distr,ear_amount,account_date,base_year"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundDividendItem{
		TSCode:      "ts_code",
		AnnDate:     "ann_date",
		ImpAnndate:  "imp_anndate",
		BaseDate:    "base_date",
		DivProc:     "div_proc",
		RecordDate:  "record_date",
		ExDate:      "ex_date",
		PayDate:     "pay_date",
		EarpayDate:  "earpay_date",
		NetExDate:   "net_ex_date",
		DivCash:     11.5,
		BaseUnit:    12.5,
		EarDistr:    13.5,
		EarAmount:   14.5,
		AccountDate: "account_date",
		BaseYear:    "base_year",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundDividendAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.Dividend(context.Background(), &FundDividendParams{
		AnnDate: "20181018",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundDividendWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.Dividend(context.Background(), &FundDividendParams{
		AnnDate: "20181018",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundDividendAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.Dividend(context.Background(), &FundDividendParams{
		AnnDate: "20181018",
		ExDate:  "20181022",
		PayDate: "20181024",
		TSCode:  "161618.OF",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ann_date": "20181018",
		"ex_date":  "20181022",
		"pay_date": "20181024",
		"ts_code":  "161618.OF",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundDividendInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundDividendParams
	}{
		{"no parameter", nil},
		{"ann_date with dashes", &FundDividendParams{AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &FundDividendParams{AnnDate: "20180532"}},
		{"ex_date with dashes", &FundDividendParams{AnnDate: "20181018", ExDate: "2018-05-02"}},
		{"ex_date out of the calendar", &FundDividendParams{AnnDate: "20181018", ExDate: "20180532"}},
		{"pay_date with dashes", &FundDividendParams{AnnDate: "20181018", PayDate: "2018-05-02"}},
		{"pay_date out of the calendar", &FundDividendParams{AnnDate: "20181018", PayDate: "20180532"}},
		{"unknown field", &FundDividendParams{AnnDate: "20181018", Fields: []string{FundDividendFieldTSCode, "gross_margin"}}},
		{"empty field", &FundDividendParams{AnnDate: "20181018", Fields: []string{""}}},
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

func TestFundDividendInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &FundDividendParams{
		AnnDate: "20181018",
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

func TestFundDividendDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.Dividend(context.Background(), &FundDividendParams{
		AnnDate: "20181018",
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

func TestFundDividendDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","div_cash"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.Dividend(context.Background(), &FundDividendParams{
		AnnDate: "20181018",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundDividendParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundDividendParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundDividendParams{
				AnnDate: "20181018",
				ExDate:  "20181022",
				PayDate: "20181024",
				TSCode:  "161618.OF",
			},
			want: `{"ann_date":"20181018","ex_date":"20181022","pay_date":"20181024","ts_code":"161618.OF"}`,
		},
		{
			name:   "no parameter",
			params: FundDividendParams{},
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
