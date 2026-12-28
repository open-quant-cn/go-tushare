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

func TestStockSevereAbnormalMovement(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","name","reason","period"],"items":[["600000.SH","20180502","浦发银行","连续十个交易日内收盘价格涨幅偏离值累计达到100%","20180420-20180502"],["600000.SH","20180830","万科A","连续十个交易日内收盘价格跌幅偏离值累计达到100%","20180817-20180830"]]}}`))
	})

	items, err := api.StockSevereAbnormalMovement(context.Background(), &StockSevereAbnormalMovementParams{
		Fields: []string{
			StockSevereAbnormalMovementFieldTSCode,
			StockSevereAbnormalMovementFieldTradeDate,
			StockSevereAbnormalMovementFieldName,
			StockSevereAbnormalMovementFieldReason,
			StockSevereAbnormalMovementFieldPeriod,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stk_high_shock" {
		t.Fatalf("expected api_name %q, got %v", "stk_high_shock", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,name,reason,period" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,name,reason,period", got)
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
	if first.Name != "浦发银行" {
		t.Errorf("expected name %q, got %q", "浦发银行", first.Name)
	}
	if first.Reason != "连续十个交易日内收盘价格涨幅偏离值累计达到100%" {
		t.Errorf("expected reason %q, got %q", "连续十个交易日内收盘价格涨幅偏离值累计达到100%", first.Reason)
	}
	if first.Period != "20180420-20180502" {
		t.Errorf("expected period %q, got %q", "20180420-20180502", first.Period)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.TradeDate != "20180830" {
		t.Errorf("expected trade_date %q, got %q", "20180830", second.TradeDate)
	}
	if second.Name != "万科A" {
		t.Errorf("expected name %q, got %q", "万科A", second.Name)
	}
	if second.Reason != "连续十个交易日内收盘价格跌幅偏离值累计达到100%" {
		t.Errorf("expected reason %q, got %q", "连续十个交易日内收盘价格跌幅偏离值累计达到100%", second.Reason)
	}
	if second.Period != "20180817-20180830" {
		t.Errorf("expected period %q, got %q", "20180817-20180830", second.Period)
	}
}

func TestStockSevereAbnormalMovementAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","name","trade_market","reason","period"],"items":[["ts_code","trade_date","name","trade_market","reason","period"]]}}`))
	})

	items, err := api.StockSevereAbnormalMovement(context.Background(), &StockSevereAbnormalMovementParams{
		Fields: stockSevereAbnormalMovementFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,name,trade_market,reason,period"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSevereAbnormalMovementItem{
		TSCode:      "ts_code",
		TradeDate:   "trade_date",
		Name:        "name",
		TradeMarket: "trade_market",
		Reason:      "reason",
		Period:      "period",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSevereAbnormalMovementAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.StockSevereAbnormalMovement(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSevereAbnormalMovementWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.StockSevereAbnormalMovement(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSevereAbnormalMovementAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.StockSevereAbnormalMovement(context.Background(), &StockSevereAbnormalMovementParams{
		TSCode:    "600000.SH",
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
		"trade_date": "20180502",
		"start_date": "20180101",
		"end_date":   "20180730",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSevereAbnormalMovementInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSevereAbnormalMovementParams
	}{
		{"ts_code without suffix", &StockSevereAbnormalMovementParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockSevereAbnormalMovementParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockSevereAbnormalMovementParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &StockSevereAbnormalMovementParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockSevereAbnormalMovementParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockSevereAbnormalMovementParams{StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockSevereAbnormalMovementParams{StartDate: "20180532"}},
		{"end_date with dashes", &StockSevereAbnormalMovementParams{EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockSevereAbnormalMovementParams{EndDate: "20180532"}},
		{"unknown field", &StockSevereAbnormalMovementParams{Fields: []string{StockSevereAbnormalMovementFieldTSCode, "gross_margin"}}},
		{"empty field", &StockSevereAbnormalMovementParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.StockSevereAbnormalMovement(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSevereAbnormalMovementInvalidRequestOption(t *testing.T) {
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

	params := &StockSevereAbnormalMovementParams{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.StockSevereAbnormalMovement(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSevereAbnormalMovementDoesNotPaginate(t *testing.T) {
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

	if _, err := api.StockSevereAbnormalMovement(context.Background(), &StockSevereAbnormalMovementParams{}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockSevereAbnormalMovementDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date"],"items":[["600000.SH",20180502]]}}`))
	})

	items, err := api.StockSevereAbnormalMovement(context.Background(), &StockSevereAbnormalMovementParams{})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSevereAbnormalMovementParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSevereAbnormalMovementParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSevereAbnormalMovementParams{
				TSCode:    "600000.SH",
				TradeDate: "20180502",
				StartDate: "20180101",
				EndDate:   "20180730",
			},
			want: `{"ts_code":"600000.SH","trade_date":"20180502","start_date":"20180101","end_date":"20180730"}`,
		},
		{
			name:   "no parameter",
			params: StockSevereAbnormalMovementParams{},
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
