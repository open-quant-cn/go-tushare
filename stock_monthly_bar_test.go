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

func TestStockMonthlyBar(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","open","high","low","close","vol","amount"],"items":[["000001.SZ","20181031",10.81,11.46,10.71,11.18,9062500.14,10022820.0],["000001.SZ","20180928",10.39,10.78,9.92,10.76,7235319.55,7482596.0]]}}`))
	})

	items, err := api.MonthlyBar(context.Background(), &StockMonthlyBarParams{
		TSCode:    "000001.SZ",
		StartDate: "20180101",
		EndDate:   "20181101",
		Fields: []string{
			StockMonthlyBarFieldTSCode,
			StockMonthlyBarFieldTradeDate,
			StockMonthlyBarFieldOpen,
			StockMonthlyBarFieldHigh,
			StockMonthlyBarFieldLow,
			StockMonthlyBarFieldClose,
			StockMonthlyBarFieldVol,
			StockMonthlyBarFieldAmount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "monthly" {
		t.Fatalf("expected api_name %q, got %v", "monthly", got)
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

	if got := params["ts_code"]; got != "000001.SZ" {
		t.Fatalf("expected ts_code %q, got %v", "000001.SZ", got)
	}
	if got := params["start_date"]; got != "20180101" {
		t.Fatalf("expected start_date %q, got %v", "20180101", got)
	}
	if got := params["end_date"]; got != "20181101" {
		t.Fatalf("expected end_date %q, got %v", "20181101", got)
	}
	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "000001.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000001.SZ", first.TSCode)
	}
	if first.TradeDate != "20181031" {
		t.Errorf("expected trade_date %q, got %q", "20181031", first.TradeDate)
	}
	if first.Open != 10.81 {
		t.Errorf("expected open %v, got %v", 10.81, first.Open)
	}
	if first.High != 11.46 {
		t.Errorf("expected high %v, got %v", 11.46, first.High)
	}
	if first.Low != 10.71 {
		t.Errorf("expected low %v, got %v", 10.71, first.Low)
	}
	if first.Close != 11.18 {
		t.Errorf("expected close %v, got %v", 11.18, first.Close)
	}
	if first.Vol != 9062500.14 {
		t.Errorf("expected vol %v, got %v", 9062500.14, first.Vol)
	}
	if first.Amount != 10022820 {
		t.Errorf("expected amount %v, got %v", 10022820, first.Amount)
	}

	second := items[1]
	if second.TradeDate != "20180928" {
		t.Errorf("expected trade_date %q, got %q", "20180928", second.TradeDate)
	}
	if second.Close != 10.76 {
		t.Errorf("expected close %v, got %v", 10.76, second.Close)
	}
}

func TestStockMonthlyBarAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","open","high","low","pre_close","change","pct_chg","vol","amount"],"items":[["000001.SZ","20181031",11.18,10.81,11.46,10.71,10.76,0.42,3.90,9062500.14,10022820.0]]}}`))
	})

	items, err := api.MonthlyBar(context.Background(), &StockMonthlyBarParams{
		TradeDate: "20181031",
		Fields:    stockMonthlyBarFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,close,open,high,low,pre_close,change,pct_chg,vol,amount"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockMonthlyBarItem{
		TSCode:    "000001.SZ",
		TradeDate: "20181031",
		Close:     11.18,
		Open:      10.81,
		High:      11.46,
		Low:       10.71,
		PreClose:  10.76,
		Change:    0.42,
		PctChg:    3.90,
		Vol:       9062500.14,
		Amount:    10022820,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockMonthlyBarAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.MonthlyBar(context.Background(), &StockMonthlyBarParams{TSCode: "000001.SZ"})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockMonthlyBarWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.MonthlyBar(context.Background(), &StockMonthlyBarParams{TSCode: "000001.SZ"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockMonthlyBarAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.MonthlyBar(context.Background(), &StockMonthlyBarParams{
		TSCode:    "000001.SZ",
		TradeDate: "20181031",
		StartDate: "20180101",
		EndDate:   "20181101",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "000001.SZ",
		"trade_date": "20181031",
		"start_date": "20180101",
		"end_date":   "20181101",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockMonthlyBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockMonthlyBarParams
	}{
		{"no ts_code and no trade_date", nil},
		{"only a date range", &StockMonthlyBarParams{StartDate: "20180101", EndDate: "20181101"}},
		{"ts_code without suffix", &StockMonthlyBarParams{TSCode: "000001"}},
		{"ts_code with an unknown suffix", &StockMonthlyBarParams{TSCode: "000001.HK"}},
		{"ts_code with a space", &StockMonthlyBarParams{TSCode: "000001.SZ, 600000.SH"}},
		{"trade_date with dashes", &StockMonthlyBarParams{TradeDate: "2018-10-31"}},
		{"trade_date out of the calendar", &StockMonthlyBarParams{TradeDate: "20181032"}},
		{"start_date with dashes", &StockMonthlyBarParams{TSCode: "000001.SZ", StartDate: "2018-01-01"}},
		{"start_date out of the calendar", &StockMonthlyBarParams{TSCode: "000001.SZ", StartDate: "20180132"}},
		{"end_date with dashes", &StockMonthlyBarParams{TSCode: "000001.SZ", EndDate: "2018-11-01"}},
		{"end_date out of the calendar", &StockMonthlyBarParams{TSCode: "000001.SZ", EndDate: "20181132"}},
		{"unknown field", &StockMonthlyBarParams{TSCode: "000001.SZ", Fields: []string{StockMonthlyBarFieldClose, "industry"}}},
		{"empty field", &StockMonthlyBarParams{TSCode: "000001.SZ", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.MonthlyBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockMonthlyBarInvalidRequestOption(t *testing.T) {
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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.MonthlyBar(context.Background(), &StockMonthlyBarParams{TSCode: "000001.SZ"}, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockMonthlyBarDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["000001.SZ"]],"has_more":true}}`))
	})

	if _, err := api.MonthlyBar(context.Background(), &StockMonthlyBarParams{TSCode: "000001.SZ"}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockMonthlyBarDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","close"],"items":[["000001.SZ","11.18"]]}}`))
	})

	items, err := api.MonthlyBar(context.Background(), &StockMonthlyBarParams{TSCode: "000001.SZ"})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockMonthlyBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockMonthlyBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockMonthlyBarParams{
				TSCode:    "000001.SZ",
				TradeDate: "20181031",
				StartDate: "20180101",
				EndDate:   "20181101",
				Fields:    []string{StockMonthlyBarFieldOpen, StockMonthlyBarFieldClose},
			},
			want: `{"ts_code":"000001.SZ","trade_date":"20181031","start_date":"20180101","end_date":"20181101"}`,
		},
		{
			name:   "no parameter",
			params: StockMonthlyBarParams{},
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
