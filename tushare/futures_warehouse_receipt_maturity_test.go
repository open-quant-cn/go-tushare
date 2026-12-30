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

func TestFuturesWarehouseReceiptMaturity(t *testing.T) {
	var body map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","exchange","fut_code","fut_name","unit","cur_month","next_month","next_two_month"],"items":[["trade_date","exchange","fut_code","fut_name","unit",1.5,2.5,3.5]]}}`))
	})

	items, err := api.FuturesWarehouseReceiptMaturity(context.Background(), &FuturesWarehouseReceiptMaturityParams{
		TradeDate: "20250102",
		TSCode:    "AD",
		StartDate: "20250101",
		EndDate:   "20250110",
		Fields: []string{
			FuturesWarehouseReceiptMaturityFieldTradeDate,
			FuturesWarehouseReceiptMaturityFieldExchange,
			FuturesWarehouseReceiptMaturityFieldFutCode,
			FuturesWarehouseReceiptMaturityFieldFutName,
			FuturesWarehouseReceiptMaturityFieldUnit,
			FuturesWarehouseReceiptMaturityFieldCurMonth,
			FuturesWarehouseReceiptMaturityFieldNextMonth,
			FuturesWarehouseReceiptMaturityFieldNextTwoMonth,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fut_rcpt_mat" {
		t.Fatalf("expected api_name %q, got %v", "fut_rcpt_mat", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,exchange,fut_code,fut_name,unit,cur_month,next_month,next_two_month" {
		t.Fatalf("expected fields %q, got %v", "trade_date,exchange,fut_code,fut_name,unit,cur_month,next_month,next_two_month", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"trade_date": "20250102",
		"ts_code":    "AD",
		"start_date": "20250101",
		"end_date":   "20250110",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FuturesWarehouseReceiptMaturityItem{
		TradeDate:    "trade_date",
		Exchange:     "exchange",
		FutCode:      "fut_code",
		FutName:      "fut_name",
		Unit:         "unit",
		CurMonth:     1.5,
		NextMonth:    2.5,
		NextTwoMonth: 3.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFuturesWarehouseReceiptMaturityParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FuturesWarehouseReceiptMaturityParams
		want   string
	}{
		{
			name: "every parameter",
			params: FuturesWarehouseReceiptMaturityParams{
				TradeDate: "20250102",
				TSCode:    "AD",
				StartDate: "20250101",
				EndDate:   "20250110",
			},
			want: `{"trade_date":"20250102","ts_code":"AD","start_date":"20250101","end_date":"20250110"}`,
		},
		{
			name:   "no parameter",
			params: FuturesWarehouseReceiptMaturityParams{},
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

func TestFuturesWarehouseReceiptMaturityInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FuturesWarehouseReceiptMaturityParams
	}{
		{
			name: "trade_date with dashes",
			params: &FuturesWarehouseReceiptMaturityParams{
				TradeDate: "2018-05-02",
				TSCode:    "AD",
				StartDate: "20250101",
				EndDate:   "20250110",
			},
		},
		{
			name: "trade_date out of the calendar",
			params: &FuturesWarehouseReceiptMaturityParams{
				TradeDate: "20180532",
				TSCode:    "AD",
				StartDate: "20250101",
				EndDate:   "20250110",
			},
		},
		{
			name: "start_date with dashes",
			params: &FuturesWarehouseReceiptMaturityParams{
				TradeDate: "20250102",
				TSCode:    "AD",
				StartDate: "2018-05-02",
				EndDate:   "20250110",
			},
		},
		{
			name: "start_date out of the calendar",
			params: &FuturesWarehouseReceiptMaturityParams{
				TradeDate: "20250102",
				TSCode:    "AD",
				StartDate: "20180532",
				EndDate:   "20250110",
			},
		},
		{
			name: "end_date with dashes",
			params: &FuturesWarehouseReceiptMaturityParams{
				TradeDate: "20250102",
				TSCode:    "AD",
				StartDate: "20250101",
				EndDate:   "2018-05-02",
			},
		},
		{
			name: "end_date out of the calendar",
			params: &FuturesWarehouseReceiptMaturityParams{
				TradeDate: "20250102",
				TSCode:    "AD",
				StartDate: "20250101",
				EndDate:   "20180532",
			},
		},
		{
			name: "unknown field",
			params: &FuturesWarehouseReceiptMaturityParams{
				TradeDate: "20250102",
				TSCode:    "AD",
				StartDate: "20250101",
				EndDate:   "20250110",
				Fields: []string{
					FuturesWarehouseReceiptMaturityFieldTradeDate,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &FuturesWarehouseReceiptMaturityParams{
				TradeDate: "20250102",
				TSCode:    "AD",
				StartDate: "20250101",
				EndDate:   "20250110",
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesWarehouseReceiptMaturity(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesWarehouseReceiptMaturityAPIError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FuturesWarehouseReceiptMaturity(context.Background(), &FuturesWarehouseReceiptMaturityParams{
		TradeDate: "20250102",
		TSCode:    "AD",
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

func TestFuturesWarehouseReceiptMaturityWithoutData(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesWarehouseReceiptMaturity(context.Background(), &FuturesWarehouseReceiptMaturityParams{
		TradeDate: "20250102",
		TSCode:    "AD",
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

func TestFuturesWarehouseReceiptMaturityDecodeError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","exchange","fut_code","fut_name","unit","cur_month","next_month","next_two_month"],"items":[["trade_date","exchange","fut_code","fut_name","unit","0.5",2.5,3.5]]}}`))
	})

	items, err := api.FuturesWarehouseReceiptMaturity(context.Background(), &FuturesWarehouseReceiptMaturityParams{
		TradeDate: "20250102",
		TSCode:    "AD",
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

func TestFuturesWarehouseReceiptMaturityDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date"],"items":[["trade_date"]],"has_more":true}}`))
	})

	if _, err := api.FuturesWarehouseReceiptMaturity(context.Background(), &FuturesWarehouseReceiptMaturityParams{
		TradeDate: "20250102",
		TSCode:    "AD",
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

func TestFuturesWarehouseReceiptMaturityInvalidRequestOption(t *testing.T) {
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

	params := &FuturesWarehouseReceiptMaturityParams{
		TradeDate: "20250102",
		TSCode:    "AD",
		StartDate: "20250101",
		EndDate:   "20250110",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesWarehouseReceiptMaturity(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesWarehouseReceiptMaturityNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesWarehouseReceiptMaturity(context.Background(), nil)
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
