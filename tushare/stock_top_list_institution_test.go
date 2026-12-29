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

func TestStockTopListInstitution(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","exalter","side","net_buy"],"items":[["20210524","000592.SZ","机构专用","0",-5966159.62],["20210524","000592.SZ","华泰证券股份有限公司深圳益田路荣超商务中心证券营业部","1",33114277.81]]}}`))
	})

	items, err := api.TopListInstitution(context.Background(), &StockTopListInstitutionParams{
		TradeDate: "20210524",
		Fields: []string{
			StockTopListInstitutionFieldTradeDate,
			StockTopListInstitutionFieldTSCode,
			StockTopListInstitutionFieldExalter,
			StockTopListInstitutionFieldSide,
			StockTopListInstitutionFieldNetBuy,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "top_inst" {
		t.Fatalf("expected api_name %q, got %v", "top_inst", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,exalter,side,net_buy" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,exalter,side,net_buy", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20210524" {
		t.Fatalf("expected trade_date %q, got %v", "20210524", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20210524" {
		t.Errorf("expected trade_date %q, got %q", "20210524", first.TradeDate)
	}
	if first.TSCode != "000592.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000592.SZ", first.TSCode)
	}
	if first.Exalter != "机构专用" {
		t.Errorf("expected exalter %q, got %q", "机构专用", first.Exalter)
	}
	if first.Side != "0" {
		t.Errorf("expected side %q, got %q", "0", first.Side)
	}
	if first.NetBuy != -5966159.62 {
		t.Errorf("expected net_buy %v, got %v", -5966159.62, first.NetBuy)
	}

	second := items[1]
	if second.TradeDate != "20210524" {
		t.Errorf("expected trade_date %q, got %q", "20210524", second.TradeDate)
	}
	if second.TSCode != "000592.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000592.SZ", second.TSCode)
	}
	if second.Exalter != "华泰证券股份有限公司深圳益田路荣超商务中心证券营业部" {
		t.Errorf("expected exalter %q, got %q", "华泰证券股份有限公司深圳益田路荣超商务中心证券营业部", second.Exalter)
	}
	if second.Side != "1" {
		t.Errorf("expected side %q, got %q", "1", second.Side)
	}
	if second.NetBuy != 33114277.81 {
		t.Errorf("expected net_buy %v, got %v", 33114277.81, second.NetBuy)
	}
}

func TestStockTopListInstitutionAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","exalter","side","buy","buy_rate","sell","sell_rate","net_buy","reason"],"items":[["trade_date","ts_code","exalter","side",5.5,6.5,7.5,8.5,9.5,"reason"]]}}`))
	})

	items, err := api.TopListInstitution(context.Background(), &StockTopListInstitutionParams{
		TradeDate: "20210524",
		Fields:    stockTopListInstitutionFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,exalter,side,buy,buy_rate,sell,sell_rate,net_buy,reason"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockTopListInstitutionItem{
		TradeDate: "trade_date",
		TSCode:    "ts_code",
		Exalter:   "exalter",
		Side:      "side",
		Buy:       5.5,
		BuyRate:   6.5,
		Sell:      7.5,
		SellRate:  8.5,
		NetBuy:    9.5,
		Reason:    "reason",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockTopListInstitutionAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.TopListInstitution(context.Background(), &StockTopListInstitutionParams{
		TradeDate: "20210524",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockTopListInstitutionWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.TopListInstitution(context.Background(), &StockTopListInstitutionParams{
		TradeDate: "20210524",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockTopListInstitutionAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.TopListInstitution(context.Background(), &StockTopListInstitutionParams{
		TradeDate: "20210524",
		TSCode:    "600000.SH",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20210524",
		"ts_code":    "600000.SH",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockTopListInstitutionInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockTopListInstitutionParams
	}{
		{"no parameter", nil},
		{"missing trade_date", &StockTopListInstitutionParams{}},
		{"trade_date with dashes", &StockTopListInstitutionParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockTopListInstitutionParams{TradeDate: "20180532"}},
		{"ts_code without suffix", &StockTopListInstitutionParams{TradeDate: "20210524", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockTopListInstitutionParams{TradeDate: "20210524", TSCode: "600000.HK"}},
		{"ts_code with a space", &StockTopListInstitutionParams{TradeDate: "20210524", TSCode: "600000.SH, 600036.SH"}},
		{"unknown field", &StockTopListInstitutionParams{TradeDate: "20210524", Fields: []string{StockTopListInstitutionFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockTopListInstitutionParams{TradeDate: "20210524", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.TopListInstitution(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockTopListInstitutionInvalidRequestOption(t *testing.T) {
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

	params := &StockTopListInstitutionParams{
		TradeDate: "20210524",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.TopListInstitution(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockTopListInstitutionDoesNotPaginate(t *testing.T) {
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

	if _, err := api.TopListInstitution(context.Background(), &StockTopListInstitutionParams{
		TradeDate: "20210524",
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

func TestStockTopListInstitutionDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","buy"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.TopListInstitution(context.Background(), &StockTopListInstitutionParams{
		TradeDate: "20210524",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockTopListInstitutionParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockTopListInstitutionParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockTopListInstitutionParams{
				TradeDate: "20210524",
				TSCode:    "600000.SH",
			},
			want: `{"trade_date":"20210524","ts_code":"600000.SH"}`,
		},
		{
			name:   "no parameter",
			params: StockTopListInstitutionParams{},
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
