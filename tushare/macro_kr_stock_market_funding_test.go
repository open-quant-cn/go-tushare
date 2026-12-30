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

func TestKRStockMarketFunding(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","investor_deposits","rp_sales_balance"],"items":[["20261103",88241278.0,107049218.0],["20261102",90462878.0,108466684.0]]}}`))
	})

	items, err := api.KRStockMarketFunding(context.Background(), &KRStockMarketFundingParams{
		TradeDate: "20261103",
		Fields: []string{
			KRStockMarketFundingFieldTradeDate,
			KRStockMarketFundingFieldInvestorDeposits,
			KRStockMarketFundingFieldRpSalesBalance,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stk_funding_kofia" {
		t.Fatalf("expected api_name %q, got %v", "stk_funding_kofia", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,investor_deposits,rp_sales_balance" {
		t.Fatalf("expected fields %q, got %v", "trade_date,investor_deposits,rp_sales_balance", got)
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
	if first.InvestorDeposits != 88241278.0 {
		t.Errorf("expected investor_deposits %v, got %v", 88241278.0, first.InvestorDeposits)
	}
	if first.RpSalesBalance != 107049218.0 {
		t.Errorf("expected rp_sales_balance %v, got %v", 107049218.0, first.RpSalesBalance)
	}

	second := items[1]
	if second.TradeDate != "20261102" {
		t.Errorf("expected trade_date %q, got %q", "20261102", second.TradeDate)
	}
	if second.InvestorDeposits != 90462878.0 {
		t.Errorf("expected investor_deposits %v, got %v", 90462878.0, second.InvestorDeposits)
	}
	if second.RpSalesBalance != 108466684.0 {
		t.Errorf("expected rp_sales_balance %v, got %v", 108466684.0, second.RpSalesBalance)
	}
}

func TestKRStockMarketFundingAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","investor_deposits","investor_deposits_deriv","rp_sales_balance","brokerage_receivables","liquidated_amount","liq_to_recv_ratio"],"items":[["trade_date",2.5,3.5,4.5,5.5,6.5,7.5]]}}`))
	})

	items, err := api.KRStockMarketFunding(context.Background(), &KRStockMarketFundingParams{
		TradeDate: "20261103",
		Fields:    KrStockMarketFundingFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,investor_deposits,investor_deposits_deriv,rp_sales_balance,brokerage_receivables,liquidated_amount,liq_to_recv_ratio"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &KRStockMarketFundingItem{
		TradeDate:             "trade_date",
		InvestorDeposits:      2.5,
		InvestorDepositsDeriv: 3.5,
		RpSalesBalance:        4.5,
		BrokerageReceivables:  5.5,
		LiquidatedAmount:      6.5,
		LiqToRecvRatio:        7.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestKRStockMarketFundingAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.KRStockMarketFunding(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestKRStockMarketFundingWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.KRStockMarketFunding(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestKRStockMarketFundingAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.KRStockMarketFunding(context.Background(), &KRStockMarketFundingParams{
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

func TestKRStockMarketFundingInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *KRStockMarketFundingParams
	}{
		{"trade_date with dashes", &KRStockMarketFundingParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &KRStockMarketFundingParams{TradeDate: "20180532"}},
		{"start_date with dashes", &KRStockMarketFundingParams{TradeDate: "20261103", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &KRStockMarketFundingParams{TradeDate: "20261103", StartDate: "20180532"}},
		{"end_date with dashes", &KRStockMarketFundingParams{TradeDate: "20261103", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &KRStockMarketFundingParams{TradeDate: "20261103", EndDate: "20180532"}},
		{"unknown field", &KRStockMarketFundingParams{TradeDate: "20261103", Fields: []string{KRStockMarketFundingFieldTradeDate, "gross_margin"}}},
		{"empty field", &KRStockMarketFundingParams{TradeDate: "20261103", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KRStockMarketFunding(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKRStockMarketFundingInvalidRequestOption(t *testing.T) {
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

	params := &KRStockMarketFundingParams{
		TradeDate: "20261103",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KRStockMarketFunding(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKRStockMarketFundingDoesNotPaginate(t *testing.T) {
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

	if _, err := api.KRStockMarketFunding(context.Background(), &KRStockMarketFundingParams{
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

func TestKRStockMarketFundingDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","investor_deposits"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.KRStockMarketFunding(context.Background(), &KRStockMarketFundingParams{
		TradeDate: "20261103",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestKRStockMarketFundingParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params KRStockMarketFundingParams
		want   string
	}{
		{
			name: "every parameter",
			params: KRStockMarketFundingParams{
				TradeDate: "20261103",
				StartDate: "20260101",
				EndDate:   "20261103",
			},
			want: `{"trade_date":"20261103","start_date":"20260101","end_date":"20261103"}`,
		},
		{
			name:   "no parameter",
			params: KRStockMarketFundingParams{},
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
