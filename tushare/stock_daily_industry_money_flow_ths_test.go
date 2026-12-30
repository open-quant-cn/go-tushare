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

func TestStockDailyIndustryMoneyFlowTHS(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","industry","close","net_amount"],"items":[["20240927","881267.TI","能源金属",15021.7,3],["20240927","881273.TI","白酒",3251.85,10]]}}`))
	})

	items, err := api.DailyIndustryMoneyFlowTHS(context.Background(), &StockDailyIndustryMoneyFlowTHSParams{
		TradeDate: "20240927",
		Fields: []string{
			StockDailyIndustryMoneyFlowTHSFieldTradeDate,
			StockDailyIndustryMoneyFlowTHSFieldTSCode,
			StockDailyIndustryMoneyFlowTHSFieldIndustry,
			StockDailyIndustryMoneyFlowTHSFieldClose,
			StockDailyIndustryMoneyFlowTHSFieldNetAmount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "moneyflow_ind_ths" {
		t.Fatalf("expected api_name %q, got %v", "moneyflow_ind_ths", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,industry,close,net_amount" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,industry,close,net_amount", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20240927" {
		t.Fatalf("expected trade_date %q, got %v", "20240927", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20240927" {
		t.Errorf("expected trade_date %q, got %q", "20240927", first.TradeDate)
	}
	if first.TSCode != "881267.TI" {
		t.Errorf("expected ts_code %q, got %q", "881267.TI", first.TSCode)
	}
	if first.Industry != "能源金属" {
		t.Errorf("expected industry %q, got %q", "能源金属", first.Industry)
	}
	if first.Close != 15021.7 {
		t.Errorf("expected close %v, got %v", 15021.7, first.Close)
	}
	if first.NetAmount != 3 {
		t.Errorf("expected net_amount %v, got %v", 3, first.NetAmount)
	}

	second := items[1]
	if second.TradeDate != "20240927" {
		t.Errorf("expected trade_date %q, got %q", "20240927", second.TradeDate)
	}
	if second.TSCode != "881273.TI" {
		t.Errorf("expected ts_code %q, got %q", "881273.TI", second.TSCode)
	}
	if second.Industry != "白酒" {
		t.Errorf("expected industry %q, got %q", "白酒", second.Industry)
	}
	if second.Close != 3251.85 {
		t.Errorf("expected close %v, got %v", 3251.85, second.Close)
	}
	if second.NetAmount != 10 {
		t.Errorf("expected net_amount %v, got %v", 10, second.NetAmount)
	}
}

func TestStockDailyIndustryMoneyFlowTHSAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","industry","lead_stock","close","pct_change","company_num","pct_change_stock","close_price","net_buy_amount","net_sell_amount","net_amount"],"items":[["trade_date","ts_code","industry","lead_stock",5.5,6.5,7,8.5,9.5,10.5,11.5,12.5]]}}`))
	})

	items, err := api.DailyIndustryMoneyFlowTHS(context.Background(), &StockDailyIndustryMoneyFlowTHSParams{
		TradeDate: "20240927",
		Fields:    StockDailyIndustryMoneyFlowTHSFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,industry,lead_stock,close,pct_change,company_num,pct_change_stock,close_price,net_buy_amount,net_sell_amount,net_amount"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyIndustryMoneyFlowTHSItem{
		TradeDate:      "trade_date",
		TSCode:         "ts_code",
		Industry:       "industry",
		LeadStock:      "lead_stock",
		Close:          5.5,
		PctChange:      6.5,
		CompanyNum:     7,
		PctChangeStock: 8.5,
		ClosePrice:     9.5,
		NetBuyAmount:   10.5,
		NetSellAmount:  11.5,
		NetAmount:      12.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyIndustryMoneyFlowTHSAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyIndustryMoneyFlowTHS(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyIndustryMoneyFlowTHSWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyIndustryMoneyFlowTHS(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyIndustryMoneyFlowTHSAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyIndustryMoneyFlowTHS(context.Background(), &StockDailyIndustryMoneyFlowTHSParams{
		TSCode:    "881267.TI",
		TradeDate: "20240927",
		StartDate: "20240910",
		EndDate:   "20240927",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "881267.TI",
		"trade_date": "20240927",
		"start_date": "20240910",
		"end_date":   "20240927",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyIndustryMoneyFlowTHSInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyIndustryMoneyFlowTHSParams
	}{
		{"trade_date with dashes", &StockDailyIndustryMoneyFlowTHSParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyIndustryMoneyFlowTHSParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockDailyIndustryMoneyFlowTHSParams{TradeDate: "20240927", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyIndustryMoneyFlowTHSParams{TradeDate: "20240927", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyIndustryMoneyFlowTHSParams{TradeDate: "20240927", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyIndustryMoneyFlowTHSParams{TradeDate: "20240927", EndDate: "20180532"}},
		{"unknown field", &StockDailyIndustryMoneyFlowTHSParams{TradeDate: "20240927", Fields: []string{StockDailyIndustryMoneyFlowTHSFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockDailyIndustryMoneyFlowTHSParams{TradeDate: "20240927", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyIndustryMoneyFlowTHS(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyIndustryMoneyFlowTHSInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyIndustryMoneyFlowTHSParams{
		TradeDate: "20240927",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyIndustryMoneyFlowTHS(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyIndustryMoneyFlowTHSDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyIndustryMoneyFlowTHS(context.Background(), &StockDailyIndustryMoneyFlowTHSParams{
		TradeDate: "20240927",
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

func TestStockDailyIndustryMoneyFlowTHSDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","close"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyIndustryMoneyFlowTHS(context.Background(), &StockDailyIndustryMoneyFlowTHSParams{
		TradeDate: "20240927",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyIndustryMoneyFlowTHSParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyIndustryMoneyFlowTHSParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyIndustryMoneyFlowTHSParams{
				TSCode:    "881267.TI",
				TradeDate: "20240927",
				StartDate: "20240910",
				EndDate:   "20240927",
			},
			want: `{"ts_code":"881267.TI","trade_date":"20240927","start_date":"20240910","end_date":"20240927"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyIndustryMoneyFlowTHSParams{},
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
