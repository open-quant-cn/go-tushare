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

func TestFundETFDailyBar(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","open","high","low","close","vol","amount"],"items":[["510330.SH","20250618",4.008,4.024,3.996,4.017,382896.0,153574.446],["510330.SH","20250617",4.015,4.022,4.0,4.014,440272.04,176617.125]]}}`))
	})

	items, err := api.ETFDailyBar(context.Background(), &FundETFDailyBarParams{
		TSCode: "510330.SH",
		Fields: []string{
			FundETFDailyBarFieldTSCode,
			FundETFDailyBarFieldTradeDate,
			FundETFDailyBarFieldOpen,
			FundETFDailyBarFieldHigh,
			FundETFDailyBarFieldLow,
			FundETFDailyBarFieldClose,
			FundETFDailyBarFieldVol,
			FundETFDailyBarFieldAmount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_daily" {
		t.Fatalf("expected api_name %q, got %v", "fund_daily", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,open,high,low,close,vol,amount" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,open,high,low,close,vol,amount", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "510330.SH" {
		t.Fatalf("expected ts_code %q, got %v", "510330.SH", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "510330.SH" {
		t.Errorf("expected ts_code %q, got %q", "510330.SH", first.TSCode)
	}
	if first.TradeDate != "20250618" {
		t.Errorf("expected trade_date %q, got %q", "20250618", first.TradeDate)
	}
	if first.Open != 4.008 {
		t.Errorf("expected open %v, got %v", 4.008, first.Open)
	}
	if first.High != 4.024 {
		t.Errorf("expected high %v, got %v", 4.024, first.High)
	}
	if first.Low != 3.996 {
		t.Errorf("expected low %v, got %v", 3.996, first.Low)
	}
	if first.Close != 4.017 {
		t.Errorf("expected close %v, got %v", 4.017, first.Close)
	}
	if first.Vol != 382896.0 {
		t.Errorf("expected vol %v, got %v", 382896.0, first.Vol)
	}
	if first.Amount != 153574.446 {
		t.Errorf("expected amount %v, got %v", 153574.446, first.Amount)
	}

	second := items[1]
	if second.TSCode != "510330.SH" {
		t.Errorf("expected ts_code %q, got %q", "510330.SH", second.TSCode)
	}
	if second.TradeDate != "20250617" {
		t.Errorf("expected trade_date %q, got %q", "20250617", second.TradeDate)
	}
	if second.Open != 4.015 {
		t.Errorf("expected open %v, got %v", 4.015, second.Open)
	}
	if second.High != 4.022 {
		t.Errorf("expected high %v, got %v", 4.022, second.High)
	}
	if second.Low != 4.0 {
		t.Errorf("expected low %v, got %v", 4.0, second.Low)
	}
	if second.Close != 4.014 {
		t.Errorf("expected close %v, got %v", 4.014, second.Close)
	}
	if second.Vol != 440272.04 {
		t.Errorf("expected vol %v, got %v", 440272.04, second.Vol)
	}
	if second.Amount != 176617.125 {
		t.Errorf("expected amount %v, got %v", 176617.125, second.Amount)
	}
}

func TestFundETFDailyBarAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","open","high","low","close","pre_close","change","pct_chg","vol","amount"],"items":[["ts_code","trade_date",3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5]]}}`))
	})

	items, err := api.ETFDailyBar(context.Background(), &FundETFDailyBarParams{
		TSCode: "510330.SH",
		Fields: FundETFDailyBarFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,open,high,low,close,pre_close,change,pct_chg,vol,amount"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundETFDailyBarItem{
		TSCode:    "ts_code",
		TradeDate: "trade_date",
		Open:      3.5,
		High:      4.5,
		Low:       5.5,
		Close:     6.5,
		PreClose:  7.5,
		Change:    8.5,
		PctChg:    9.5,
		Vol:       10.5,
		Amount:    11.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundETFDailyBarAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ETFDailyBar(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundETFDailyBarWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ETFDailyBar(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundETFDailyBarAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ETFDailyBar(context.Background(), &FundETFDailyBarParams{
		TSCode:    "510330.SH",
		TradeDate: "20250618",
		StartDate: "20250101",
		EndDate:   "20250618",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "510330.SH",
		"trade_date": "20250618",
		"start_date": "20250101",
		"end_date":   "20250618",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundETFDailyBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundETFDailyBarParams
	}{
		{"ts_code without suffix", &FundETFDailyBarParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &FundETFDailyBarParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &FundETFDailyBarParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &FundETFDailyBarParams{TSCode: "510330.SH", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &FundETFDailyBarParams{TSCode: "510330.SH", TradeDate: "20180532"}},
		{"start_date with dashes", &FundETFDailyBarParams{TSCode: "510330.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &FundETFDailyBarParams{TSCode: "510330.SH", StartDate: "20180532"}},
		{"end_date with dashes", &FundETFDailyBarParams{TSCode: "510330.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &FundETFDailyBarParams{TSCode: "510330.SH", EndDate: "20180532"}},
		{"unknown field", &FundETFDailyBarParams{TSCode: "510330.SH", Fields: []string{FundETFDailyBarFieldTSCode, "gross_margin"}}},
		{"empty field", &FundETFDailyBarParams{TSCode: "510330.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFDailyBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFDailyBarInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &FundETFDailyBarParams{
		TSCode: "510330.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFDailyBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFDailyBarDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.ETFDailyBar(context.Background(), &FundETFDailyBarParams{
		TSCode: "510330.SH",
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

func TestFundETFDailyBarDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","open"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ETFDailyBar(context.Background(), &FundETFDailyBarParams{
		TSCode: "510330.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundETFDailyBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundETFDailyBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundETFDailyBarParams{
				TSCode:    "510330.SH",
				TradeDate: "20250618",
				StartDate: "20250101",
				EndDate:   "20250618",
			},
			want: `{"ts_code":"510330.SH","trade_date":"20250618","start_date":"20250101","end_date":"20250618"}`,
		},
		{
			name:   "no parameter",
			params: FundETFDailyBarParams{},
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
