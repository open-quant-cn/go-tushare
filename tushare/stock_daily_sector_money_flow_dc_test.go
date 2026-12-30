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

func TestStockDailySectorMoneyFlowDC(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","content_type","ts_code","name","net_amount"],"items":[["20240927","行业","BK0447","互联网服务",3056382208],["20240927","行业","BK0473","证券",2875528704]]}}`))
	})

	items, err := api.DailySectorMoneyFlowDC(context.Background(), &StockDailySectorMoneyFlowDCParams{
		TradeDate: "20240927",
		Fields: []string{
			StockDailySectorMoneyFlowDCFieldTradeDate,
			StockDailySectorMoneyFlowDCFieldContentType,
			StockDailySectorMoneyFlowDCFieldTSCode,
			StockDailySectorMoneyFlowDCFieldName,
			StockDailySectorMoneyFlowDCFieldNetAmount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "moneyflow_ind_dc" {
		t.Fatalf("expected api_name %q, got %v", "moneyflow_ind_dc", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,content_type,ts_code,name,net_amount" {
		t.Fatalf("expected fields %q, got %v", "trade_date,content_type,ts_code,name,net_amount", got)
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
	if first.ContentType != "行业" {
		t.Errorf("expected content_type %q, got %q", "行业", first.ContentType)
	}
	if first.TSCode != "BK0447" {
		t.Errorf("expected ts_code %q, got %q", "BK0447", first.TSCode)
	}
	if first.Name != "互联网服务" {
		t.Errorf("expected name %q, got %q", "互联网服务", first.Name)
	}
	if first.NetAmount != 3056382208 {
		t.Errorf("expected net_amount %v, got %v", 3056382208, first.NetAmount)
	}

	second := items[1]
	if second.TradeDate != "20240927" {
		t.Errorf("expected trade_date %q, got %q", "20240927", second.TradeDate)
	}
	if second.ContentType != "行业" {
		t.Errorf("expected content_type %q, got %q", "行业", second.ContentType)
	}
	if second.TSCode != "BK0473" {
		t.Errorf("expected ts_code %q, got %q", "BK0473", second.TSCode)
	}
	if second.Name != "证券" {
		t.Errorf("expected name %q, got %q", "证券", second.Name)
	}
	if second.NetAmount != 2875528704 {
		t.Errorf("expected net_amount %v, got %v", 2875528704, second.NetAmount)
	}
}

func TestStockDailySectorMoneyFlowDCAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","content_type","ts_code","name","pct_change","close","net_amount","net_amount_rate","buy_elg_amount","buy_elg_amount_rate","buy_lg_amount","buy_lg_amount_rate","buy_md_amount","buy_md_amount_rate","buy_sm_amount","buy_sm_amount_rate","buy_sm_amount_stock","rank"],"items":[["trade_date","content_type","ts_code","name",5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,"buy_sm_amount_stock",18]]}}`))
	})

	items, err := api.DailySectorMoneyFlowDC(context.Background(), &StockDailySectorMoneyFlowDCParams{
		TradeDate: "20240927",
		Fields:    StockDailySectorMoneyFlowDCFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,content_type,ts_code,name,pct_change,close,net_amount,net_amount_rate,buy_elg_amount,buy_elg_amount_rate,buy_lg_amount,buy_lg_amount_rate,buy_md_amount,buy_md_amount_rate,buy_sm_amount,buy_sm_amount_rate,buy_sm_amount_stock,rank"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailySectorMoneyFlowDCItem{
		TradeDate:        "trade_date",
		ContentType:      "content_type",
		TSCode:           "ts_code",
		Name:             "name",
		PctChange:        5.5,
		Close:            6.5,
		NetAmount:        7.5,
		NetAmountRate:    8.5,
		BuyElgAmount:     9.5,
		BuyElgAmountRate: 10.5,
		BuyLgAmount:      11.5,
		BuyLgAmountRate:  12.5,
		BuyMdAmount:      13.5,
		BuyMdAmountRate:  14.5,
		BuySmAmount:      15.5,
		BuySmAmountRate:  16.5,
		BuySmAmountStock: "buy_sm_amount_stock",
		Rank:             18,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailySectorMoneyFlowDCAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailySectorMoneyFlowDC(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailySectorMoneyFlowDCWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailySectorMoneyFlowDC(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailySectorMoneyFlowDCAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailySectorMoneyFlowDC(context.Background(), &StockDailySectorMoneyFlowDCParams{
		TSCode:      "BK0447",
		TradeDate:   "20240927",
		StartDate:   "20240901",
		EndDate:     "20240927",
		ContentType: "行业",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":      "BK0447",
		"trade_date":   "20240927",
		"start_date":   "20240901",
		"end_date":     "20240927",
		"content_type": "行业",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailySectorMoneyFlowDCInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailySectorMoneyFlowDCParams
	}{
		{"trade_date with dashes", &StockDailySectorMoneyFlowDCParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailySectorMoneyFlowDCParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockDailySectorMoneyFlowDCParams{TradeDate: "20240927", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailySectorMoneyFlowDCParams{TradeDate: "20240927", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailySectorMoneyFlowDCParams{TradeDate: "20240927", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailySectorMoneyFlowDCParams{TradeDate: "20240927", EndDate: "20180532"}},
		{"unknown field", &StockDailySectorMoneyFlowDCParams{TradeDate: "20240927", Fields: []string{StockDailySectorMoneyFlowDCFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockDailySectorMoneyFlowDCParams{TradeDate: "20240927", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailySectorMoneyFlowDC(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailySectorMoneyFlowDCInvalidRequestOption(t *testing.T) {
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

	params := &StockDailySectorMoneyFlowDCParams{
		TradeDate: "20240927",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailySectorMoneyFlowDC(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailySectorMoneyFlowDCDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailySectorMoneyFlowDC(context.Background(), &StockDailySectorMoneyFlowDCParams{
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

func TestStockDailySectorMoneyFlowDCDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","pct_change"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailySectorMoneyFlowDC(context.Background(), &StockDailySectorMoneyFlowDCParams{
		TradeDate: "20240927",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailySectorMoneyFlowDCParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailySectorMoneyFlowDCParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailySectorMoneyFlowDCParams{
				TSCode:      "BK0447",
				TradeDate:   "20240927",
				StartDate:   "20240901",
				EndDate:     "20240927",
				ContentType: "行业",
			},
			want: `{"ts_code":"BK0447","trade_date":"20240927","start_date":"20240901","end_date":"20240927","content_type":"行业"}`,
		},
		{
			name:   "no parameter",
			params: StockDailySectorMoneyFlowDCParams{},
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
