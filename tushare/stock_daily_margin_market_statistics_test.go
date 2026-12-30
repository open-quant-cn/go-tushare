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

func TestStockDailyMarginMarketStatistics(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","fin_balance","sec_balance","total_balance","balance_ratio"],"items":[["20261101",18500.5,120.25,18620.75,2.35],["20261031",18400.25,118.5,18518.75,2.33]]}}`))
	})

	items, err := api.DailyMarginMarketStatistics(context.Background(), &StockDailyMarginMarketStatisticsParams{
		TradeDate: "20261101",
		Fields: []string{
			StockDailyMarginMarketStatisticsFieldTradeDate,
			StockDailyMarginMarketStatisticsFieldFinBalance,
			StockDailyMarginMarketStatisticsFieldSecBalance,
			StockDailyMarginMarketStatisticsFieldTotalBalance,
			StockDailyMarginMarketStatisticsFieldBalanceRatio,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "margin_mkt_d" {
		t.Fatalf("expected api_name %q, got %v", "margin_mkt_d", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,fin_balance,sec_balance,total_balance,balance_ratio" {
		t.Fatalf("expected fields %q, got %v", "trade_date,fin_balance,sec_balance,total_balance,balance_ratio", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20261101" {
		t.Fatalf("expected trade_date %q, got %v", "20261101", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20261101" {
		t.Errorf("expected trade_date %q, got %q", "20261101", first.TradeDate)
	}
	if first.FinBalance != 18500.5 {
		t.Errorf("expected fin_balance %v, got %v", 18500.5, first.FinBalance)
	}
	if first.SecBalance != 120.25 {
		t.Errorf("expected sec_balance %v, got %v", 120.25, first.SecBalance)
	}
	if first.TotalBalance != 18620.75 {
		t.Errorf("expected total_balance %v, got %v", 18620.75, first.TotalBalance)
	}
	if first.BalanceRatio != 2.35 {
		t.Errorf("expected balance_ratio %v, got %v", 2.35, first.BalanceRatio)
	}

	second := items[1]
	if second.TradeDate != "20261031" {
		t.Errorf("expected trade_date %q, got %q", "20261031", second.TradeDate)
	}
	if second.FinBalance != 18400.25 {
		t.Errorf("expected fin_balance %v, got %v", 18400.25, second.FinBalance)
	}
	if second.SecBalance != 118.5 {
		t.Errorf("expected sec_balance %v, got %v", 118.5, second.SecBalance)
	}
	if second.TotalBalance != 18518.75 {
		t.Errorf("expected total_balance %v, got %v", 18518.75, second.TotalBalance)
	}
	if second.BalanceRatio != 2.33 {
		t.Errorf("expected balance_ratio %v, got %v", 2.33, second.BalanceRatio)
	}
}

func TestStockDailyMarginMarketStatisticsAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","fin_balance","sec_balance","total_balance","balance_ratio","fin_buy_amt","sec_sell_amt","total_trade_amt","trade_amt_ratio","broker_num","branch_num","individual_investor_num","institution_investor_num","trading_investor_num","debt_investor_num","collateral_sec_mcap","collateral_cash","collateral_total","maintenance_ratio"],"items":[["trade_date",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,"broker_num","branch_num","individual_investor_num","institution_investor_num","trading_investor_num","debt_investor_num",16.5,17.5,18.5,19.5]]}}`))
	})

	items, err := api.DailyMarginMarketStatistics(context.Background(), &StockDailyMarginMarketStatisticsParams{
		TradeDate: "20261101",
		Fields:    StockDailyMarginMarketStatisticsFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,fin_balance,sec_balance,total_balance,balance_ratio,fin_buy_amt,sec_sell_amt,total_trade_amt,trade_amt_ratio,broker_num,branch_num,individual_investor_num,institution_investor_num,trading_investor_num,debt_investor_num,collateral_sec_mcap,collateral_cash,collateral_total,maintenance_ratio"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyMarginMarketStatisticsItem{
		TradeDate:              "trade_date",
		FinBalance:             2.5,
		SecBalance:             3.5,
		TotalBalance:           4.5,
		BalanceRatio:           5.5,
		FinBuyAmt:              6.5,
		SecSellAmt:             7.5,
		TotalTradeAmt:          8.5,
		TradeAmtRatio:          9.5,
		BrokerNum:              "broker_num",
		BranchNum:              "branch_num",
		IndividualInvestorNum:  "individual_investor_num",
		InstitutionInvestorNum: "institution_investor_num",
		TradingInvestorNum:     "trading_investor_num",
		DebtInvestorNum:        "debt_investor_num",
		CollateralSecMcap:      16.5,
		CollateralCash:         17.5,
		CollateralTotal:        18.5,
		MaintenanceRatio:       19.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyMarginMarketStatisticsAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyMarginMarketStatistics(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyMarginMarketStatisticsWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyMarginMarketStatistics(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyMarginMarketStatisticsAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyMarginMarketStatistics(context.Background(), &StockDailyMarginMarketStatisticsParams{
		TradeDate: "20261101",
		StartDate: "20261001",
		EndDate:   "20261101",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20261101",
		"start_date": "20261001",
		"end_date":   "20261101",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyMarginMarketStatisticsInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyMarginMarketStatisticsParams
	}{
		{"trade_date with dashes", &StockDailyMarginMarketStatisticsParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyMarginMarketStatisticsParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockDailyMarginMarketStatisticsParams{TradeDate: "20261101", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyMarginMarketStatisticsParams{TradeDate: "20261101", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyMarginMarketStatisticsParams{TradeDate: "20261101", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyMarginMarketStatisticsParams{TradeDate: "20261101", EndDate: "20180532"}},
		{"unknown field", &StockDailyMarginMarketStatisticsParams{TradeDate: "20261101", Fields: []string{StockDailyMarginMarketStatisticsFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockDailyMarginMarketStatisticsParams{TradeDate: "20261101", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyMarginMarketStatistics(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyMarginMarketStatisticsInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyMarginMarketStatisticsParams{
		TradeDate: "20261101",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyMarginMarketStatistics(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyMarginMarketStatisticsDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyMarginMarketStatistics(context.Background(), &StockDailyMarginMarketStatisticsParams{
		TradeDate: "20261101",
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

func TestStockDailyMarginMarketStatisticsDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","fin_balance"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyMarginMarketStatistics(context.Background(), &StockDailyMarginMarketStatisticsParams{
		TradeDate: "20261101",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyMarginMarketStatisticsParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyMarginMarketStatisticsParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyMarginMarketStatisticsParams{
				TradeDate: "20261101",
				StartDate: "20261001",
				EndDate:   "20261101",
			},
			want: `{"trade_date":"20261101","start_date":"20261001","end_date":"20261101"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyMarginMarketStatisticsParams{},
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
