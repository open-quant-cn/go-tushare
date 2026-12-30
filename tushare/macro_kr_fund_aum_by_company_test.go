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

func TestKRFundAUMByCompany(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","value_type","investment_region","cis_type","under_fiduciary_mgmt"],"items":[["20261104","AUM","ALL","ALL",6953.0],["20261104","NAV","ALL","ALL",19070.0]]}}`))
	})

	items, err := api.KRFundAUMByCompany(context.Background(), &KRFundAUMByCompanyParams{
		TradeDate: "20261104",
		Fields: []string{
			KRFundAUMByCompanyFieldTradeDate,
			KRFundAUMByCompanyFieldValueType,
			KRFundAUMByCompanyFieldInvestmentRegion,
			KRFundAUMByCompanyFieldCisType,
			KRFundAUMByCompanyFieldUnderFiduciaryMgmt,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_aum_amc_kofia" {
		t.Fatalf("expected api_name %q, got %v", "fund_aum_amc_kofia", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,value_type,investment_region,cis_type,under_fiduciary_mgmt" {
		t.Fatalf("expected fields %q, got %v", "trade_date,value_type,investment_region,cis_type,under_fiduciary_mgmt", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20261104" {
		t.Fatalf("expected trade_date %q, got %v", "20261104", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20261104" {
		t.Errorf("expected trade_date %q, got %q", "20261104", first.TradeDate)
	}
	if first.ValueType != "AUM" {
		t.Errorf("expected value_type %q, got %q", "AUM", first.ValueType)
	}
	if first.InvestmentRegion != "ALL" {
		t.Errorf("expected investment_region %q, got %q", "ALL", first.InvestmentRegion)
	}
	if first.CisType != "ALL" {
		t.Errorf("expected cis_type %q, got %q", "ALL", first.CisType)
	}
	if first.UnderFiduciaryMgmt != 6953.0 {
		t.Errorf("expected under_fiduciary_mgmt %v, got %v", 6953.0, first.UnderFiduciaryMgmt)
	}

	second := items[1]
	if second.TradeDate != "20261104" {
		t.Errorf("expected trade_date %q, got %q", "20261104", second.TradeDate)
	}
	if second.ValueType != "NAV" {
		t.Errorf("expected value_type %q, got %q", "NAV", second.ValueType)
	}
	if second.InvestmentRegion != "ALL" {
		t.Errorf("expected investment_region %q, got %q", "ALL", second.InvestmentRegion)
	}
	if second.CisType != "ALL" {
		t.Errorf("expected cis_type %q, got %q", "ALL", second.CisType)
	}
	if second.UnderFiduciaryMgmt != 19070.0 {
		t.Errorf("expected under_fiduciary_mgmt %v, got %v", 19070.0, second.UnderFiduciaryMgmt)
	}
}

func TestKRFundAUMByCompanyAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","value_type","investment_region","cis_type","public_private","company_name","securities_equity","securities_hybrid_equity","securities_hybrid_bond","securities_bond","securities_fund_of_funds","short_term_finance","derivatives","real_estate","special_asset","hybrid_asset","pef","other_discretionary","total","under_fiduciary_mgmt","change_prev_day","change_prev_year"],"items":[["trade_date","value_type","investment_region","cis_type","public_private","company_name",7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5]]}}`))
	})

	items, err := api.KRFundAUMByCompany(context.Background(), &KRFundAUMByCompanyParams{
		TradeDate: "20261104",
		Fields:    KrFundAUMByCompanyFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,value_type,investment_region,cis_type,public_private,company_name,securities_equity,securities_hybrid_equity,securities_hybrid_bond,securities_bond,securities_fund_of_funds,short_term_finance,derivatives,real_estate,special_asset,hybrid_asset,pef,other_discretionary,total,under_fiduciary_mgmt,change_prev_day,change_prev_year"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &KRFundAUMByCompanyItem{
		TradeDate:              "trade_date",
		ValueType:              "value_type",
		InvestmentRegion:       "investment_region",
		CisType:                "cis_type",
		PublicPrivate:          "public_private",
		CompanyName:            "company_name",
		SecuritiesEquity:       7.5,
		SecuritiesHybridEquity: 8.5,
		SecuritiesHybridBond:   9.5,
		SecuritiesBond:         10.5,
		SecuritiesFundOfFunds:  11.5,
		ShortTermFinance:       12.5,
		Derivatives:            13.5,
		RealEstate:             14.5,
		SpecialAsset:           15.5,
		HybridAsset:            16.5,
		Pef:                    17.5,
		OtherDiscretionary:     18.5,
		Total:                  19.5,
		UnderFiduciaryMgmt:     20.5,
		ChangePrevDay:          21.5,
		ChangePrevYear:         22.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestKRFundAUMByCompanyAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.KRFundAUMByCompany(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestKRFundAUMByCompanyWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.KRFundAUMByCompany(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestKRFundAUMByCompanyAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.KRFundAUMByCompany(context.Background(), &KRFundAUMByCompanyParams{
		TradeDate: "20261104",
		StartDate: "20260101",
		EndDate:   "20261104",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20261104",
		"start_date": "20260101",
		"end_date":   "20261104",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestKRFundAUMByCompanyInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *KRFundAUMByCompanyParams
	}{
		{"trade_date with dashes", &KRFundAUMByCompanyParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &KRFundAUMByCompanyParams{TradeDate: "20180532"}},
		{"start_date with dashes", &KRFundAUMByCompanyParams{TradeDate: "20261104", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &KRFundAUMByCompanyParams{TradeDate: "20261104", StartDate: "20180532"}},
		{"end_date with dashes", &KRFundAUMByCompanyParams{TradeDate: "20261104", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &KRFundAUMByCompanyParams{TradeDate: "20261104", EndDate: "20180532"}},
		{"unknown field", &KRFundAUMByCompanyParams{TradeDate: "20261104", Fields: []string{KRFundAUMByCompanyFieldTradeDate, "gross_margin"}}},
		{"empty field", &KRFundAUMByCompanyParams{TradeDate: "20261104", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KRFundAUMByCompany(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKRFundAUMByCompanyInvalidRequestOption(t *testing.T) {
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

	params := &KRFundAUMByCompanyParams{
		TradeDate: "20261104",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KRFundAUMByCompany(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKRFundAUMByCompanyDoesNotPaginate(t *testing.T) {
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

	if _, err := api.KRFundAUMByCompany(context.Background(), &KRFundAUMByCompanyParams{
		TradeDate: "20261104",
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

func TestKRFundAUMByCompanyDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","securities_equity"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.KRFundAUMByCompany(context.Background(), &KRFundAUMByCompanyParams{
		TradeDate: "20261104",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestKRFundAUMByCompanyParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params KRFundAUMByCompanyParams
		want   string
	}{
		{
			name: "every parameter",
			params: KRFundAUMByCompanyParams{
				TradeDate: "20261104",
				StartDate: "20260101",
				EndDate:   "20261104",
			},
			want: `{"trade_date":"20261104","start_date":"20260101","end_date":"20261104"}`,
		},
		{
			name:   "no parameter",
			params: KRFundAUMByCompanyParams{},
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
