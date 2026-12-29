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

func TestStockDailyMarketMoneyFlowDC(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","close_sh","pct_change_sh","net_amount","net_amount_rate"],"items":[["20240930",3336.5,8.06,-6500884480,-3.5],["20240927",3087.53,2.89,17175101440,4.25]]}}`))
	})

	items, err := api.DailyMarketMoneyFlowDC(context.Background(), &StockDailyMarketMoneyFlowDCParams{
		TradeDate: "20240930",
		Fields: []string{
			StockDailyMarketMoneyFlowDCFieldTradeDate,
			StockDailyMarketMoneyFlowDCFieldCloseSh,
			StockDailyMarketMoneyFlowDCFieldPctChangeSh,
			StockDailyMarketMoneyFlowDCFieldNetAmount,
			StockDailyMarketMoneyFlowDCFieldNetAmountRate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "moneyflow_mkt_dc" {
		t.Fatalf("expected api_name %q, got %v", "moneyflow_mkt_dc", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,close_sh,pct_change_sh,net_amount,net_amount_rate" {
		t.Fatalf("expected fields %q, got %v", "trade_date,close_sh,pct_change_sh,net_amount,net_amount_rate", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20240930" {
		t.Fatalf("expected trade_date %q, got %v", "20240930", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20240930" {
		t.Errorf("expected trade_date %q, got %q", "20240930", first.TradeDate)
	}
	if first.CloseSh != 3336.5 {
		t.Errorf("expected close_sh %v, got %v", 3336.5, first.CloseSh)
	}
	if first.PctChangeSh != 8.06 {
		t.Errorf("expected pct_change_sh %v, got %v", 8.06, first.PctChangeSh)
	}
	if first.NetAmount != -6500884480 {
		t.Errorf("expected net_amount %v, got %v", -6500884480, first.NetAmount)
	}
	if first.NetAmountRate != -3.5 {
		t.Errorf("expected net_amount_rate %v, got %v", -3.5, first.NetAmountRate)
	}

	second := items[1]
	if second.TradeDate != "20240927" {
		t.Errorf("expected trade_date %q, got %q", "20240927", second.TradeDate)
	}
	if second.CloseSh != 3087.53 {
		t.Errorf("expected close_sh %v, got %v", 3087.53, second.CloseSh)
	}
	if second.PctChangeSh != 2.89 {
		t.Errorf("expected pct_change_sh %v, got %v", 2.89, second.PctChangeSh)
	}
	if second.NetAmount != 17175101440 {
		t.Errorf("expected net_amount %v, got %v", 17175101440, second.NetAmount)
	}
	if second.NetAmountRate != 4.25 {
		t.Errorf("expected net_amount_rate %v, got %v", 4.25, second.NetAmountRate)
	}
}

func TestStockDailyMarketMoneyFlowDCAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","close_sh","pct_change_sh","close_sz","pct_change_sz","net_amount","net_amount_rate","buy_elg_amount","buy_elg_amount_rate","buy_lg_amount","buy_lg_amount_rate","buy_md_amount","buy_md_amount_rate","buy_sm_amount","buy_sm_amount_rate"],"items":[["trade_date",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5]]}}`))
	})

	items, err := api.DailyMarketMoneyFlowDC(context.Background(), &StockDailyMarketMoneyFlowDCParams{
		TradeDate: "20240930",
		Fields:    stockDailyMarketMoneyFlowDCFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,close_sh,pct_change_sh,close_sz,pct_change_sz,net_amount,net_amount_rate,buy_elg_amount,buy_elg_amount_rate,buy_lg_amount,buy_lg_amount_rate,buy_md_amount,buy_md_amount_rate,buy_sm_amount,buy_sm_amount_rate"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyMarketMoneyFlowDCItem{
		TradeDate:        "trade_date",
		CloseSh:          2.5,
		PctChangeSh:      3.5,
		CloseSz:          4.5,
		PctChangeSz:      5.5,
		NetAmount:        6.5,
		NetAmountRate:    7.5,
		BuyElgAmount:     8.5,
		BuyElgAmountRate: 9.5,
		BuyLgAmount:      10.5,
		BuyLgAmountRate:  11.5,
		BuyMdAmount:      12.5,
		BuyMdAmountRate:  13.5,
		BuySmAmount:      14.5,
		BuySmAmountRate:  15.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyMarketMoneyFlowDCAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyMarketMoneyFlowDC(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyMarketMoneyFlowDCWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyMarketMoneyFlowDC(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyMarketMoneyFlowDCAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyMarketMoneyFlowDC(context.Background(), &StockDailyMarketMoneyFlowDCParams{
		TradeDate: "20240930",
		StartDate: "20240901",
		EndDate:   "20240930",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20240930",
		"start_date": "20240901",
		"end_date":   "20240930",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyMarketMoneyFlowDCInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyMarketMoneyFlowDCParams
	}{
		{"trade_date with dashes", &StockDailyMarketMoneyFlowDCParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyMarketMoneyFlowDCParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockDailyMarketMoneyFlowDCParams{TradeDate: "20240930", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyMarketMoneyFlowDCParams{TradeDate: "20240930", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyMarketMoneyFlowDCParams{TradeDate: "20240930", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyMarketMoneyFlowDCParams{TradeDate: "20240930", EndDate: "20180532"}},
		{"unknown field", &StockDailyMarketMoneyFlowDCParams{TradeDate: "20240930", Fields: []string{StockDailyMarketMoneyFlowDCFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockDailyMarketMoneyFlowDCParams{TradeDate: "20240930", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyMarketMoneyFlowDC(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyMarketMoneyFlowDCInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyMarketMoneyFlowDCParams{
		TradeDate: "20240930",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyMarketMoneyFlowDC(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyMarketMoneyFlowDCDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyMarketMoneyFlowDC(context.Background(), &StockDailyMarketMoneyFlowDCParams{
		TradeDate: "20240930",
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

func TestStockDailyMarketMoneyFlowDCDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","close_sh"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyMarketMoneyFlowDC(context.Background(), &StockDailyMarketMoneyFlowDCParams{
		TradeDate: "20240930",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyMarketMoneyFlowDCParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyMarketMoneyFlowDCParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyMarketMoneyFlowDCParams{
				TradeDate: "20240930",
				StartDate: "20240901",
				EndDate:   "20240930",
			},
			want: `{"trade_date":"20240930","start_date":"20240901","end_date":"20240930"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyMarketMoneyFlowDCParams{},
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
