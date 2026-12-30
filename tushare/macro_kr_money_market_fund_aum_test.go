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

func TestKRMoneyMarketFundAUM(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","value_type","mmf_total","mmf_individual","mmf_corporate"],"items":[["20261103","AUM",68167.0,4726.0,63441.0],["20261103","NAV",68631.0,4840.0,63791.0]]}}`))
	})

	items, err := api.KRMoneyMarketFundAUM(context.Background(), &KRMoneyMarketFundAUMParams{
		TradeDate: "20261103",
		Fields: []string{
			KRMoneyMarketFundAUMFieldTradeDate,
			KRMoneyMarketFundAUMFieldValueType,
			KRMoneyMarketFundAUMFieldMmfTotal,
			KRMoneyMarketFundAUMFieldMmfIndividual,
			KRMoneyMarketFundAUMFieldMmfCorporate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_mmf_kofia" {
		t.Fatalf("expected api_name %q, got %v", "fund_mmf_kofia", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,value_type,mmf_total,mmf_individual,mmf_corporate" {
		t.Fatalf("expected fields %q, got %v", "trade_date,value_type,mmf_total,mmf_individual,mmf_corporate", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20261103" {
		t.Fatalf("expected trade_date %q, got %v", "20261103", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20261103" {
		t.Errorf("expected trade_date %q, got %q", "20261103", first.TradeDate)
	}
	if first.ValueType != "AUM" {
		t.Errorf("expected value_type %q, got %q", "AUM", first.ValueType)
	}
	if first.MmfTotal != 68167.0 {
		t.Errorf("expected mmf_total %v, got %v", 68167.0, first.MmfTotal)
	}
	if first.MmfIndividual != 4726.0 {
		t.Errorf("expected mmf_individual %v, got %v", 4726.0, first.MmfIndividual)
	}
	if first.MmfCorporate != 63441.0 {
		t.Errorf("expected mmf_corporate %v, got %v", 63441.0, first.MmfCorporate)
	}

	second := items[1]
	if second.TradeDate != "20261103" {
		t.Errorf("expected trade_date %q, got %q", "20261103", second.TradeDate)
	}
	if second.ValueType != "NAV" {
		t.Errorf("expected value_type %q, got %q", "NAV", second.ValueType)
	}
	if second.MmfTotal != 68631.0 {
		t.Errorf("expected mmf_total %v, got %v", 68631.0, second.MmfTotal)
	}
	if second.MmfIndividual != 4840.0 {
		t.Errorf("expected mmf_individual %v, got %v", 4840.0, second.MmfIndividual)
	}
	if second.MmfCorporate != 63791.0 {
		t.Errorf("expected mmf_corporate %v, got %v", 63791.0, second.MmfCorporate)
	}
}

func TestKRMoneyMarketFundAUMAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","value_type","asset_management_firm","mmf_total","mmf_individual","mmf_corporate","mmf_under_former_law","change_prev_day","change_prev_month"],"items":[["trade_date","value_type","asset_management_firm",4.5,5.5,6.5,7.5,8.5,9.5]]}}`))
	})

	items, err := api.KRMoneyMarketFundAUM(context.Background(), &KRMoneyMarketFundAUMParams{
		TradeDate: "20261103",
		Fields:    KrMoneyMarketFundAUMFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,value_type,asset_management_firm,mmf_total,mmf_individual,mmf_corporate,mmf_under_former_law,change_prev_day,change_prev_month"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &KRMoneyMarketFundAUMItem{
		TradeDate:           "trade_date",
		ValueType:           "value_type",
		AssetManagementFirm: "asset_management_firm",
		MmfTotal:            4.5,
		MmfIndividual:       5.5,
		MmfCorporate:        6.5,
		MmfUnderFormerLaw:   7.5,
		ChangePrevDay:       8.5,
		ChangePrevMonth:     9.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestKRMoneyMarketFundAUMAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.KRMoneyMarketFundAUM(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestKRMoneyMarketFundAUMWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.KRMoneyMarketFundAUM(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestKRMoneyMarketFundAUMAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.KRMoneyMarketFundAUM(context.Background(), &KRMoneyMarketFundAUMParams{
		TradeDate: "20261103",
		StartDate: "20260101",
		EndDate:   "20261103",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20261103",
		"start_date": "20260101",
		"end_date":   "20261103",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestKRMoneyMarketFundAUMInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *KRMoneyMarketFundAUMParams
	}{
		{"trade_date with dashes", &KRMoneyMarketFundAUMParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &KRMoneyMarketFundAUMParams{TradeDate: "20180532"}},
		{"start_date with dashes", &KRMoneyMarketFundAUMParams{TradeDate: "20261103", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &KRMoneyMarketFundAUMParams{TradeDate: "20261103", StartDate: "20180532"}},
		{"end_date with dashes", &KRMoneyMarketFundAUMParams{TradeDate: "20261103", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &KRMoneyMarketFundAUMParams{TradeDate: "20261103", EndDate: "20180532"}},
		{"unknown field", &KRMoneyMarketFundAUMParams{TradeDate: "20261103", Fields: []string{KRMoneyMarketFundAUMFieldTradeDate, "gross_margin"}}},
		{"empty field", &KRMoneyMarketFundAUMParams{TradeDate: "20261103", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KRMoneyMarketFundAUM(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKRMoneyMarketFundAUMInvalidRequestOption(t *testing.T) {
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

	params := &KRMoneyMarketFundAUMParams{
		TradeDate: "20261103",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KRMoneyMarketFundAUM(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKRMoneyMarketFundAUMDoesNotPaginate(t *testing.T) {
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

	if _, err := api.KRMoneyMarketFundAUM(context.Background(), &KRMoneyMarketFundAUMParams{
		TradeDate: "20261103",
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

func TestKRMoneyMarketFundAUMDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","mmf_total"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.KRMoneyMarketFundAUM(context.Background(), &KRMoneyMarketFundAUMParams{
		TradeDate: "20261103",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestKRMoneyMarketFundAUMParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params KRMoneyMarketFundAUMParams
		want   string
	}{
		{
			name: "every parameter",
			params: KRMoneyMarketFundAUMParams{
				TradeDate: "20261103",
				StartDate: "20260101",
				EndDate:   "20261103",
			},
			want: `{"trade_date":"20261103","start_date":"20260101","end_date":"20261103"}`,
		},
		{
			name:   "no parameter",
			params: KRMoneyMarketFundAUMParams{},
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
