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

func TestFuturesDailyBar(t *testing.T) {
	var body map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","pre_close","pre_settle","open","high","low","close","settle","change1","change2","vol","amount","oi","oi_chg","delv_settle"],"items":[["ts_code","trade_date",1.5,2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5]]}}`))
	})

	items, err := api.FuturesDailyBar(context.Background(), &FuturesDailyBarParams{
		TradeDate: "20250102",
		TSCode:    "CU2501.SHF",
		Exchange:  ExchangeCFFEX,
		StartDate: "20250101",
		EndDate:   "20250110",
		Fields: []string{
			FuturesDailyBarFieldTSCode,
			FuturesDailyBarFieldTradeDate,
			FuturesDailyBarFieldPreClose,
			FuturesDailyBarFieldPreSettle,
			FuturesDailyBarFieldOpen,
			FuturesDailyBarFieldHigh,
			FuturesDailyBarFieldLow,
			FuturesDailyBarFieldClose,
			FuturesDailyBarFieldSettle,
			FuturesDailyBarFieldChange1,
			FuturesDailyBarFieldChange2,
			FuturesDailyBarFieldVol,
			FuturesDailyBarFieldAmount,
			FuturesDailyBarFieldOI,
			FuturesDailyBarFieldOIChg,
			FuturesDailyBarFieldDelvSettle,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fut_daily" {
		t.Fatalf("expected api_name %q, got %v", "fut_daily", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,pre_close,pre_settle,open,high,low,close,settle,change1,change2,vol,amount,oi,oi_chg,delv_settle" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,pre_close,pre_settle,open,high,low,close,settle,change1,change2,vol,amount,oi,oi_chg,delv_settle", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"trade_date": "20250102",
		"ts_code":    "CU2501.SHF",
		"exchange":   "CFFEX",
		"start_date": "20250101",
		"end_date":   "20250110",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FuturesDailyBarItem{
		TSCode:     "ts_code",
		TradeDate:  "trade_date",
		PreClose:   1.5,
		PreSettle:  2.5,
		Open:       3.5,
		High:       4.5,
		Low:        5.5,
		Close:      6.5,
		Settle:     7.5,
		Change1:    8.5,
		Change2:    9.5,
		Vol:        10.5,
		Amount:     11.5,
		OI:         12.5,
		OIChg:      13.5,
		DelvSettle: 14.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFuturesDailyBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FuturesDailyBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: FuturesDailyBarParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				Exchange:  ExchangeCFFEX,
				StartDate: "20250101",
				EndDate:   "20250110",
			},
			want: `{"trade_date":"20250102","ts_code":"CU2501.SHF","exchange":"CFFEX","start_date":"20250101","end_date":"20250110"}`,
		},
		{
			name:   "no parameter",
			params: FuturesDailyBarParams{},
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

func TestFuturesDailyBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FuturesDailyBarParams
	}{
		{
			name: "trade_date with dashes",
			params: &FuturesDailyBarParams{
				TradeDate: "2018-05-02",
				TSCode:    "CU2501.SHF",
				Exchange:  ExchangeCFFEX,
				StartDate: "20250101",
				EndDate:   "20250110",
			},
		},
		{
			name: "trade_date out of the calendar",
			params: &FuturesDailyBarParams{
				TradeDate: "20180532",
				TSCode:    "CU2501.SHF",
				Exchange:  ExchangeCFFEX,
				StartDate: "20250101",
				EndDate:   "20250110",
			},
		},
		{
			name: "unknown exchange",
			params: &FuturesDailyBarParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				Exchange:  "XXXX",
				StartDate: "20250101",
				EndDate:   "20250110",
			},
		},
		{
			name: "start_date with dashes",
			params: &FuturesDailyBarParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				Exchange:  ExchangeCFFEX,
				StartDate: "2018-05-02",
				EndDate:   "20250110",
			},
		},
		{
			name: "start_date out of the calendar",
			params: &FuturesDailyBarParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				Exchange:  ExchangeCFFEX,
				StartDate: "20180532",
				EndDate:   "20250110",
			},
		},
		{
			name: "end_date with dashes",
			params: &FuturesDailyBarParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				Exchange:  ExchangeCFFEX,
				StartDate: "20250101",
				EndDate:   "2018-05-02",
			},
		},
		{
			name: "end_date out of the calendar",
			params: &FuturesDailyBarParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				Exchange:  ExchangeCFFEX,
				StartDate: "20250101",
				EndDate:   "20180532",
			},
		},
		{
			name: "unknown field",
			params: &FuturesDailyBarParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				Exchange:  ExchangeCFFEX,
				StartDate: "20250101",
				EndDate:   "20250110",
				Fields: []string{
					FuturesDailyBarFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &FuturesDailyBarParams{
				TradeDate: "20250102",
				TSCode:    "CU2501.SHF",
				Exchange:  ExchangeCFFEX,
				StartDate: "20250101",
				EndDate:   "20250110",
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesDailyBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesDailyBarAPIError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FuturesDailyBar(context.Background(), &FuturesDailyBarParams{
		TradeDate: "20250102",
		TSCode:    "CU2501.SHF",
		Exchange:  ExchangeCFFEX,
		StartDate: "20250101",
		EndDate:   "20250110",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFuturesDailyBarWithoutData(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesDailyBar(context.Background(), &FuturesDailyBarParams{
		TradeDate: "20250102",
		TSCode:    "CU2501.SHF",
		Exchange:  ExchangeCFFEX,
		StartDate: "20250101",
		EndDate:   "20250110",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFuturesDailyBarDecodeError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","pre_close","pre_settle","open","high","low","close","settle","change1","change2","vol","amount","oi","oi_chg","delv_settle"],"items":[["ts_code","trade_date","0.5",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5]]}}`))
	})

	items, err := api.FuturesDailyBar(context.Background(), &FuturesDailyBarParams{
		TradeDate: "20250102",
		TSCode:    "CU2501.SHF",
		Exchange:  ExchangeCFFEX,
		StartDate: "20250101",
		EndDate:   "20250110",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFuturesDailyBarDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)

		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = body.Params

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["ts_code"]],"has_more":true}}`))
	})

	if _, err := api.FuturesDailyBar(context.Background(), &FuturesDailyBarParams{
		TradeDate: "20250102",
		TSCode:    "CU2501.SHF",
		Exchange:  ExchangeCFFEX,
		StartDate: "20250101",
		EndDate:   "20250110",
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

func TestFuturesDailyBarInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &FuturesDailyBarParams{
		TradeDate: "20250102",
		TSCode:    "CU2501.SHF",
		Exchange:  ExchangeCFFEX,
		StartDate: "20250101",
		EndDate:   "20250110",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesDailyBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesDailyBarNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesDailyBar(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
}
