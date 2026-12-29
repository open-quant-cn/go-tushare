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

func TestFundDailySharesOutstanding(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","fd_share"],"items":[["150018.SZ","20200214",206733.2898],["150018.SZ","20200213",209274.0911]]}}`))
	})

	items, err := api.DailySharesOutstanding(context.Background(), &FundDailySharesOutstandingParams{
		TSCode: "150018.SZ",
		Fields: []string{
			FundDailySharesOutstandingFieldTSCode,
			FundDailySharesOutstandingFieldTradeDate,
			FundDailySharesOutstandingFieldFdShare,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_share" {
		t.Fatalf("expected api_name %q, got %v", "fund_share", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,fd_share" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,fd_share", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "150018.SZ" {
		t.Fatalf("expected ts_code %q, got %v", "150018.SZ", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "150018.SZ" {
		t.Errorf("expected ts_code %q, got %q", "150018.SZ", first.TSCode)
	}
	if first.TradeDate != "20200214" {
		t.Errorf("expected trade_date %q, got %q", "20200214", first.TradeDate)
	}
	if first.FdShare != 206733.2898 {
		t.Errorf("expected fd_share %v, got %v", 206733.2898, first.FdShare)
	}

	second := items[1]
	if second.TSCode != "150018.SZ" {
		t.Errorf("expected ts_code %q, got %q", "150018.SZ", second.TSCode)
	}
	if second.TradeDate != "20200213" {
		t.Errorf("expected trade_date %q, got %q", "20200213", second.TradeDate)
	}
	if second.FdShare != 209274.0911 {
		t.Errorf("expected fd_share %v, got %v", 209274.0911, second.FdShare)
	}
}

func TestFundDailySharesOutstandingAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","fd_share"],"items":[["ts_code","trade_date",3.5]]}}`))
	})

	items, err := api.DailySharesOutstanding(context.Background(), &FundDailySharesOutstandingParams{
		TSCode: "150018.SZ",
		Fields: fundDailySharesOutstandingFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,fd_share"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundDailySharesOutstandingItem{
		TSCode:    "ts_code",
		TradeDate: "trade_date",
		FdShare:   3.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundDailySharesOutstandingAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailySharesOutstanding(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundDailySharesOutstandingWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailySharesOutstanding(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundDailySharesOutstandingAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailySharesOutstanding(context.Background(), &FundDailySharesOutstandingParams{
		TSCode:    "150018.SZ",
		TradeDate: "20200214",
		StartDate: "20200101",
		EndDate:   "20200214",
		Market:    FundDailySharesOutstandingMarketSZ,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "150018.SZ",
		"trade_date": "20200214",
		"start_date": "20200101",
		"end_date":   "20200214",
		"market":     "SZ",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundDailySharesOutstandingInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundDailySharesOutstandingParams
	}{
		{"trade_date with dashes", &FundDailySharesOutstandingParams{TSCode: "150018.SZ", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &FundDailySharesOutstandingParams{TSCode: "150018.SZ", TradeDate: "20180532"}},
		{"start_date with dashes", &FundDailySharesOutstandingParams{TSCode: "150018.SZ", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &FundDailySharesOutstandingParams{TSCode: "150018.SZ", StartDate: "20180532"}},
		{"end_date with dashes", &FundDailySharesOutstandingParams{TSCode: "150018.SZ", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &FundDailySharesOutstandingParams{TSCode: "150018.SZ", EndDate: "20180532"}},
		{"unknown market", &FundDailySharesOutstandingParams{TSCode: "150018.SZ", Market: "X"}},
		{"unknown field", &FundDailySharesOutstandingParams{TSCode: "150018.SZ", Fields: []string{FundDailySharesOutstandingFieldTSCode, "gross_margin"}}},
		{"empty field", &FundDailySharesOutstandingParams{TSCode: "150018.SZ", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailySharesOutstanding(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundDailySharesOutstandingInvalidRequestOption(t *testing.T) {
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

	params := &FundDailySharesOutstandingParams{
		TSCode: "150018.SZ",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailySharesOutstanding(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundDailySharesOutstandingDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailySharesOutstanding(context.Background(), &FundDailySharesOutstandingParams{
		TSCode: "150018.SZ",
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

func TestFundDailySharesOutstandingDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","fd_share"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailySharesOutstanding(context.Background(), &FundDailySharesOutstandingParams{
		TSCode: "150018.SZ",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundDailySharesOutstandingParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundDailySharesOutstandingParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundDailySharesOutstandingParams{
				TSCode:    "150018.SZ",
				TradeDate: "20200214",
				StartDate: "20200101",
				EndDate:   "20200214",
				Market:    FundDailySharesOutstandingMarketSZ,
			},
			want: `{"ts_code":"150018.SZ","trade_date":"20200214","start_date":"20200101","end_date":"20200214","market":"SZ"}`,
		},
		{
			name:   "no parameter",
			params: FundDailySharesOutstandingParams{},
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
