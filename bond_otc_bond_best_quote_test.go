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

func TestOTCBondBestQuote(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","remain_maturity","best_buy_bank","best_buy_yield","best_sell_bank","best_sell_yield"],"items":[["20240325","200013.BC","20附息国债13","1年211天","建设银行",1.9041,"工商银行",1.9227],["20240326","200013.BC","20附息国债13","1年210天","工商银行",1.8813,"工商银行",1.9133]]}}`))
	})

	items, err := api.OTCBondBestQuote(context.Background(), &OTCBondBestQuoteParams{
		TSCode: "200013.BC",
		Fields: []string{
			OTCBondBestQuoteFieldTradeDate,
			OTCBondBestQuoteFieldTSCode,
			OTCBondBestQuoteFieldName,
			OTCBondBestQuoteFieldRemainMaturity,
			OTCBondBestQuoteFieldBestBuyBank,
			OTCBondBestQuoteFieldBestBuyYield,
			OTCBondBestQuoteFieldBestSellBank,
			OTCBondBestQuoteFieldBestSellYield,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "bc_bestotcqt" {
		t.Fatalf("expected api_name %q, got %v", "bc_bestotcqt", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,name,remain_maturity,best_buy_bank,best_buy_yield,best_sell_bank,best_sell_yield" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,name,remain_maturity,best_buy_bank,best_buy_yield,best_sell_bank,best_sell_yield", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "200013.BC" {
		t.Fatalf("expected ts_code %q, got %v", "200013.BC", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20240325" {
		t.Errorf("expected trade_date %q, got %q", "20240325", first.TradeDate)
	}
	if first.TSCode != "200013.BC" {
		t.Errorf("expected ts_code %q, got %q", "200013.BC", first.TSCode)
	}
	if first.Name != "20附息国债13" {
		t.Errorf("expected name %q, got %q", "20附息国债13", first.Name)
	}
	if first.RemainMaturity != "1年211天" {
		t.Errorf("expected remain_maturity %q, got %q", "1年211天", first.RemainMaturity)
	}
	if first.BestBuyBank != "建设银行" {
		t.Errorf("expected best_buy_bank %q, got %q", "建设银行", first.BestBuyBank)
	}
	if first.BestBuyYield != 1.9041 {
		t.Errorf("expected best_buy_yield %v, got %v", 1.9041, first.BestBuyYield)
	}
	if first.BestSellBank != "工商银行" {
		t.Errorf("expected best_sell_bank %q, got %q", "工商银行", first.BestSellBank)
	}
	if first.BestSellYield != 1.9227 {
		t.Errorf("expected best_sell_yield %v, got %v", 1.9227, first.BestSellYield)
	}

	second := items[1]
	if second.TradeDate != "20240326" {
		t.Errorf("expected trade_date %q, got %q", "20240326", second.TradeDate)
	}
	if second.TSCode != "200013.BC" {
		t.Errorf("expected ts_code %q, got %q", "200013.BC", second.TSCode)
	}
	if second.Name != "20附息国债13" {
		t.Errorf("expected name %q, got %q", "20附息国债13", second.Name)
	}
	if second.RemainMaturity != "1年210天" {
		t.Errorf("expected remain_maturity %q, got %q", "1年210天", second.RemainMaturity)
	}
	if second.BestBuyBank != "工商银行" {
		t.Errorf("expected best_buy_bank %q, got %q", "工商银行", second.BestBuyBank)
	}
	if second.BestBuyYield != 1.8813 {
		t.Errorf("expected best_buy_yield %v, got %v", 1.8813, second.BestBuyYield)
	}
	if second.BestSellBank != "工商银行" {
		t.Errorf("expected best_sell_bank %q, got %q", "工商银行", second.BestSellBank)
	}
	if second.BestSellYield != 1.9133 {
		t.Errorf("expected best_sell_yield %v, got %v", 1.9133, second.BestSellYield)
	}
}

func TestOTCBondBestQuoteAllFields(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","remain_maturity","bond_type","best_buy_bank","best_buy_yield","best_buy_price","best_sell_bank","best_sell_yield","best_sell_price"],"items":[["trade_date","ts_code","name","remain_maturity","bond_type","best_buy_bank",7.5,8.5,"best_sell_bank",10.5,11.5]]}}`))
	})

	items, err := api.OTCBondBestQuote(context.Background(), &OTCBondBestQuoteParams{
		TSCode: "200013.BC",
		Fields: otcBondBestQuoteFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,name,remain_maturity,bond_type,best_buy_bank,best_buy_yield,best_buy_price,best_sell_bank,best_sell_yield,best_sell_price"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &OTCBondBestQuoteItem{
		TradeDate:      "trade_date",
		TSCode:         "ts_code",
		Name:           "name",
		RemainMaturity: "remain_maturity",
		BondType:       "bond_type",
		BestBuyBank:    "best_buy_bank",
		BestBuyYield:   7.5,
		BestBuyPrice:   8.5,
		BestSellBank:   "best_sell_bank",
		BestSellYield:  10.5,
		BestSellPrice:  11.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestOTCBondBestQuoteAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.OTCBondBestQuote(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestOTCBondBestQuoteWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.OTCBondBestQuote(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestOTCBondBestQuoteAllParams(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.OTCBondBestQuote(context.Background(), &OTCBondBestQuoteParams{
		TradeDate: "20240329",
		StartDate: "20240325",
		EndDate:   "20240329",
		TSCode:    "200013.BC",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20240329",
		"start_date": "20240325",
		"end_date":   "20240329",
		"ts_code":    "200013.BC",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestOTCBondBestQuoteInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *OTCBondBestQuoteParams
	}{
		{"trade_date with dashes", &OTCBondBestQuoteParams{TSCode: "200013.BC", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &OTCBondBestQuoteParams{TSCode: "200013.BC", TradeDate: "20180532"}},
		{"start_date with dashes", &OTCBondBestQuoteParams{TSCode: "200013.BC", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &OTCBondBestQuoteParams{TSCode: "200013.BC", StartDate: "20180532"}},
		{"end_date with dashes", &OTCBondBestQuoteParams{TSCode: "200013.BC", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &OTCBondBestQuoteParams{TSCode: "200013.BC", EndDate: "20180532"}},
		{"unknown field", &OTCBondBestQuoteParams{TSCode: "200013.BC", Fields: []string{OTCBondBestQuoteFieldTradeDate, "gross_margin"}}},
		{"empty field", &OTCBondBestQuoteParams{TSCode: "200013.BC", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.OTCBondBestQuote(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestOTCBondBestQuoteInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &OTCBondBestQuoteParams{
		TSCode: "200013.BC",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.OTCBondBestQuote(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestOTCBondBestQuoteDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.OTCBondBestQuote(context.Background(), &OTCBondBestQuoteParams{
		TSCode: "200013.BC",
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

func TestOTCBondBestQuoteDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","best_buy_yield"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.OTCBondBestQuote(context.Background(), &OTCBondBestQuoteParams{
		TSCode: "200013.BC",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestOTCBondBestQuoteParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params OTCBondBestQuoteParams
		want   string
	}{
		{
			name: "every parameter",
			params: OTCBondBestQuoteParams{
				TradeDate: "20240329",
				StartDate: "20240325",
				EndDate:   "20240329",
				TSCode:    "200013.BC",
			},
			want: `{"trade_date":"20240329","start_date":"20240325","end_date":"20240329","ts_code":"200013.BC"}`,
		},
		{
			name:   "no parameter",
			params: OTCBondBestQuoteParams{},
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
