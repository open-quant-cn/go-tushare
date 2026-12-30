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

func TestFXDailyBar(t *testing.T) {
	var body map[string]any

	api := newForexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","bid_open","bid_close","bid_high","bid_low","ask_open","ask_close","ask_high","ask_low","tick_qty","exchange"],"items":[["USDCNH.FXCM","20190524",6.9261,6.9326,6.9342,6.9248,6.9277,6.9330,6.9347,6.9252,18080,"FXCM"],["USDCNH.FXCM","20190523",6.9309,6.9261,6.9431,6.9253,6.9376,6.9277,6.9436,6.9261,105229,"FXCM"]]}}`))
	})

	items, err := api.FXDailyBar(context.Background(), &FXDailyBarParams{
		TSCode:    "USDCNH.FXCM",
		StartDate: "20190101",
		EndDate:   "20190524",
		Fields: []string{
			FXDailyBarFieldTSCode,
			FXDailyBarFieldTradeDate,
			FXDailyBarFieldBidOpen,
			FXDailyBarFieldBidClose,
			FXDailyBarFieldBidHigh,
			FXDailyBarFieldBidLow,
			FXDailyBarFieldAskOpen,
			FXDailyBarFieldAskClose,
			FXDailyBarFieldAskHigh,
			FXDailyBarFieldAskLow,
			FXDailyBarFieldTickQty,
			FXDailyBarFieldExchange,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fx_daily" {
		t.Fatalf("expected api_name %q, got %v", "fx_daily", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,bid_open,bid_close,bid_high,bid_low,ask_open,ask_close,ask_high,ask_low,tick_qty,exchange" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,bid_open,bid_close,bid_high,bid_low,ask_open,ask_close,ask_high,ask_low,tick_qty,exchange", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "USDCNH.FXCM" {
		t.Fatalf("expected ts_code %q, got %v", "USDCNH.FXCM", got)
	}

	if got := params["start_date"]; got != "20190101" {
		t.Fatalf("expected start_date %q, got %v", "20190101", got)
	}

	if got := params["end_date"]; got != "20190524" {
		t.Fatalf("expected end_date %q, got %v", "20190524", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "USDCNH.FXCM" {
		t.Errorf("expected ts_code %q, got %q", "USDCNH.FXCM", first.TSCode)
	}
	if first.TradeDate != "20190524" {
		t.Errorf("expected trade_date %q, got %q", "20190524", first.TradeDate)
	}
	if first.BidOpen != 6.9261 {
		t.Errorf("expected bid_open %v, got %v", 6.9261, first.BidOpen)
	}
	if first.BidClose != 6.9326 {
		t.Errorf("expected bid_close %v, got %v", 6.9326, first.BidClose)
	}
	if first.BidHigh != 6.9342 {
		t.Errorf("expected bid_high %v, got %v", 6.9342, first.BidHigh)
	}
	if first.BidLow != 6.9248 {
		t.Errorf("expected bid_low %v, got %v", 6.9248, first.BidLow)
	}
	if first.AskOpen != 6.9277 {
		t.Errorf("expected ask_open %v, got %v", 6.9277, first.AskOpen)
	}
	if first.AskClose != 6.9330 {
		t.Errorf("expected ask_close %v, got %v", 6.9330, first.AskClose)
	}
	if first.AskHigh != 6.9347 {
		t.Errorf("expected ask_high %v, got %v", 6.9347, first.AskHigh)
	}
	if first.AskLow != 6.9252 {
		t.Errorf("expected ask_low %v, got %v", 6.9252, first.AskLow)
	}
	if first.TickQty != 18080 {
		t.Errorf("expected tick_qty %v, got %v", 18080, first.TickQty)
	}
	if first.Exchange != "FXCM" {
		t.Errorf("expected exchange %q, got %q", "FXCM", first.Exchange)
	}

	second := items[1]
	if second.TSCode != "USDCNH.FXCM" {
		t.Errorf("expected ts_code %q, got %q", "USDCNH.FXCM", second.TSCode)
	}
	if second.TradeDate != "20190523" {
		t.Errorf("expected trade_date %q, got %q", "20190523", second.TradeDate)
	}
	if second.BidOpen != 6.9309 {
		t.Errorf("expected bid_open %v, got %v", 6.9309, second.BidOpen)
	}
	if second.BidClose != 6.9261 {
		t.Errorf("expected bid_close %v, got %v", 6.9261, second.BidClose)
	}
	if second.BidHigh != 6.9431 {
		t.Errorf("expected bid_high %v, got %v", 6.9431, second.BidHigh)
	}
	if second.BidLow != 6.9253 {
		t.Errorf("expected bid_low %v, got %v", 6.9253, second.BidLow)
	}
	if second.AskOpen != 6.9376 {
		t.Errorf("expected ask_open %v, got %v", 6.9376, second.AskOpen)
	}
	if second.AskClose != 6.9277 {
		t.Errorf("expected ask_close %v, got %v", 6.9277, second.AskClose)
	}
	if second.AskHigh != 6.9436 {
		t.Errorf("expected ask_high %v, got %v", 6.9436, second.AskHigh)
	}
	if second.AskLow != 6.9261 {
		t.Errorf("expected ask_low %v, got %v", 6.9261, second.AskLow)
	}
	if second.TickQty != 105229 {
		t.Errorf("expected tick_qty %v, got %v", 105229, second.TickQty)
	}
	if second.Exchange != "FXCM" {
		t.Errorf("expected exchange %q, got %q", "FXCM", second.Exchange)
	}
}

func TestFXDailyBarAllFields(t *testing.T) {
	var body map[string]any

	api := newForexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","bid_open","bid_close","bid_high","bid_low","ask_open","ask_close","ask_high","ask_low","tick_qty","exchange"],"items":[["ts_code","trade_date",3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11,"exchange"]]}}`))
	})

	items, err := api.FXDailyBar(context.Background(), &FXDailyBarParams{
		TSCode:    "USDCNH.FXCM",
		StartDate: "20190101",
		EndDate:   "20190524",
		Fields:    FxDailyBarFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,bid_open,bid_close,bid_high,bid_low,ask_open,ask_close,ask_high,ask_low,tick_qty,exchange"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FXDailyBarItem{
		TSCode:    "ts_code",
		TradeDate: "trade_date",
		BidOpen:   3.5,
		BidClose:  4.5,
		BidHigh:   5.5,
		BidLow:    6.5,
		AskOpen:   7.5,
		AskClose:  8.5,
		AskHigh:   9.5,
		AskLow:    10.5,
		TickQty:   11,
		Exchange:  "exchange",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFXDailyBarAPIError(t *testing.T) {
	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FXDailyBar(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFXDailyBarWithoutData(t *testing.T) {
	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FXDailyBar(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFXDailyBarAllParams(t *testing.T) {
	var body map[string]any

	api := newForexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.FXDailyBar(context.Background(), &FXDailyBarParams{
		TSCode:    "USDCNH.FXCM",
		TradeDate: "20190524",
		StartDate: "20190101",
		EndDate:   "20190524",
		Exchange:  "FXCM",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "USDCNH.FXCM",
		"trade_date": "20190524",
		"start_date": "20190101",
		"end_date":   "20190524",
		"exchange":   "FXCM",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFXDailyBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FXDailyBarParams
	}{
		{"trade_date with dashes", &FXDailyBarParams{TSCode: "USDCNH.FXCM", StartDate: "20190101", EndDate: "20190524", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &FXDailyBarParams{TSCode: "USDCNH.FXCM", StartDate: "20190101", EndDate: "20190524", TradeDate: "20180532"}},
		{"start_date with dashes", &FXDailyBarParams{TSCode: "USDCNH.FXCM", EndDate: "20190524", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &FXDailyBarParams{TSCode: "USDCNH.FXCM", EndDate: "20190524", StartDate: "20180532"}},
		{"end_date with dashes", &FXDailyBarParams{TSCode: "USDCNH.FXCM", StartDate: "20190101", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &FXDailyBarParams{TSCode: "USDCNH.FXCM", StartDate: "20190101", EndDate: "20180532"}},
		{"unknown field", &FXDailyBarParams{TSCode: "USDCNH.FXCM", StartDate: "20190101", EndDate: "20190524", Fields: []string{FXDailyBarFieldTSCode, "gross_margin"}}},
		{"empty field", &FXDailyBarParams{TSCode: "USDCNH.FXCM", StartDate: "20190101", EndDate: "20190524", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FXDailyBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFXDailyBarInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &FXDailyBarParams{
		TSCode:    "USDCNH.FXCM",
		StartDate: "20190101",
		EndDate:   "20190524",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FXDailyBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFXDailyBarDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newForexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.FXDailyBar(context.Background(), &FXDailyBarParams{
		TSCode:    "USDCNH.FXCM",
		StartDate: "20190101",
		EndDate:   "20190524",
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

func TestFXDailyBarDecodeError(t *testing.T) {
	api := newForexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","bid_open"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.FXDailyBar(context.Background(), &FXDailyBarParams{
		TSCode:    "USDCNH.FXCM",
		StartDate: "20190101",
		EndDate:   "20190524",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFXDailyBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FXDailyBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: FXDailyBarParams{
				TSCode:    "USDCNH.FXCM",
				TradeDate: "20190524",
				StartDate: "20190101",
				EndDate:   "20190524",
				Exchange:  "FXCM",
			},
			want: `{"ts_code":"USDCNH.FXCM","trade_date":"20190524","start_date":"20190101","end_date":"20190524","exchange":"FXCM"}`,
		},
		{
			name:   "no parameter",
			params: FXDailyBarParams{},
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
