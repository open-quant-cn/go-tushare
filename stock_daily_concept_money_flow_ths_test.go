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

func TestStockDailyConceptMoneyFlowTHS(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","lead_stock","net_amount"],"items":[["20250320","885748.TI","可燃冰","海默科技",2],["20250319","885748.TI","可燃冰","海默科技",1.25]]}}`))
	})

	items, err := api.DailyConceptMoneyFlowTHS(context.Background(), &StockDailyConceptMoneyFlowTHSParams{
		TradeDate: "20250320",
		Fields: []string{
			StockDailyConceptMoneyFlowTHSFieldTradeDate,
			StockDailyConceptMoneyFlowTHSFieldTSCode,
			StockDailyConceptMoneyFlowTHSFieldName,
			StockDailyConceptMoneyFlowTHSFieldLeadStock,
			StockDailyConceptMoneyFlowTHSFieldNetAmount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "moneyflow_cnt_ths" {
		t.Fatalf("expected api_name %q, got %v", "moneyflow_cnt_ths", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,name,lead_stock,net_amount" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,name,lead_stock,net_amount", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20250320" {
		t.Fatalf("expected trade_date %q, got %v", "20250320", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20250320" {
		t.Errorf("expected trade_date %q, got %q", "20250320", first.TradeDate)
	}
	if first.TSCode != "885748.TI" {
		t.Errorf("expected ts_code %q, got %q", "885748.TI", first.TSCode)
	}
	if first.Name != "可燃冰" {
		t.Errorf("expected name %q, got %q", "可燃冰", first.Name)
	}
	if first.LeadStock != "海默科技" {
		t.Errorf("expected lead_stock %q, got %q", "海默科技", first.LeadStock)
	}
	if first.NetAmount != 2 {
		t.Errorf("expected net_amount %v, got %v", 2, first.NetAmount)
	}

	second := items[1]
	if second.TradeDate != "20250319" {
		t.Errorf("expected trade_date %q, got %q", "20250319", second.TradeDate)
	}
	if second.TSCode != "885748.TI" {
		t.Errorf("expected ts_code %q, got %q", "885748.TI", second.TSCode)
	}
	if second.Name != "可燃冰" {
		t.Errorf("expected name %q, got %q", "可燃冰", second.Name)
	}
	if second.LeadStock != "海默科技" {
		t.Errorf("expected lead_stock %q, got %q", "海默科技", second.LeadStock)
	}
	if second.NetAmount != 1.25 {
		t.Errorf("expected net_amount %v, got %v", 1.25, second.NetAmount)
	}
}

func TestStockDailyConceptMoneyFlowTHSAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","lead_stock","close_price","pct_change","industry_index","company_num","pct_change_stock","net_buy_amount","net_sell_amount","net_amount"],"items":[["trade_date","ts_code","name","lead_stock",5.5,6.5,7.5,8,9.5,10.5,11.5,12.5]]}}`))
	})

	items, err := api.DailyConceptMoneyFlowTHS(context.Background(), &StockDailyConceptMoneyFlowTHSParams{
		TradeDate: "20250320",
		Fields:    stockDailyConceptMoneyFlowTHSFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,name,lead_stock,close_price,pct_change,industry_index,company_num,pct_change_stock,net_buy_amount,net_sell_amount,net_amount"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyConceptMoneyFlowTHSItem{
		TradeDate:      "trade_date",
		TSCode:         "ts_code",
		Name:           "name",
		LeadStock:      "lead_stock",
		ClosePrice:     5.5,
		PctChange:      6.5,
		IndustryIndex:  7.5,
		CompanyNum:     8,
		PctChangeStock: 9.5,
		NetBuyAmount:   10.5,
		NetSellAmount:  11.5,
		NetAmount:      12.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyConceptMoneyFlowTHSAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyConceptMoneyFlowTHS(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyConceptMoneyFlowTHSWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyConceptMoneyFlowTHS(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyConceptMoneyFlowTHSAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyConceptMoneyFlowTHS(context.Background(), &StockDailyConceptMoneyFlowTHSParams{
		TSCode:    "885748.TI",
		TradeDate: "20250320",
		StartDate: "20250301",
		EndDate:   "20250320",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "885748.TI",
		"trade_date": "20250320",
		"start_date": "20250301",
		"end_date":   "20250320",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyConceptMoneyFlowTHSInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyConceptMoneyFlowTHSParams
	}{
		{"trade_date with dashes", &StockDailyConceptMoneyFlowTHSParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyConceptMoneyFlowTHSParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockDailyConceptMoneyFlowTHSParams{TradeDate: "20250320", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyConceptMoneyFlowTHSParams{TradeDate: "20250320", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyConceptMoneyFlowTHSParams{TradeDate: "20250320", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyConceptMoneyFlowTHSParams{TradeDate: "20250320", EndDate: "20180532"}},
		{"unknown field", &StockDailyConceptMoneyFlowTHSParams{TradeDate: "20250320", Fields: []string{StockDailyConceptMoneyFlowTHSFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockDailyConceptMoneyFlowTHSParams{TradeDate: "20250320", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyConceptMoneyFlowTHS(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyConceptMoneyFlowTHSInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyConceptMoneyFlowTHSParams{
		TradeDate: "20250320",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyConceptMoneyFlowTHS(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyConceptMoneyFlowTHSDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyConceptMoneyFlowTHS(context.Background(), &StockDailyConceptMoneyFlowTHSParams{
		TradeDate: "20250320",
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

func TestStockDailyConceptMoneyFlowTHSDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","close_price"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyConceptMoneyFlowTHS(context.Background(), &StockDailyConceptMoneyFlowTHSParams{
		TradeDate: "20250320",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyConceptMoneyFlowTHSParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyConceptMoneyFlowTHSParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyConceptMoneyFlowTHSParams{
				TSCode:    "885748.TI",
				TradeDate: "20250320",
				StartDate: "20250301",
				EndDate:   "20250320",
			},
			want: `{"ts_code":"885748.TI","trade_date":"20250320","start_date":"20250301","end_date":"20250320"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyConceptMoneyFlowTHSParams{},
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
