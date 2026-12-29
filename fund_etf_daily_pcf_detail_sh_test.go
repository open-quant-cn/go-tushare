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

func TestFundETFDailyPCFDetailSH(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ann_date","trade_date","ts_code","pre_cash_component","navpercu","nav"],"items":[["20261116","20261113","510130.SH","10073.26","2707984.26",6.77],["20261116","20261113","510100.SH","-1895.33","2566994.67",2.8522]]}}`))
	})

	items, err := api.ETFDailyPCFDetailSH(context.Background(), &FundETFDailyPCFDetailSHParams{
		TSCode: "510130.SH",
		Fields: []string{
			FundETFDailyPCFDetailSHFieldAnnDate,
			FundETFDailyPCFDetailSHFieldTradeDate,
			FundETFDailyPCFDetailSHFieldTSCode,
			FundETFDailyPCFDetailSHFieldPreCashComponent,
			FundETFDailyPCFDetailSHFieldNavpercu,
			FundETFDailyPCFDetailSHFieldNav,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "etf_bs_sh_detail" {
		t.Fatalf("expected api_name %q, got %v", "etf_bs_sh_detail", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ann_date,trade_date,ts_code,pre_cash_component,navpercu,nav" {
		t.Fatalf("expected fields %q, got %v", "ann_date,trade_date,ts_code,pre_cash_component,navpercu,nav", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "510130.SH" {
		t.Fatalf("expected ts_code %q, got %v", "510130.SH", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.AnnDate != "20261116" {
		t.Errorf("expected ann_date %q, got %q", "20261116", first.AnnDate)
	}
	if first.TradeDate != "20261113" {
		t.Errorf("expected trade_date %q, got %q", "20261113", first.TradeDate)
	}
	if first.TSCode != "510130.SH" {
		t.Errorf("expected ts_code %q, got %q", "510130.SH", first.TSCode)
	}
	if first.PreCashComponent != "10073.26" {
		t.Errorf("expected pre_cash_component %q, got %q", "10073.26", first.PreCashComponent)
	}
	if first.Navpercu != "2707984.26" {
		t.Errorf("expected navpercu %q, got %q", "2707984.26", first.Navpercu)
	}
	if first.Nav != 6.77 {
		t.Errorf("expected nav %v, got %v", 6.77, first.Nav)
	}

	second := items[1]
	if second.AnnDate != "20261116" {
		t.Errorf("expected ann_date %q, got %q", "20261116", second.AnnDate)
	}
	if second.TradeDate != "20261113" {
		t.Errorf("expected trade_date %q, got %q", "20261113", second.TradeDate)
	}
	if second.TSCode != "510100.SH" {
		t.Errorf("expected ts_code %q, got %q", "510100.SH", second.TSCode)
	}
	if second.PreCashComponent != "-1895.33" {
		t.Errorf("expected pre_cash_component %q, got %q", "-1895.33", second.PreCashComponent)
	}
	if second.Navpercu != "2566994.67" {
		t.Errorf("expected navpercu %q, got %q", "2566994.67", second.Navpercu)
	}
	if second.Nav != 2.8522 {
		t.Errorf("expected nav %v, got %v", 2.8522, second.Nav)
	}
}

func TestFundETFDailyPCFDetailSHAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ann_date","trade_date","ts_code","etf_name","comp_name","pre_cash_component","navpercu","nav","estimated_cash_component","max_cash_ratio","creation_limit","redemption_limit","publish_iopv","creation_redemption_unit","creation_redemption","etf_class"],"items":[["ann_date","trade_date","ts_code","etf_name","comp_name","pre_cash_component","navpercu",8.5,9.5,10.5,"creation_limit","redemption_limit","publish_iopv",14,"creation_redemption","etf_class"]]}}`))
	})

	items, err := api.ETFDailyPCFDetailSH(context.Background(), &FundETFDailyPCFDetailSHParams{
		TSCode: "510130.SH",
		Fields: fundETFDailyPCFDetailSHFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ann_date,trade_date,ts_code,etf_name,comp_name,pre_cash_component,navpercu,nav,estimated_cash_component,max_cash_ratio,creation_limit,redemption_limit,publish_iopv,creation_redemption_unit,creation_redemption,etf_class"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundETFDailyPCFDetailSHItem{
		AnnDate:                "ann_date",
		TradeDate:              "trade_date",
		TSCode:                 "ts_code",
		EtfName:                "etf_name",
		CompName:               "comp_name",
		PreCashComponent:       "pre_cash_component",
		Navpercu:               "navpercu",
		Nav:                    8.5,
		EstimatedCashComponent: 9.5,
		MaxCashRatio:           10.5,
		CreationLimit:          "creation_limit",
		RedemptionLimit:        "redemption_limit",
		PublishIopv:            "publish_iopv",
		CreationRedemptionUnit: 14,
		CreationRedemption:     "creation_redemption",
		EtfClass:               "etf_class",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundETFDailyPCFDetailSHAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ETFDailyPCFDetailSH(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundETFDailyPCFDetailSHWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ETFDailyPCFDetailSH(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundETFDailyPCFDetailSHAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ETFDailyPCFDetailSH(context.Background(), &FundETFDailyPCFDetailSHParams{
		TradeDate: "20261113",
		TSCode:    "510130.SH",
		StartDate: "20260101",
		EndDate:   "20261113",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20261113",
		"ts_code":    "510130.SH",
		"start_date": "20260101",
		"end_date":   "20261113",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundETFDailyPCFDetailSHInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundETFDailyPCFDetailSHParams
	}{
		{"trade_date with dashes", &FundETFDailyPCFDetailSHParams{TSCode: "510130.SH", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &FundETFDailyPCFDetailSHParams{TSCode: "510130.SH", TradeDate: "20180532"}},
		{"ts_code without suffix", &FundETFDailyPCFDetailSHParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &FundETFDailyPCFDetailSHParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &FundETFDailyPCFDetailSHParams{TSCode: "600000.SH, 600036.SH"}},
		{"start_date with dashes", &FundETFDailyPCFDetailSHParams{TSCode: "510130.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &FundETFDailyPCFDetailSHParams{TSCode: "510130.SH", StartDate: "20180532"}},
		{"end_date with dashes", &FundETFDailyPCFDetailSHParams{TSCode: "510130.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &FundETFDailyPCFDetailSHParams{TSCode: "510130.SH", EndDate: "20180532"}},
		{"unknown field", &FundETFDailyPCFDetailSHParams{TSCode: "510130.SH", Fields: []string{FundETFDailyPCFDetailSHFieldAnnDate, "gross_margin"}}},
		{"empty field", &FundETFDailyPCFDetailSHParams{TSCode: "510130.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFDailyPCFDetailSH(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFDailyPCFDetailSHInvalidRequestOption(t *testing.T) {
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

	params := &FundETFDailyPCFDetailSHParams{
		TSCode: "510130.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFDailyPCFDetailSH(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFDailyPCFDetailSHDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ETFDailyPCFDetailSH(context.Background(), &FundETFDailyPCFDetailSHParams{
		TSCode: "510130.SH",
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

func TestFundETFDailyPCFDetailSHDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","nav"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ETFDailyPCFDetailSH(context.Background(), &FundETFDailyPCFDetailSHParams{
		TSCode: "510130.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundETFDailyPCFDetailSHParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundETFDailyPCFDetailSHParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundETFDailyPCFDetailSHParams{
				TradeDate: "20261113",
				TSCode:    "510130.SH",
				StartDate: "20260101",
				EndDate:   "20261113",
			},
			want: `{"trade_date":"20261113","ts_code":"510130.SH","start_date":"20260101","end_date":"20261113"}`,
		},
		{
			name:   "no parameter",
			params: FundETFDailyPCFDetailSHParams{},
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
