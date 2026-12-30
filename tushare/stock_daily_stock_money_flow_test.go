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

func TestStockDailyStockMoneyFlow(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","buy_sm_vol","buy_sm_amount","net_mf_amount"],"items":[["600000.SH","20190315",11377,1150.17,-325.75],["600000.SH","20190314",94220,4803.22,215.5]]}}`))
	})

	items, err := api.DailyStockMoneyFlow(context.Background(), &StockDailyStockMoneyFlowParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockDailyStockMoneyFlowFieldTSCode,
			StockDailyStockMoneyFlowFieldTradeDate,
			StockDailyStockMoneyFlowFieldBuySmVol,
			StockDailyStockMoneyFlowFieldBuySmAmount,
			StockDailyStockMoneyFlowFieldNetMfAmount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "moneyflow" {
		t.Fatalf("expected api_name %q, got %v", "moneyflow", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,buy_sm_vol,buy_sm_amount,net_mf_amount" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,buy_sm_vol,buy_sm_amount,net_mf_amount", got)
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
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.TradeDate != "20190315" {
		t.Errorf("expected trade_date %q, got %q", "20190315", first.TradeDate)
	}
	if first.BuySmVol != 11377 {
		t.Errorf("expected buy_sm_vol %v, got %v", 11377, first.BuySmVol)
	}
	if first.BuySmAmount != 1150.17 {
		t.Errorf("expected buy_sm_amount %v, got %v", 1150.17, first.BuySmAmount)
	}
	if first.NetMfAmount != -325.75 {
		t.Errorf("expected net_mf_amount %v, got %v", -325.75, first.NetMfAmount)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.TradeDate != "20190314" {
		t.Errorf("expected trade_date %q, got %q", "20190314", second.TradeDate)
	}
	if second.BuySmVol != 94220 {
		t.Errorf("expected buy_sm_vol %v, got %v", 94220, second.BuySmVol)
	}
	if second.BuySmAmount != 4803.22 {
		t.Errorf("expected buy_sm_amount %v, got %v", 4803.22, second.BuySmAmount)
	}
	if second.NetMfAmount != 215.5 {
		t.Errorf("expected net_mf_amount %v, got %v", 215.5, second.NetMfAmount)
	}
}

func TestStockDailyStockMoneyFlowAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","buy_sm_vol","buy_sm_amount","sell_sm_vol","sell_sm_amount","buy_md_vol","buy_md_amount","sell_md_vol","sell_md_amount","buy_lg_vol","buy_lg_amount","sell_lg_vol","sell_lg_amount","buy_elg_vol","buy_elg_amount","sell_elg_vol","sell_elg_amount","net_mf_vol","net_mf_amount"],"items":[["ts_code","trade_date",3,4.5,5,6.5,7,8.5,9,10.5,11,12.5,13,14.5,15,16.5,17,18.5,19,20.5]]}}`))
	})

	items, err := api.DailyStockMoneyFlow(context.Background(), &StockDailyStockMoneyFlowParams{
		TSCode: "600000.SH",
		Fields: StockDailyStockMoneyFlowFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,buy_sm_vol,buy_sm_amount,sell_sm_vol,sell_sm_amount,buy_md_vol,buy_md_amount,sell_md_vol,sell_md_amount,buy_lg_vol,buy_lg_amount,sell_lg_vol,sell_lg_amount,buy_elg_vol,buy_elg_amount,sell_elg_vol,sell_elg_amount,net_mf_vol,net_mf_amount"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyStockMoneyFlowItem{
		TSCode:        "ts_code",
		TradeDate:     "trade_date",
		BuySmVol:      3,
		BuySmAmount:   4.5,
		SellSmVol:     5,
		SellSmAmount:  6.5,
		BuyMdVol:      7,
		BuyMdAmount:   8.5,
		SellMdVol:     9,
		SellMdAmount:  10.5,
		BuyLgVol:      11,
		BuyLgAmount:   12.5,
		SellLgVol:     13,
		SellLgAmount:  14.5,
		BuyElgVol:     15,
		BuyElgAmount:  16.5,
		SellElgVol:    17,
		SellElgAmount: 18.5,
		NetMfVol:      19,
		NetMfAmount:   20.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyStockMoneyFlowAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyStockMoneyFlow(context.Background(), &StockDailyStockMoneyFlowParams{
		TSCode: "600000.SH",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyStockMoneyFlowWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyStockMoneyFlow(context.Background(), &StockDailyStockMoneyFlowParams{
		TSCode: "600000.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyStockMoneyFlowAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyStockMoneyFlow(context.Background(), &StockDailyStockMoneyFlowParams{
		TSCode:    "600000.SH",
		TradeDate: "20190315",
		StartDate: "20190115",
		EndDate:   "20190315",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"trade_date": "20190315",
		"start_date": "20190115",
		"end_date":   "20190315",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyStockMoneyFlowInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyStockMoneyFlowParams
	}{
		{"no parameter", nil},
		{"ts_code without suffix", &StockDailyStockMoneyFlowParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockDailyStockMoneyFlowParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockDailyStockMoneyFlowParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockDailyStockMoneyFlowParams{TSCode: "600000.SH", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyStockMoneyFlowParams{TSCode: "600000.SH", TradeDate: "20180532"}},
		{"start_date with dashes", &StockDailyStockMoneyFlowParams{TSCode: "600000.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyStockMoneyFlowParams{TSCode: "600000.SH", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyStockMoneyFlowParams{TSCode: "600000.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyStockMoneyFlowParams{TSCode: "600000.SH", EndDate: "20180532"}},
		{"unknown field", &StockDailyStockMoneyFlowParams{TSCode: "600000.SH", Fields: []string{StockDailyStockMoneyFlowFieldTSCode, "gross_margin"}}},
		{"empty field", &StockDailyStockMoneyFlowParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyStockMoneyFlow(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyStockMoneyFlowInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyStockMoneyFlowParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyStockMoneyFlow(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyStockMoneyFlowDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyStockMoneyFlow(context.Background(), &StockDailyStockMoneyFlowParams{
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

func TestStockDailyStockMoneyFlowDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","buy_sm_vol"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyStockMoneyFlow(context.Background(), &StockDailyStockMoneyFlowParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyStockMoneyFlowParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyStockMoneyFlowParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyStockMoneyFlowParams{
				TSCode:    "600000.SH",
				TradeDate: "20190315",
				StartDate: "20190115",
				EndDate:   "20190315",
			},
			want: `{"ts_code":"600000.SH","trade_date":"20190315","start_date":"20190115","end_date":"20190315"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyStockMoneyFlowParams{},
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
