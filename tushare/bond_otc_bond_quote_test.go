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

func TestOTCBondQuote(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","qt_time","bank","ts_code","name","remain_maturity","buy_yield","sell_yield"],"items":[["20240329","08:11:02","浦发银行","200013.BC","20附息国债13","1年207天",1.9263,1.7977],["20240329","09:05:28","招商银行","200013.BC","20附息国债13","1年207天",1.895,1.835]]}}`))
	})

	items, err := api.OTCBondQuote(context.Background(), &OTCBondQuoteParams{
		TSCode: "200013.BC",
		Fields: []string{
			OTCBondQuoteFieldTradeDate,
			OTCBondQuoteFieldQtTime,
			OTCBondQuoteFieldBank,
			OTCBondQuoteFieldTSCode,
			OTCBondQuoteFieldName,
			OTCBondQuoteFieldRemainMaturity,
			OTCBondQuoteFieldBuyYield,
			OTCBondQuoteFieldSellYield,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "bc_otcqt" {
		t.Fatalf("expected api_name %q, got %v", "bc_otcqt", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,qt_time,bank,ts_code,name,remain_maturity,buy_yield,sell_yield" {
		t.Fatalf("expected fields %q, got %v", "trade_date,qt_time,bank,ts_code,name,remain_maturity,buy_yield,sell_yield", got)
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
	if first.TradeDate != "20240329" {
		t.Errorf("expected trade_date %q, got %q", "20240329", first.TradeDate)
	}
	if first.QtTime != "08:11:02" {
		t.Errorf("expected qt_time %q, got %q", "08:11:02", first.QtTime)
	}
	if first.Bank != "浦发银行" {
		t.Errorf("expected bank %q, got %q", "浦发银行", first.Bank)
	}
	if first.TSCode != "200013.BC" {
		t.Errorf("expected ts_code %q, got %q", "200013.BC", first.TSCode)
	}
	if first.Name != "20附息国债13" {
		t.Errorf("expected name %q, got %q", "20附息国债13", first.Name)
	}
	if first.RemainMaturity != "1年207天" {
		t.Errorf("expected remain_maturity %q, got %q", "1年207天", first.RemainMaturity)
	}
	if first.BuyYield != 1.9263 {
		t.Errorf("expected buy_yield %v, got %v", 1.9263, first.BuyYield)
	}
	if first.SellYield != 1.7977 {
		t.Errorf("expected sell_yield %v, got %v", 1.7977, first.SellYield)
	}

	second := items[1]
	if second.TradeDate != "20240329" {
		t.Errorf("expected trade_date %q, got %q", "20240329", second.TradeDate)
	}
	if second.QtTime != "09:05:28" {
		t.Errorf("expected qt_time %q, got %q", "09:05:28", second.QtTime)
	}
	if second.Bank != "招商银行" {
		t.Errorf("expected bank %q, got %q", "招商银行", second.Bank)
	}
	if second.TSCode != "200013.BC" {
		t.Errorf("expected ts_code %q, got %q", "200013.BC", second.TSCode)
	}
	if second.Name != "20附息国债13" {
		t.Errorf("expected name %q, got %q", "20附息国债13", second.Name)
	}
	if second.RemainMaturity != "1年207天" {
		t.Errorf("expected remain_maturity %q, got %q", "1年207天", second.RemainMaturity)
	}
	if second.BuyYield != 1.895 {
		t.Errorf("expected buy_yield %v, got %v", 1.895, second.BuyYield)
	}
	if second.SellYield != 1.835 {
		t.Errorf("expected sell_yield %v, got %v", 1.835, second.SellYield)
	}
}

func TestOTCBondQuoteAllFields(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","qt_time","bank","ts_code","name","maturity","remain_maturity","bond_type","coupon_rate","buy_price","sell_price","buy_yield","sell_yield"],"items":[["trade_date","qt_time","bank","ts_code","name","maturity","remain_maturity","bond_type",9.5,10.5,11.5,12.5,13.5]]}}`))
	})

	items, err := api.OTCBondQuote(context.Background(), &OTCBondQuoteParams{
		TSCode: "200013.BC",
		Fields: OtcBondQuoteFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,qt_time,bank,ts_code,name,maturity,remain_maturity,bond_type,coupon_rate,buy_price,sell_price,buy_yield,sell_yield"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &OTCBondQuoteItem{
		TradeDate:      "trade_date",
		QtTime:         "qt_time",
		Bank:           "bank",
		TSCode:         "ts_code",
		Name:           "name",
		Maturity:       "maturity",
		RemainMaturity: "remain_maturity",
		BondType:       "bond_type",
		CouponRate:     9.5,
		BuyPrice:       10.5,
		SellPrice:      11.5,
		BuyYield:       12.5,
		SellYield:      13.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestOTCBondQuoteAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.OTCBondQuote(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestOTCBondQuoteWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.OTCBondQuote(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestOTCBondQuoteAllParams(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.OTCBondQuote(context.Background(), &OTCBondQuoteParams{
		TradeDate: "20240329",
		StartDate: "20240325",
		EndDate:   "20240329",
		TSCode:    "200013.BC",
		Bank:      "浦发银行",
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
		"bank":       "浦发银行",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestOTCBondQuoteInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *OTCBondQuoteParams
	}{
		{"trade_date with dashes", &OTCBondQuoteParams{TSCode: "200013.BC", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &OTCBondQuoteParams{TSCode: "200013.BC", TradeDate: "20180532"}},
		{"start_date with dashes", &OTCBondQuoteParams{TSCode: "200013.BC", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &OTCBondQuoteParams{TSCode: "200013.BC", StartDate: "20180532"}},
		{"end_date with dashes", &OTCBondQuoteParams{TSCode: "200013.BC", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &OTCBondQuoteParams{TSCode: "200013.BC", EndDate: "20180532"}},
		{"unknown field", &OTCBondQuoteParams{TSCode: "200013.BC", Fields: []string{OTCBondQuoteFieldTradeDate, "gross_margin"}}},
		{"empty field", &OTCBondQuoteParams{TSCode: "200013.BC", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.OTCBondQuote(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestOTCBondQuoteInvalidRequestOption(t *testing.T) {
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

	params := &OTCBondQuoteParams{
		TSCode: "200013.BC",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.OTCBondQuote(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestOTCBondQuoteDoesNotPaginate(t *testing.T) {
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

	if _, err := api.OTCBondQuote(context.Background(), &OTCBondQuoteParams{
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

func TestOTCBondQuoteDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","coupon_rate"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.OTCBondQuote(context.Background(), &OTCBondQuoteParams{
		TSCode: "200013.BC",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestOTCBondQuoteParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params OTCBondQuoteParams
		want   string
	}{
		{
			name: "every parameter",
			params: OTCBondQuoteParams{
				TradeDate: "20240329",
				StartDate: "20240325",
				EndDate:   "20240329",
				TSCode:    "200013.BC",
				Bank:      "浦发银行",
			},
			want: `{"trade_date":"20240329","start_date":"20240325","end_date":"20240329","ts_code":"200013.BC","bank":"浦发银行"}`,
		},
		{
			name:   "no parameter",
			params: OTCBondQuoteParams{},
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
