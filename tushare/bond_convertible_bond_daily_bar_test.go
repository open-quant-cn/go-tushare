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

func TestConvertibleBondDailyBar(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","pre_close","open","high","low","close"],"items":[["110030.SH","20190719",104.7,104.71,104.96,104.54,104.66],["113008.SH","20190719",112.6,113.39,113.6,112.8,113.2]]}}`))
	})

	items, err := api.ConvertibleBondDailyBar(context.Background(), &ConvertibleBondDailyBarParams{
		TradeDate: "20190719",
		Fields: []string{
			ConvertibleBondDailyBarFieldTSCode,
			ConvertibleBondDailyBarFieldTradeDate,
			ConvertibleBondDailyBarFieldPreClose,
			ConvertibleBondDailyBarFieldOpen,
			ConvertibleBondDailyBarFieldHigh,
			ConvertibleBondDailyBarFieldLow,
			ConvertibleBondDailyBarFieldClose,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cb_daily" {
		t.Fatalf("expected api_name %q, got %v", "cb_daily", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,pre_close,open,high,low,close" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,pre_close,open,high,low,close", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20190719" {
		t.Fatalf("expected trade_date %q, got %v", "20190719", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "110030.SH" {
		t.Errorf("expected ts_code %q, got %q", "110030.SH", first.TSCode)
	}
	if first.TradeDate != "20190719" {
		t.Errorf("expected trade_date %q, got %q", "20190719", first.TradeDate)
	}
	if first.PreClose != 104.7 {
		t.Errorf("expected pre_close %v, got %v", 104.7, first.PreClose)
	}
	if first.Open != 104.71 {
		t.Errorf("expected open %v, got %v", 104.71, first.Open)
	}
	if first.High != 104.96 {
		t.Errorf("expected high %v, got %v", 104.96, first.High)
	}
	if first.Low != 104.54 {
		t.Errorf("expected low %v, got %v", 104.54, first.Low)
	}
	if first.Close != 104.66 {
		t.Errorf("expected close %v, got %v", 104.66, first.Close)
	}

	second := items[1]
	if second.TSCode != "113008.SH" {
		t.Errorf("expected ts_code %q, got %q", "113008.SH", second.TSCode)
	}
	if second.TradeDate != "20190719" {
		t.Errorf("expected trade_date %q, got %q", "20190719", second.TradeDate)
	}
	if second.PreClose != 112.6 {
		t.Errorf("expected pre_close %v, got %v", 112.6, second.PreClose)
	}
	if second.Open != 113.39 {
		t.Errorf("expected open %v, got %v", 113.39, second.Open)
	}
	if second.High != 113.6 {
		t.Errorf("expected high %v, got %v", 113.6, second.High)
	}
	if second.Low != 112.8 {
		t.Errorf("expected low %v, got %v", 112.8, second.Low)
	}
	if second.Close != 113.2 {
		t.Errorf("expected close %v, got %v", 113.2, second.Close)
	}
}

func TestConvertibleBondDailyBarAllFields(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","pre_close","open","high","low","close","change","pct_chg","vol","amount","bond_value","bond_over_rate","cb_value","cb_over_rate"],"items":[["ts_code","trade_date",3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5]]}}`))
	})

	items, err := api.ConvertibleBondDailyBar(context.Background(), &ConvertibleBondDailyBarParams{
		TradeDate: "20190719",
		Fields:    ConvertibleBondDailyBarFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,pre_close,open,high,low,close,change,pct_chg,vol,amount,bond_value,bond_over_rate,cb_value,cb_over_rate"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &ConvertibleBondDailyBarItem{
		TSCode:       "ts_code",
		TradeDate:    "trade_date",
		PreClose:     3.5,
		Open:         4.5,
		High:         5.5,
		Low:          6.5,
		Close:        7.5,
		Change:       8.5,
		PctChg:       9.5,
		Vol:          10.5,
		Amount:       11.5,
		BondValue:    12.5,
		BondOverRate: 13.5,
		CbValue:      14.5,
		CbOverRate:   15.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestConvertibleBondDailyBarAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ConvertibleBondDailyBar(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestConvertibleBondDailyBarWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ConvertibleBondDailyBar(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestConvertibleBondDailyBarAllParams(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ConvertibleBondDailyBar(context.Background(), &ConvertibleBondDailyBarParams{
		TSCode:    "110030.SH",
		TradeDate: "20190719",
		StartDate: "20190101",
		EndDate:   "20190719",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "110030.SH",
		"trade_date": "20190719",
		"start_date": "20190101",
		"end_date":   "20190719",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestConvertibleBondDailyBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *ConvertibleBondDailyBarParams
	}{
		{"ts_code without suffix", &ConvertibleBondDailyBarParams{TradeDate: "20190719", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &ConvertibleBondDailyBarParams{TradeDate: "20190719", TSCode: "600000.HK"}},
		{"ts_code with a space", &ConvertibleBondDailyBarParams{TradeDate: "20190719", TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &ConvertibleBondDailyBarParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &ConvertibleBondDailyBarParams{TradeDate: "20180532"}},
		{"start_date with dashes", &ConvertibleBondDailyBarParams{TradeDate: "20190719", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &ConvertibleBondDailyBarParams{TradeDate: "20190719", StartDate: "20180532"}},
		{"end_date with dashes", &ConvertibleBondDailyBarParams{TradeDate: "20190719", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &ConvertibleBondDailyBarParams{TradeDate: "20190719", EndDate: "20180532"}},
		{"unknown field", &ConvertibleBondDailyBarParams{TradeDate: "20190719", Fields: []string{ConvertibleBondDailyBarFieldTSCode, "gross_margin"}}},
		{"empty field", &ConvertibleBondDailyBarParams{TradeDate: "20190719", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondDailyBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondDailyBarInvalidRequestOption(t *testing.T) {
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

	params := &ConvertibleBondDailyBarParams{
		TradeDate: "20190719",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondDailyBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondDailyBarDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ConvertibleBondDailyBar(context.Background(), &ConvertibleBondDailyBarParams{
		TradeDate: "20190719",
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

func TestConvertibleBondDailyBarDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","pre_close"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ConvertibleBondDailyBar(context.Background(), &ConvertibleBondDailyBarParams{
		TradeDate: "20190719",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestConvertibleBondDailyBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params ConvertibleBondDailyBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: ConvertibleBondDailyBarParams{
				TSCode:    "110030.SH",
				TradeDate: "20190719",
				StartDate: "20190101",
				EndDate:   "20190719",
			},
			want: `{"ts_code":"110030.SH","trade_date":"20190719","start_date":"20190101","end_date":"20190719"}`,
		},
		{
			name:   "no parameter",
			params: ConvertibleBondDailyBarParams{},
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
