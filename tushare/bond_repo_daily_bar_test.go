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

func TestBondRepoDailyBar(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","repo_maturity","weight","amount"],"items":[["131800.SZ","20200804","R-003",2.0215,42783.0],["131801.SZ","20200804","R-007",2.2324,618050.3]]}}`))
	})

	items, err := api.BondRepoDailyBar(context.Background(), &BondRepoDailyBarParams{
		TradeDate: "20200804",
		Fields: []string{
			BondRepoDailyBarFieldTSCode,
			BondRepoDailyBarFieldTradeDate,
			BondRepoDailyBarFieldRepoMaturity,
			BondRepoDailyBarFieldWeight,
			BondRepoDailyBarFieldAmount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "repo_daily" {
		t.Fatalf("expected api_name %q, got %v", "repo_daily", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,repo_maturity,weight,amount" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,repo_maturity,weight,amount", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20200804" {
		t.Fatalf("expected trade_date %q, got %v", "20200804", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "131800.SZ" {
		t.Errorf("expected ts_code %q, got %q", "131800.SZ", first.TSCode)
	}
	if first.TradeDate != "20200804" {
		t.Errorf("expected trade_date %q, got %q", "20200804", first.TradeDate)
	}
	if first.RepoMaturity != "R-003" {
		t.Errorf("expected repo_maturity %q, got %q", "R-003", first.RepoMaturity)
	}
	if first.Weight != 2.0215 {
		t.Errorf("expected weight %v, got %v", 2.0215, first.Weight)
	}
	if first.Amount != 42783.0 {
		t.Errorf("expected amount %v, got %v", 42783.0, first.Amount)
	}

	second := items[1]
	if second.TSCode != "131801.SZ" {
		t.Errorf("expected ts_code %q, got %q", "131801.SZ", second.TSCode)
	}
	if second.TradeDate != "20200804" {
		t.Errorf("expected trade_date %q, got %q", "20200804", second.TradeDate)
	}
	if second.RepoMaturity != "R-007" {
		t.Errorf("expected repo_maturity %q, got %q", "R-007", second.RepoMaturity)
	}
	if second.Weight != 2.2324 {
		t.Errorf("expected weight %v, got %v", 2.2324, second.Weight)
	}
	if second.Amount != 618050.3 {
		t.Errorf("expected amount %v, got %v", 618050.3, second.Amount)
	}
}

func TestBondRepoDailyBarAllFields(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","repo_maturity","pre_close","open","high","low","close","weight","weight_r","amount","num"],"items":[["ts_code","trade_date","repo_maturity",4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12]]}}`))
	})

	items, err := api.BondRepoDailyBar(context.Background(), &BondRepoDailyBarParams{
		TradeDate: "20200804",
		Fields:    BondRepoDailyBarFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,repo_maturity,pre_close,open,high,low,close,weight,weight_r,amount,num"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &BondRepoDailyBarItem{
		TSCode:       "ts_code",
		TradeDate:    "trade_date",
		RepoMaturity: "repo_maturity",
		PreClose:     4.5,
		Open:         5.5,
		High:         6.5,
		Low:          7.5,
		Close:        8.5,
		Weight:       9.5,
		WeightR:      10.5,
		Amount:       11.5,
		Num:          12,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestBondRepoDailyBarAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.BondRepoDailyBar(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestBondRepoDailyBarWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.BondRepoDailyBar(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestBondRepoDailyBarAllParams(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.BondRepoDailyBar(context.Background(), &BondRepoDailyBarParams{
		TSCode:    "131800.SZ",
		TradeDate: "20200804",
		StartDate: "20200101",
		EndDate:   "20200804",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "131800.SZ",
		"trade_date": "20200804",
		"start_date": "20200101",
		"end_date":   "20200804",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestBondRepoDailyBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *BondRepoDailyBarParams
	}{
		{"ts_code without suffix", &BondRepoDailyBarParams{TradeDate: "20200804", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &BondRepoDailyBarParams{TradeDate: "20200804", TSCode: "600000.HK"}},
		{"ts_code with a space", &BondRepoDailyBarParams{TradeDate: "20200804", TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &BondRepoDailyBarParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &BondRepoDailyBarParams{TradeDate: "20180532"}},
		{"start_date with dashes", &BondRepoDailyBarParams{TradeDate: "20200804", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &BondRepoDailyBarParams{TradeDate: "20200804", StartDate: "20180532"}},
		{"end_date with dashes", &BondRepoDailyBarParams{TradeDate: "20200804", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &BondRepoDailyBarParams{TradeDate: "20200804", EndDate: "20180532"}},
		{"unknown field", &BondRepoDailyBarParams{TradeDate: "20200804", Fields: []string{BondRepoDailyBarFieldTSCode, "gross_margin"}}},
		{"empty field", &BondRepoDailyBarParams{TradeDate: "20200804", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.BondRepoDailyBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestBondRepoDailyBarInvalidRequestOption(t *testing.T) {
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

	params := &BondRepoDailyBarParams{
		TradeDate: "20200804",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.BondRepoDailyBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestBondRepoDailyBarDoesNotPaginate(t *testing.T) {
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

	if _, err := api.BondRepoDailyBar(context.Background(), &BondRepoDailyBarParams{
		TradeDate: "20200804",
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

func TestBondRepoDailyBarDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","pre_close"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.BondRepoDailyBar(context.Background(), &BondRepoDailyBarParams{
		TradeDate: "20200804",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestBondRepoDailyBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params BondRepoDailyBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: BondRepoDailyBarParams{
				TSCode:    "131800.SZ",
				TradeDate: "20200804",
				StartDate: "20200101",
				EndDate:   "20200804",
			},
			want: `{"ts_code":"131800.SZ","trade_date":"20200804","start_date":"20200101","end_date":"20200804"}`,
		},
		{
			name:   "no parameter",
			params: BondRepoDailyBarParams{},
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
