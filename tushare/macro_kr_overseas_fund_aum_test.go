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

func TestKROverseasFundAUM(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","public_private","overseas_fund_count","overseas_aum","overseas_nav"],"items":[["20261104","ALL",2650.0,2321322.0,2591330.0],["20261104","Private",1058.0,738061.0,795022.0]]}}`))
	})

	items, err := api.KROverseasFundAUM(context.Background(), &KROverseasFundAUMParams{
		TradeDate: "20261104",
		Fields: []string{
			KROverseasFundAUMFieldTradeDate,
			KROverseasFundAUMFieldPublicPrivate,
			KROverseasFundAUMFieldOverseasFundCount,
			KROverseasFundAUMFieldOverseasAum,
			KROverseasFundAUMFieldOverseasNav,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_overseas_kofia" {
		t.Fatalf("expected api_name %q, got %v", "fund_overseas_kofia", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,public_private,overseas_fund_count,overseas_aum,overseas_nav" {
		t.Fatalf("expected fields %q, got %v", "trade_date,public_private,overseas_fund_count,overseas_aum,overseas_nav", got)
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
	if first.PublicPrivate != "ALL" {
		t.Errorf("expected public_private %q, got %q", "ALL", first.PublicPrivate)
	}
	if first.OverseasFundCount != 2650.0 {
		t.Errorf("expected overseas_fund_count %v, got %v", 2650.0, first.OverseasFundCount)
	}
	if first.OverseasAum != 2321322.0 {
		t.Errorf("expected overseas_aum %v, got %v", 2321322.0, first.OverseasAum)
	}
	if first.OverseasNav != 2591330.0 {
		t.Errorf("expected overseas_nav %v, got %v", 2591330.0, first.OverseasNav)
	}

	second := items[1]
	if second.TradeDate != "20261104" {
		t.Errorf("expected trade_date %q, got %q", "20261104", second.TradeDate)
	}
	if second.PublicPrivate != "Private" {
		t.Errorf("expected public_private %q, got %q", "Private", second.PublicPrivate)
	}
	if second.OverseasFundCount != 1058.0 {
		t.Errorf("expected overseas_fund_count %v, got %v", 1058.0, second.OverseasFundCount)
	}
	if second.OverseasAum != 738061.0 {
		t.Errorf("expected overseas_aum %v, got %v", 738061.0, second.OverseasAum)
	}
	if second.OverseasNav != 795022.0 {
		t.Errorf("expected overseas_nav %v, got %v", 795022.0, second.OverseasNav)
	}
}

func TestKROverseasFundAUMAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","cis_type","public_private","fund_type","overseas_fund_count","overseas_aum","overseas_nav","mixed_fund_count","mixed_aum","mixed_nav"],"items":[["trade_date","cis_type","public_private","fund_type",5.5,6.5,7.5,8.5,9.5,10.5]]}}`))
	})

	items, err := api.KROverseasFundAUM(context.Background(), &KROverseasFundAUMParams{
		TradeDate: "20261104",
		Fields:    KrOverseasFundAUMFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,cis_type,public_private,fund_type,overseas_fund_count,overseas_aum,overseas_nav,mixed_fund_count,mixed_aum,mixed_nav"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &KROverseasFundAUMItem{
		TradeDate:         "trade_date",
		CisType:           "cis_type",
		PublicPrivate:     "public_private",
		FundType:          "fund_type",
		OverseasFundCount: 5.5,
		OverseasAum:       6.5,
		OverseasNav:       7.5,
		MixedFundCount:    8.5,
		MixedAum:          9.5,
		MixedNav:          10.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestKROverseasFundAUMAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.KROverseasFundAUM(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestKROverseasFundAUMWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.KROverseasFundAUM(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestKROverseasFundAUMAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.KROverseasFundAUM(context.Background(), &KROverseasFundAUMParams{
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

func TestKROverseasFundAUMInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *KROverseasFundAUMParams
	}{
		{"trade_date with dashes", &KROverseasFundAUMParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &KROverseasFundAUMParams{TradeDate: "20180532"}},
		{"start_date with dashes", &KROverseasFundAUMParams{TradeDate: "20261104", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &KROverseasFundAUMParams{TradeDate: "20261104", StartDate: "20180532"}},
		{"end_date with dashes", &KROverseasFundAUMParams{TradeDate: "20261104", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &KROverseasFundAUMParams{TradeDate: "20261104", EndDate: "20180532"}},
		{"unknown field", &KROverseasFundAUMParams{TradeDate: "20261104", Fields: []string{KROverseasFundAUMFieldTradeDate, "gross_margin"}}},
		{"empty field", &KROverseasFundAUMParams{TradeDate: "20261104", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KROverseasFundAUM(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKROverseasFundAUMInvalidRequestOption(t *testing.T) {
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

	params := &KROverseasFundAUMParams{
		TradeDate: "20261104",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KROverseasFundAUM(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKROverseasFundAUMDoesNotPaginate(t *testing.T) {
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

	if _, err := api.KROverseasFundAUM(context.Background(), &KROverseasFundAUMParams{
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

func TestKROverseasFundAUMDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","overseas_fund_count"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.KROverseasFundAUM(context.Background(), &KROverseasFundAUMParams{
		TradeDate: "20261104",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestKROverseasFundAUMParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params KROverseasFundAUMParams
		want   string
	}{
		{
			name: "every parameter",
			params: KROverseasFundAUMParams{
				TradeDate: "20261104",
				StartDate: "20260101",
				EndDate:   "20261104",
			},
			want: `{"trade_date":"20261104","start_date":"20260101","end_date":"20261104"}`,
		},
		{
			name:   "no parameter",
			params: KROverseasFundAUMParams{},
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
