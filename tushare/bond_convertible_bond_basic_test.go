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

func TestConvertibleBondBasic(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","bond_short_name","stk_code","stk_short_name","list_date","delist_date"],"items":[["125002.SZ","万科转债","000002.SZ","万科Ａ","2002-06-28","2004-04-30"],["125009.SZ","宝安转券","000009.SZ","中国宝安","1993-02-10","1996-01-01"]]}}`))
	})

	items, err := api.ConvertibleBondBasic(context.Background(), &ConvertibleBondBasicParams{
		TSCode: "125002.SZ",
		Fields: []string{
			ConvertibleBondBasicFieldTSCode,
			ConvertibleBondBasicFieldBondShortName,
			ConvertibleBondBasicFieldStkCode,
			ConvertibleBondBasicFieldStkShortName,
			ConvertibleBondBasicFieldListDate,
			ConvertibleBondBasicFieldDelistDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cb_basic" {
		t.Fatalf("expected api_name %q, got %v", "cb_basic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,bond_short_name,stk_code,stk_short_name,list_date,delist_date" {
		t.Fatalf("expected fields %q, got %v", "ts_code,bond_short_name,stk_code,stk_short_name,list_date,delist_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "125002.SZ" {
		t.Fatalf("expected ts_code %q, got %v", "125002.SZ", got)
	}

	if _, ok := params["list_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "125002.SZ" {
		t.Errorf("expected ts_code %q, got %q", "125002.SZ", first.TSCode)
	}
	if first.BondShortName != "万科转债" {
		t.Errorf("expected bond_short_name %q, got %q", "万科转债", first.BondShortName)
	}
	if first.StkCode != "000002.SZ" {
		t.Errorf("expected stk_code %q, got %q", "000002.SZ", first.StkCode)
	}
	if first.StkShortName != "万科Ａ" {
		t.Errorf("expected stk_short_name %q, got %q", "万科Ａ", first.StkShortName)
	}
	if first.ListDate != "2002-06-28" {
		t.Errorf("expected list_date %q, got %q", "2002-06-28", first.ListDate)
	}
	if first.DelistDate != "2004-04-30" {
		t.Errorf("expected delist_date %q, got %q", "2004-04-30", first.DelistDate)
	}

	second := items[1]
	if second.TSCode != "125009.SZ" {
		t.Errorf("expected ts_code %q, got %q", "125009.SZ", second.TSCode)
	}
	if second.BondShortName != "宝安转券" {
		t.Errorf("expected bond_short_name %q, got %q", "宝安转券", second.BondShortName)
	}
	if second.StkCode != "000009.SZ" {
		t.Errorf("expected stk_code %q, got %q", "000009.SZ", second.StkCode)
	}
	if second.StkShortName != "中国宝安" {
		t.Errorf("expected stk_short_name %q, got %q", "中国宝安", second.StkShortName)
	}
	if second.ListDate != "1993-02-10" {
		t.Errorf("expected list_date %q, got %q", "1993-02-10", second.ListDate)
	}
	if second.DelistDate != "1996-01-01" {
		t.Errorf("expected delist_date %q, got %q", "1996-01-01", second.DelistDate)
	}
}

func TestConvertibleBondBasicAllFields(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","bond_full_name","bond_short_name","cb_code","cb_type","stk_code","stk_short_name","maturity","par","issue_price","issue_size","remain_size","value_date","maturity_date","rate_type","coupon_rate","add_rate","pay_per_year","list_date","delist_date","exchange","conv_start_date","conv_end_date","conv_stop_date","first_conv_price","conv_price","rate_clause","put_clause","maturity_call_price","maturity_put_price","call_clause","reset_clause","conv_clause","guarantor","guarantee_type","issue_rating","newest_rating","rating_comp"],"items":[["ts_code","bond_full_name","bond_short_name","cb_code","cb_type","stk_code","stk_short_name",8.5,9.5,10.5,11.5,12.5,"value_date","maturity_date","rate_type",16.5,17.5,18,"list_date","delist_date","exchange","conv_start_date","conv_end_date","conv_stop_date",25.5,26.5,"rate_clause","put_clause",29.5,30.5,"call_clause","reset_clause","conv_clause","guarantor","guarantee_type","issue_rating","newest_rating","rating_comp"]]}}`))
	})

	items, err := api.ConvertibleBondBasic(context.Background(), &ConvertibleBondBasicParams{
		TSCode: "125002.SZ",
		Fields: convertibleBondBasicFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,bond_full_name,bond_short_name,cb_code,cb_type,stk_code,stk_short_name,maturity,par,issue_price,issue_size,remain_size,value_date,maturity_date,rate_type,coupon_rate,add_rate,pay_per_year,list_date,delist_date,exchange,conv_start_date,conv_end_date,conv_stop_date,first_conv_price,conv_price,rate_clause,put_clause,maturity_call_price,maturity_put_price,call_clause,reset_clause,conv_clause,guarantor,guarantee_type,issue_rating,newest_rating,rating_comp"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &ConvertibleBondBasicItem{
		TSCode:            "ts_code",
		BondFullName:      "bond_full_name",
		BondShortName:     "bond_short_name",
		CbCode:            "cb_code",
		CbType:            "cb_type",
		StkCode:           "stk_code",
		StkShortName:      "stk_short_name",
		Maturity:          8.5,
		Par:               9.5,
		IssuePrice:        10.5,
		IssueSize:         11.5,
		RemainSize:        12.5,
		ValueDate:         "value_date",
		MaturityDate:      "maturity_date",
		RateType:          "rate_type",
		CouponRate:        16.5,
		AddRate:           17.5,
		PayPerYear:        18,
		ListDate:          "list_date",
		DelistDate:        "delist_date",
		Exchange:          "exchange",
		ConvStartDate:     "conv_start_date",
		ConvEndDate:       "conv_end_date",
		ConvStopDate:      "conv_stop_date",
		FirstConvPrice:    25.5,
		ConvPrice:         26.5,
		RateClause:        "rate_clause",
		PutClause:         "put_clause",
		MaturityCallPrice: 29.5,
		MaturityPutPrice:  30.5,
		CallClause:        "call_clause",
		ResetClause:       "reset_clause",
		ConvClause:        "conv_clause",
		Guarantor:         "guarantor",
		GuaranteeType:     "guarantee_type",
		IssueRating:       "issue_rating",
		NewestRating:      "newest_rating",
		RatingComp:        "rating_comp",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestConvertibleBondBasicAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ConvertibleBondBasic(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestConvertibleBondBasicWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ConvertibleBondBasic(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestConvertibleBondBasicAllParams(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ConvertibleBondBasic(context.Background(), &ConvertibleBondBasicParams{
		TSCode:   "125002.SZ",
		ListDate: "20020628",
		Exchange: "SSE",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":   "125002.SZ",
		"list_date": "20020628",
		"exchange":  "SSE",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestConvertibleBondBasicInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *ConvertibleBondBasicParams
	}{
		{"ts_code without suffix", &ConvertibleBondBasicParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &ConvertibleBondBasicParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &ConvertibleBondBasicParams{TSCode: "600000.SH, 600036.SH"}},
		{"list_date with dashes", &ConvertibleBondBasicParams{TSCode: "125002.SZ", ListDate: "2018-05-02"}},
		{"list_date out of the calendar", &ConvertibleBondBasicParams{TSCode: "125002.SZ", ListDate: "20180532"}},
		{"unknown field", &ConvertibleBondBasicParams{TSCode: "125002.SZ", Fields: []string{ConvertibleBondBasicFieldTSCode, "gross_margin"}}},
		{"empty field", &ConvertibleBondBasicParams{TSCode: "125002.SZ", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondBasic(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondBasicInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &ConvertibleBondBasicParams{
		TSCode: "125002.SZ",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondBasic(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondBasicDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.ConvertibleBondBasic(context.Background(), &ConvertibleBondBasicParams{
		TSCode: "125002.SZ",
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

func TestConvertibleBondBasicDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","maturity"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ConvertibleBondBasic(context.Background(), &ConvertibleBondBasicParams{
		TSCode: "125002.SZ",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestConvertibleBondBasicParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params ConvertibleBondBasicParams
		want   string
	}{
		{
			name: "every parameter",
			params: ConvertibleBondBasicParams{
				TSCode:   "125002.SZ",
				ListDate: "20020628",
				Exchange: "SSE",
			},
			want: `{"ts_code":"125002.SZ","list_date":"20020628","exchange":"SSE"}`,
		},
		{
			name:   "no parameter",
			params: ConvertibleBondBasicParams{},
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
