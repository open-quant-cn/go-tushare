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

func TestStockTenderOffer(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","exchange","offer_code","today_account"],"items":[["600000.SH","20180502","SSE","AO123456",1218],["600000.SH","20180830","SZSE","SZ123456",1234]]}}`))
	})

	items, err := api.TenderOffer(context.Background(), &StockTenderOfferParams{
		Fields: []string{
			StockTenderOfferFieldTSCode,
			StockTenderOfferFieldTradeDate,
			StockTenderOfferFieldExchange,
			StockTenderOfferFieldOfferCode,
			StockTenderOfferFieldTodayAccount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "tender_offer" {
		t.Fatalf("expected api_name %q, got %v", "tender_offer", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,exchange,offer_code,today_account" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,exchange,offer_code,today_account", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.TradeDate != "20180502" {
		t.Errorf("expected trade_date %q, got %q", "20180502", first.TradeDate)
	}
	if first.Exchange != "SSE" {
		t.Errorf("expected exchange %q, got %q", "SSE", first.Exchange)
	}
	if first.OfferCode != "AO123456" {
		t.Errorf("expected offer_code %q, got %q", "AO123456", first.OfferCode)
	}
	if first.TodayAccount != 1218 {
		t.Errorf("expected today_account %v, got %v", 1218, first.TodayAccount)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.TradeDate != "20180830" {
		t.Errorf("expected trade_date %q, got %q", "20180830", second.TradeDate)
	}
	if second.Exchange != "SZSE" {
		t.Errorf("expected exchange %q, got %q", "SZSE", second.Exchange)
	}
	if second.OfferCode != "SZ123456" {
		t.Errorf("expected offer_code %q, got %q", "SZ123456", second.OfferCode)
	}
	if second.TodayAccount != 1234 {
		t.Errorf("expected today_account %v, got %v", 1234, second.TodayAccount)
	}
}

func TestStockTenderOfferAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","exchange","offer_code","biz_type","offer_type","acquirer","start_date","end_date","residual","share_type","today_account","today_share","today_ratio","withdraw_account","withdraw_share","net_account","net_share"],"items":[["ts_code","trade_date","exchange","offer_code","biz_type","offer_type","acquirer","start_date","end_date","residual","share_type",12,13.5,14.5,15,16.5,17,18.5]]}}`))
	})

	items, err := api.TenderOffer(context.Background(), &StockTenderOfferParams{
		Fields: StockTenderOfferFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,exchange,offer_code,biz_type,offer_type,acquirer,start_date,end_date,residual,share_type,today_account,today_share,today_ratio,withdraw_account,withdraw_share,net_account,net_share"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockTenderOfferItem{
		TSCode:          "ts_code",
		TradeDate:       "trade_date",
		Exchange:        "exchange",
		OfferCode:       "offer_code",
		BizType:         "biz_type",
		OfferType:       "offer_type",
		Acquirer:        "acquirer",
		StartDate:       "start_date",
		EndDate:         "end_date",
		Residual:        "residual",
		ShareType:       "share_type",
		TodayAccount:    12,
		TodayShare:      13.5,
		TodayRatio:      14.5,
		WithdrawAccount: 15,
		WithdrawShare:   16.5,
		NetAccount:      17,
		NetShare:        18.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockTenderOfferAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.TenderOffer(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockTenderOfferWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.TenderOffer(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockTenderOfferAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.TenderOffer(context.Background(), &StockTenderOfferParams{
		TSCode:    "600000.SH",
		Exchange:  ExchangeSSE,
		TradeDate: "20180502",
		StartDate: "20180101",
		EndDate:   "20180730",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"exchange":   "SSE",
		"trade_date": "20180502",
		"start_date": "20180101",
		"end_date":   "20180730",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockTenderOfferInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockTenderOfferParams
	}{
		{"ts_code without suffix", &StockTenderOfferParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockTenderOfferParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockTenderOfferParams{TSCode: "600000.SH, 600036.SH"}},
		{"unknown exchange", &StockTenderOfferParams{Exchange: "CFFEX"}},
		{"trade_date with dashes", &StockTenderOfferParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockTenderOfferParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockTenderOfferParams{StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockTenderOfferParams{StartDate: "20180532"}},
		{"end_date with dashes", &StockTenderOfferParams{EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockTenderOfferParams{EndDate: "20180532"}},
		{"unknown field", &StockTenderOfferParams{Fields: []string{StockTenderOfferFieldTSCode, "gross_margin"}}},
		{"empty field", &StockTenderOfferParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.TenderOffer(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockTenderOfferInvalidRequestOption(t *testing.T) {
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

	params := &StockTenderOfferParams{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.TenderOffer(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockTenderOfferDoesNotPaginate(t *testing.T) {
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

	if _, err := api.TenderOffer(context.Background(), &StockTenderOfferParams{}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockTenderOfferDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","today_account"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.TenderOffer(context.Background(), &StockTenderOfferParams{})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockTenderOfferParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockTenderOfferParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockTenderOfferParams{
				TSCode:    "600000.SH",
				Exchange:  ExchangeSSE,
				TradeDate: "20180502",
				StartDate: "20180101",
				EndDate:   "20180730",
			},
			want: `{"ts_code":"600000.SH","exchange":"SSE","trade_date":"20180502","start_date":"20180101","end_date":"20180730"}`,
		},
		{
			name:   "no parameter",
			params: StockTenderOfferParams{},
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
