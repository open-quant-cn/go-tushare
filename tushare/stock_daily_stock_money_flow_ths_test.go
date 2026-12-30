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

func TestStockDailyStockMoneyFlowTHS(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","latest","net_amount"],"items":[["20241011","600000.SH","浦发银行",10.25,-1250.5],["20241010","600000.SH","浦发银行",10.5,980.25]]}}`))
	})

	items, err := api.DailyStockMoneyFlowTHS(context.Background(), &StockDailyStockMoneyFlowTHSParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockDailyStockMoneyFlowTHSFieldTradeDate,
			StockDailyStockMoneyFlowTHSFieldTSCode,
			StockDailyStockMoneyFlowTHSFieldName,
			StockDailyStockMoneyFlowTHSFieldLatest,
			StockDailyStockMoneyFlowTHSFieldNetAmount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "moneyflow_ths" {
		t.Fatalf("expected api_name %q, got %v", "moneyflow_ths", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,name,latest,net_amount" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,name,latest,net_amount", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "600000.SH" {
		t.Fatalf("expected ts_code %q, got %v", "600000.SH", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20241011" {
		t.Errorf("expected trade_date %q, got %q", "20241011", first.TradeDate)
	}
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.Name != "浦发银行" {
		t.Errorf("expected name %q, got %q", "浦发银行", first.Name)
	}
	if first.Latest != 10.25 {
		t.Errorf("expected latest %v, got %v", 10.25, first.Latest)
	}
	if first.NetAmount != -1250.5 {
		t.Errorf("expected net_amount %v, got %v", -1250.5, first.NetAmount)
	}

	second := items[1]
	if second.TradeDate != "20241010" {
		t.Errorf("expected trade_date %q, got %q", "20241010", second.TradeDate)
	}
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.Name != "浦发银行" {
		t.Errorf("expected name %q, got %q", "浦发银行", second.Name)
	}
	if second.Latest != 10.5 {
		t.Errorf("expected latest %v, got %v", 10.5, second.Latest)
	}
	if second.NetAmount != 980.25 {
		t.Errorf("expected net_amount %v, got %v", 980.25, second.NetAmount)
	}
}

func TestStockDailyStockMoneyFlowTHSAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","pct_change","latest","net_amount","net_d5_amount","buy_lg_amount","buy_lg_amount_rate","buy_md_amount","buy_md_amount_rate","buy_sm_amount","buy_sm_amount_rate"],"items":[["trade_date","ts_code","name",4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5]]}}`))
	})

	items, err := api.DailyStockMoneyFlowTHS(context.Background(), &StockDailyStockMoneyFlowTHSParams{
		TSCode: "600000.SH",
		Fields: StockDailyStockMoneyFlowTHSFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,name,pct_change,latest,net_amount,net_d5_amount,buy_lg_amount,buy_lg_amount_rate,buy_md_amount,buy_md_amount_rate,buy_sm_amount,buy_sm_amount_rate"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyStockMoneyFlowTHSItem{
		TradeDate:       "trade_date",
		TSCode:          "ts_code",
		Name:            "name",
		PctChange:       4.5,
		Latest:          5.5,
		NetAmount:       6.5,
		NetD5Amount:     7.5,
		BuyLgAmount:     8.5,
		BuyLgAmountRate: 9.5,
		BuyMdAmount:     10.5,
		BuyMdAmountRate: 11.5,
		BuySmAmount:     12.5,
		BuySmAmountRate: 13.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyStockMoneyFlowTHSAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyStockMoneyFlowTHS(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyStockMoneyFlowTHSWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyStockMoneyFlowTHS(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyStockMoneyFlowTHSAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyStockMoneyFlowTHS(context.Background(), &StockDailyStockMoneyFlowTHSParams{
		TSCode:    "600000.SH",
		TradeDate: "20241011",
		StartDate: "20241001",
		EndDate:   "20241011",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"trade_date": "20241011",
		"start_date": "20241001",
		"end_date":   "20241011",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyStockMoneyFlowTHSInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyStockMoneyFlowTHSParams
	}{
		{"ts_code without suffix", &StockDailyStockMoneyFlowTHSParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockDailyStockMoneyFlowTHSParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockDailyStockMoneyFlowTHSParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockDailyStockMoneyFlowTHSParams{TSCode: "600000.SH", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyStockMoneyFlowTHSParams{TSCode: "600000.SH", TradeDate: "20180532"}},
		{"start_date with dashes", &StockDailyStockMoneyFlowTHSParams{TSCode: "600000.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyStockMoneyFlowTHSParams{TSCode: "600000.SH", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyStockMoneyFlowTHSParams{TSCode: "600000.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyStockMoneyFlowTHSParams{TSCode: "600000.SH", EndDate: "20180532"}},
		{"unknown field", &StockDailyStockMoneyFlowTHSParams{TSCode: "600000.SH", Fields: []string{StockDailyStockMoneyFlowTHSFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockDailyStockMoneyFlowTHSParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyStockMoneyFlowTHS(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyStockMoneyFlowTHSInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyStockMoneyFlowTHSParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyStockMoneyFlowTHS(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyStockMoneyFlowTHSDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyStockMoneyFlowTHS(context.Background(), &StockDailyStockMoneyFlowTHSParams{
		TSCode: "600000.SH",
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

func TestStockDailyStockMoneyFlowTHSDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","pct_change"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyStockMoneyFlowTHS(context.Background(), &StockDailyStockMoneyFlowTHSParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyStockMoneyFlowTHSParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyStockMoneyFlowTHSParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyStockMoneyFlowTHSParams{
				TSCode:    "600000.SH",
				TradeDate: "20241011",
				StartDate: "20241001",
				EndDate:   "20241011",
			},
			want: `{"ts_code":"600000.SH","trade_date":"20241011","start_date":"20241001","end_date":"20241011"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyStockMoneyFlowTHSParams{},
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
