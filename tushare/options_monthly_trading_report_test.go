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

func TestOptionMonthlyTradingReport(t *testing.T) {
	var body map[string]any

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","month","underlying_name","exchange","contract_num","total_amount","total_vol","call_vol","put_vol","put_call_vol_ratio","oi_total","oi_call","oi_put","put_call_oi_ratio"],"items":[["ts_code","month","underlying_name","exchange","contract_num",1.5,2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5]]}}`))
	})

	items, err := api.OptionMonthlyTradingReport(context.Background(), &OptionMonthlyTradingReportParams{
		Month:      "202501",
		TSCode:     "510300.SH",
		Exchange:   ExchangeSSE,
		StartMonth: "202501",
		EndMonth:   "202512",
		Fields: []string{
			OptionMonthlyTradingReportFieldTSCode,
			OptionMonthlyTradingReportFieldMonth,
			OptionMonthlyTradingReportFieldUnderlyingName,
			OptionMonthlyTradingReportFieldExchange,
			OptionMonthlyTradingReportFieldContractNum,
			OptionMonthlyTradingReportFieldTotalAmount,
			OptionMonthlyTradingReportFieldTotalVol,
			OptionMonthlyTradingReportFieldCallVol,
			OptionMonthlyTradingReportFieldPutVol,
			OptionMonthlyTradingReportFieldPutCallVolRatio,
			OptionMonthlyTradingReportFieldOITotal,
			OptionMonthlyTradingReportFieldOICall,
			OptionMonthlyTradingReportFieldOIPut,
			OptionMonthlyTradingReportFieldPutCallOIRatio,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "opt_mkt_m" {
		t.Fatalf("expected api_name %q, got %v", "opt_mkt_m", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,month,underlying_name,exchange,contract_num,total_amount,total_vol,call_vol,put_vol,put_call_vol_ratio,oi_total,oi_call,oi_put,put_call_oi_ratio" {
		t.Fatalf("expected fields %q, got %v", "ts_code,month,underlying_name,exchange,contract_num,total_amount,total_vol,call_vol,put_vol,put_call_vol_ratio,oi_total,oi_call,oi_put,put_call_oi_ratio", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"month":       "202501",
		"ts_code":     "510300.SH",
		"exchange":    "SSE",
		"start_month": "202501",
		"end_month":   "202512",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &OptionMonthlyTradingReportItem{
		TSCode:          "ts_code",
		Month:           "month",
		UnderlyingName:  "underlying_name",
		Exchange:        "exchange",
		ContractNum:     "contract_num",
		TotalAmount:     1.5,
		TotalVol:        2.5,
		CallVol:         3.5,
		PutVol:          4.5,
		PutCallVolRatio: 5.5,
		OITotal:         6.5,
		OICall:          7.5,
		OIPut:           8.5,
		PutCallOIRatio:  9.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestOptionMonthlyTradingReportParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params OptionMonthlyTradingReportParams
		want   string
	}{
		{
			name: "every parameter",
			params: OptionMonthlyTradingReportParams{
				Month:      "202501",
				TSCode:     "510300.SH",
				Exchange:   ExchangeSSE,
				StartMonth: "202501",
				EndMonth:   "202512",
			},
			want: `{"month":"202501","ts_code":"510300.SH","exchange":"SSE","start_month":"202501","end_month":"202512"}`,
		},
		{
			name:   "no parameter",
			params: OptionMonthlyTradingReportParams{},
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

func TestOptionMonthlyTradingReportInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *OptionMonthlyTradingReportParams
	}{
		{
			name: "month with dashes",
			params: &OptionMonthlyTradingReportParams{
				Month:      "2025-01",
				TSCode:     "510300.SH",
				Exchange:   ExchangeSSE,
				StartMonth: "202501",
				EndMonth:   "202512",
			},
		},
		{
			name: "month out of the calendar",
			params: &OptionMonthlyTradingReportParams{
				Month:      "202513",
				TSCode:     "510300.SH",
				Exchange:   ExchangeSSE,
				StartMonth: "202501",
				EndMonth:   "202512",
			},
		},
		{
			name: "unknown exchange",
			params: &OptionMonthlyTradingReportParams{
				Month:      "202501",
				TSCode:     "510300.SH",
				Exchange:   "XXXX",
				StartMonth: "202501",
				EndMonth:   "202512",
			},
		},
		{
			name: "start_month with dashes",
			params: &OptionMonthlyTradingReportParams{
				Month:      "202501",
				TSCode:     "510300.SH",
				Exchange:   ExchangeSSE,
				StartMonth: "2025-01",
				EndMonth:   "202512",
			},
		},
		{
			name: "start_month out of the calendar",
			params: &OptionMonthlyTradingReportParams{
				Month:      "202501",
				TSCode:     "510300.SH",
				Exchange:   ExchangeSSE,
				StartMonth: "202513",
				EndMonth:   "202512",
			},
		},
		{
			name: "end_month with dashes",
			params: &OptionMonthlyTradingReportParams{
				Month:      "202501",
				TSCode:     "510300.SH",
				Exchange:   ExchangeSSE,
				StartMonth: "202501",
				EndMonth:   "2025-01",
			},
		},
		{
			name: "end_month out of the calendar",
			params: &OptionMonthlyTradingReportParams{
				Month:      "202501",
				TSCode:     "510300.SH",
				Exchange:   ExchangeSSE,
				StartMonth: "202501",
				EndMonth:   "202513",
			},
		},
		{
			name: "unknown field",
			params: &OptionMonthlyTradingReportParams{
				Month:      "202501",
				TSCode:     "510300.SH",
				Exchange:   ExchangeSSE,
				StartMonth: "202501",
				EndMonth:   "202512",
				Fields: []string{
					OptionMonthlyTradingReportFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &OptionMonthlyTradingReportParams{
				Month:      "202501",
				TSCode:     "510300.SH",
				Exchange:   ExchangeSSE,
				StartMonth: "202501",
				EndMonth:   "202512",
				Fields:     []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.OptionMonthlyTradingReport(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestOptionMonthlyTradingReportAPIError(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.OptionMonthlyTradingReport(context.Background(), &OptionMonthlyTradingReportParams{
		Month:      "202501",
		TSCode:     "510300.SH",
		Exchange:   ExchangeSSE,
		StartMonth: "202501",
		EndMonth:   "202512",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestOptionMonthlyTradingReportWithoutData(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.OptionMonthlyTradingReport(context.Background(), &OptionMonthlyTradingReportParams{
		Month:      "202501",
		TSCode:     "510300.SH",
		Exchange:   ExchangeSSE,
		StartMonth: "202501",
		EndMonth:   "202512",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestOptionMonthlyTradingReportDecodeError(t *testing.T) {
	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","month","underlying_name","exchange","contract_num","total_amount","total_vol","call_vol","put_vol","put_call_vol_ratio","oi_total","oi_call","oi_put","put_call_oi_ratio"],"items":[["ts_code","month","underlying_name","exchange","contract_num","0.5",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5]]}}`))
	})

	items, err := api.OptionMonthlyTradingReport(context.Background(), &OptionMonthlyTradingReportParams{
		Month:      "202501",
		TSCode:     "510300.SH",
		Exchange:   ExchangeSSE,
		StartMonth: "202501",
		EndMonth:   "202512",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestOptionMonthlyTradingReportDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.OptionMonthlyTradingReport(context.Background(), &OptionMonthlyTradingReportParams{
		Month:      "202501",
		TSCode:     "510300.SH",
		Exchange:   ExchangeSSE,
		StartMonth: "202501",
		EndMonth:   "202512",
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

func TestOptionMonthlyTradingReportInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &OptionMonthlyTradingReportParams{
		Month:      "202501",
		TSCode:     "510300.SH",
		Exchange:   ExchangeSSE,
		StartMonth: "202501",
		EndMonth:   "202512",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.OptionMonthlyTradingReport(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestOptionMonthlyTradingReportNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newOptionsTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.OptionMonthlyTradingReport(context.Background(), nil)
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
