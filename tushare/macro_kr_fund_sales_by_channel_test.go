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

func TestKRFundSalesByChannel(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","public_private","fund_type","securities_data","securities_ratio"],"items":[["20260930","ALL","Securities",5908.0,19.62],["20260930","Private","Securities",18.0,90.0]]}}`))
	})

	items, err := api.KRFundSalesByChannel(context.Background(), &KRFundSalesByChannelParams{
		TradeDate: "20260930",
		Fields: []string{
			KRFundSalesByChannelFieldTradeDate,
			KRFundSalesByChannelFieldPublicPrivate,
			KRFundSalesByChannelFieldFundType,
			KRFundSalesByChannelFieldSecuritiesData,
			KRFundSalesByChannelFieldSecuritiesRatio,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_sales_kofia" {
		t.Fatalf("expected api_name %q, got %v", "fund_sales_kofia", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,public_private,fund_type,securities_data,securities_ratio" {
		t.Fatalf("expected fields %q, got %v", "trade_date,public_private,fund_type,securities_data,securities_ratio", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20260930" {
		t.Fatalf("expected trade_date %q, got %v", "20260930", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20260930" {
		t.Errorf("expected trade_date %q, got %q", "20260930", first.TradeDate)
	}
	if first.PublicPrivate != "ALL" {
		t.Errorf("expected public_private %q, got %q", "ALL", first.PublicPrivate)
	}
	if first.FundType != "Securities" {
		t.Errorf("expected fund_type %q, got %q", "Securities", first.FundType)
	}
	if first.SecuritiesData != 5908.0 {
		t.Errorf("expected securities_data %v, got %v", 5908.0, first.SecuritiesData)
	}
	if first.SecuritiesRatio != 19.62 {
		t.Errorf("expected securities_ratio %v, got %v", 19.62, first.SecuritiesRatio)
	}

	second := items[1]
	if second.TradeDate != "20260930" {
		t.Errorf("expected trade_date %q, got %q", "20260930", second.TradeDate)
	}
	if second.PublicPrivate != "Private" {
		t.Errorf("expected public_private %q, got %q", "Private", second.PublicPrivate)
	}
	if second.FundType != "Securities" {
		t.Errorf("expected fund_type %q, got %q", "Securities", second.FundType)
	}
	if second.SecuritiesData != 18.0 {
		t.Errorf("expected securities_data %v, got %v", 18.0, second.SecuritiesData)
	}
	if second.SecuritiesRatio != 90.0 {
		t.Errorf("expected securities_ratio %v, got %v", 90.0, second.SecuritiesRatio)
	}
}

func TestKRFundSalesByChannelAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","value_type","investment_region","cis_type","public_private","fund_type","securities_data","securities_ratio","bank_data","bank_ratio","insurance_data","insurance_ratio","others_data","others_ratio","total"],"items":[["trade_date","value_type","investment_region","cis_type","public_private","fund_type",7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5]]}}`))
	})

	items, err := api.KRFundSalesByChannel(context.Background(), &KRFundSalesByChannelParams{
		TradeDate: "20260930",
		Fields:    KrFundSalesByChannelFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,value_type,investment_region,cis_type,public_private,fund_type,securities_data,securities_ratio,bank_data,bank_ratio,insurance_data,insurance_ratio,others_data,others_ratio,total"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &KRFundSalesByChannelItem{
		TradeDate:        "trade_date",
		ValueType:        "value_type",
		InvestmentRegion: "investment_region",
		CisType:          "cis_type",
		PublicPrivate:    "public_private",
		FundType:         "fund_type",
		SecuritiesData:   7.5,
		SecuritiesRatio:  8.5,
		BankData:         9.5,
		BankRatio:        10.5,
		InsuranceData:    11.5,
		InsuranceRatio:   12.5,
		OthersData:       13.5,
		OthersRatio:      14.5,
		Total:            15.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestKRFundSalesByChannelAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.KRFundSalesByChannel(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestKRFundSalesByChannelWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.KRFundSalesByChannel(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestKRFundSalesByChannelAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.KRFundSalesByChannel(context.Background(), &KRFundSalesByChannelParams{
		TradeDate: "20260930",
		StartDate: "20260101",
		EndDate:   "20260930",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20260930",
		"start_date": "20260101",
		"end_date":   "20260930",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestKRFundSalesByChannelInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *KRFundSalesByChannelParams
	}{
		{"trade_date with dashes", &KRFundSalesByChannelParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &KRFundSalesByChannelParams{TradeDate: "20180532"}},
		{"start_date with dashes", &KRFundSalesByChannelParams{TradeDate: "20260930", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &KRFundSalesByChannelParams{TradeDate: "20260930", StartDate: "20180532"}},
		{"end_date with dashes", &KRFundSalesByChannelParams{TradeDate: "20260930", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &KRFundSalesByChannelParams{TradeDate: "20260930", EndDate: "20180532"}},
		{"unknown field", &KRFundSalesByChannelParams{TradeDate: "20260930", Fields: []string{KRFundSalesByChannelFieldTradeDate, "gross_margin"}}},
		{"empty field", &KRFundSalesByChannelParams{TradeDate: "20260930", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KRFundSalesByChannel(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKRFundSalesByChannelInvalidRequestOption(t *testing.T) {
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

	params := &KRFundSalesByChannelParams{
		TradeDate: "20260930",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KRFundSalesByChannel(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKRFundSalesByChannelDoesNotPaginate(t *testing.T) {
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

	if _, err := api.KRFundSalesByChannel(context.Background(), &KRFundSalesByChannelParams{
		TradeDate: "20260930",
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

func TestKRFundSalesByChannelDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","securities_data"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.KRFundSalesByChannel(context.Background(), &KRFundSalesByChannelParams{
		TradeDate: "20260930",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestKRFundSalesByChannelParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params KRFundSalesByChannelParams
		want   string
	}{
		{
			name: "every parameter",
			params: KRFundSalesByChannelParams{
				TradeDate: "20260930",
				StartDate: "20260101",
				EndDate:   "20260930",
			},
			want: `{"trade_date":"20260930","start_date":"20260101","end_date":"20260930"}`,
		},
		{
			name:   "no parameter",
			params: KRFundSalesByChannelParams{},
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
