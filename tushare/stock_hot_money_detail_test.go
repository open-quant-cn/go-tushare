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

func TestStockHotMoneyDetail(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","ts_name","hm_name","buy_amount","sell_amount"],"items":[["20230815","000001.SZ","平安银行","章盟主",1000000,500000],["20230815","600000.SH","浦发银行","炒股养家",800000,300000]]}}`))
	})

	items, err := api.HotMoneyDetail(context.Background(), &StockHotMoneyDetailParams{
		TradeDate: "20230815",
		Fields: []string{
			StockHotMoneyDetailFieldTradeDate,
			StockHotMoneyDetailFieldTSCode,
			StockHotMoneyDetailFieldTSName,
			StockHotMoneyDetailFieldHmName,
			StockHotMoneyDetailFieldBuyAmount,
			StockHotMoneyDetailFieldSellAmount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "hm_detail" {
		t.Fatalf("expected api_name %q, got %v", "hm_detail", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,ts_name,hm_name,buy_amount,sell_amount" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,ts_name,hm_name,buy_amount,sell_amount", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20230815" {
		t.Fatalf("expected trade_date %q, got %v", "20230815", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20230815" {
		t.Errorf("expected trade_date %q, got %q", "20230815", first.TradeDate)
	}
	if first.TSCode != "000001.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000001.SZ", first.TSCode)
	}
	if first.TSName != "平安银行" {
		t.Errorf("expected ts_name %q, got %q", "平安银行", first.TSName)
	}
	if first.HmName != "章盟主" {
		t.Errorf("expected hm_name %q, got %q", "章盟主", first.HmName)
	}
	if first.BuyAmount != 1000000 {
		t.Errorf("expected buy_amount %v, got %v", 1000000, first.BuyAmount)
	}
	if first.SellAmount != 500000 {
		t.Errorf("expected sell_amount %v, got %v", 500000, first.SellAmount)
	}

	second := items[1]
	if second.TradeDate != "20230815" {
		t.Errorf("expected trade_date %q, got %q", "20230815", second.TradeDate)
	}
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.TSName != "浦发银行" {
		t.Errorf("expected ts_name %q, got %q", "浦发银行", second.TSName)
	}
	if second.HmName != "炒股养家" {
		t.Errorf("expected hm_name %q, got %q", "炒股养家", second.HmName)
	}
	if second.BuyAmount != 800000 {
		t.Errorf("expected buy_amount %v, got %v", 800000, second.BuyAmount)
	}
	if second.SellAmount != 300000 {
		t.Errorf("expected sell_amount %v, got %v", 300000, second.SellAmount)
	}
}

func TestStockHotMoneyDetailAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","ts_name","buy_amount","sell_amount","net_amount","hm_name","hm_orgs","tag"],"items":[["trade_date","ts_code","ts_name",4.5,5.5,6.5,"hm_name","hm_orgs","tag"]]}}`))
	})

	items, err := api.HotMoneyDetail(context.Background(), &StockHotMoneyDetailParams{
		TradeDate: "20230815",
		Fields:    StockHotMoneyDetailFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,ts_name,buy_amount,sell_amount,net_amount,hm_name,hm_orgs,tag"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockHotMoneyDetailItem{
		TradeDate:  "trade_date",
		TSCode:     "ts_code",
		TSName:     "ts_name",
		BuyAmount:  4.5,
		SellAmount: 5.5,
		NetAmount:  6.5,
		HmName:     "hm_name",
		HmOrgs:     "hm_orgs",
		Tag:        "tag",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockHotMoneyDetailAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.HotMoneyDetail(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockHotMoneyDetailWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.HotMoneyDetail(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockHotMoneyDetailAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.HotMoneyDetail(context.Background(), &StockHotMoneyDetailParams{
		TradeDate: "20230815",
		TSCode:    "600000.SH",
		HMName:    "章盟主",
		StartDate: "20230814",
		EndDate:   "20230815",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20230815",
		"ts_code":    "600000.SH",
		"hm_name":    "章盟主",
		"start_date": "20230814",
		"end_date":   "20230815",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockHotMoneyDetailInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockHotMoneyDetailParams
	}{
		{"trade_date with dashes", &StockHotMoneyDetailParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockHotMoneyDetailParams{TradeDate: "20180532"}},
		{"ts_code without suffix", &StockHotMoneyDetailParams{TradeDate: "20230815", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockHotMoneyDetailParams{TradeDate: "20230815", TSCode: "600000.HK"}},
		{"ts_code with a space", &StockHotMoneyDetailParams{TradeDate: "20230815", TSCode: "600000.SH, 600036.SH"}},
		{"start_date with dashes", &StockHotMoneyDetailParams{TradeDate: "20230815", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockHotMoneyDetailParams{TradeDate: "20230815", StartDate: "20180532"}},
		{"end_date with dashes", &StockHotMoneyDetailParams{TradeDate: "20230815", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockHotMoneyDetailParams{TradeDate: "20230815", EndDate: "20180532"}},
		{"unknown field", &StockHotMoneyDetailParams{TradeDate: "20230815", Fields: []string{StockHotMoneyDetailFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockHotMoneyDetailParams{TradeDate: "20230815", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HotMoneyDetail(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockHotMoneyDetailInvalidRequestOption(t *testing.T) {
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

	params := &StockHotMoneyDetailParams{
		TradeDate: "20230815",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HotMoneyDetail(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockHotMoneyDetailDoesNotPaginate(t *testing.T) {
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

	if _, err := api.HotMoneyDetail(context.Background(), &StockHotMoneyDetailParams{
		TradeDate: "20230815",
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

func TestStockHotMoneyDetailDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","buy_amount"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.HotMoneyDetail(context.Background(), &StockHotMoneyDetailParams{
		TradeDate: "20230815",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockHotMoneyDetailParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockHotMoneyDetailParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockHotMoneyDetailParams{
				TradeDate: "20230815",
				TSCode:    "600000.SH",
				HMName:    "章盟主",
				StartDate: "20230814",
				EndDate:   "20230815",
			},
			want: `{"trade_date":"20230815","ts_code":"600000.SH","hm_name":"章盟主","start_date":"20230814","end_date":"20230815"}`,
		},
		{
			name:   "no parameter",
			params: StockHotMoneyDetailParams{},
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
