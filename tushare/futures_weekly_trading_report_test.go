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

func TestFuturesWeeklyTradingReport(t *testing.T) {
	var body map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["exchange","prd","name","vol","vol_yoy","amount","amout_yoy","cumvol","cumvol_yoy","cumamt","cumamt_yoy","open_interest","interest_wow","mc_close","close_wow","week","week_date"],"items":[["exchange","prd","name",1,1.5,2.5,3.5,2,4.5,5.5,6.5,3,7.5,8.5,9.5,"week","week_date"]]}}`))
	})

	items, err := api.FuturesWeeklyTradingReport(context.Background(), &FuturesWeeklyTradingReportParams{
		Week:      "202001",
		Prd:       "CU",
		StartWeek: "202001",
		EndWeek:   "202003",
		Exchange:  ExchangeCFFEX,
		Fields: []string{
			FuturesWeeklyTradingReportFieldExchange,
			FuturesWeeklyTradingReportFieldPrd,
			FuturesWeeklyTradingReportFieldName,
			FuturesWeeklyTradingReportFieldVol,
			FuturesWeeklyTradingReportFieldVolYoy,
			FuturesWeeklyTradingReportFieldAmount,
			FuturesWeeklyTradingReportFieldAmountYoy,
			FuturesWeeklyTradingReportFieldCumVol,
			FuturesWeeklyTradingReportFieldCumVolYoy,
			FuturesWeeklyTradingReportFieldCumAmt,
			FuturesWeeklyTradingReportFieldCumAmtYoy,
			FuturesWeeklyTradingReportFieldOpenInterest,
			FuturesWeeklyTradingReportFieldInterestWow,
			FuturesWeeklyTradingReportFieldMcClose,
			FuturesWeeklyTradingReportFieldCloseWow,
			FuturesWeeklyTradingReportFieldWeek,
			FuturesWeeklyTradingReportFieldWeekDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fut_weekly_detail" {
		t.Fatalf("expected api_name %q, got %v", "fut_weekly_detail", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "exchange,prd,name,vol,vol_yoy,amount,amout_yoy,cumvol,cumvol_yoy,cumamt,cumamt_yoy,open_interest,interest_wow,mc_close,close_wow,week,week_date" {
		t.Fatalf("expected fields %q, got %v", "exchange,prd,name,vol,vol_yoy,amount,amout_yoy,cumvol,cumvol_yoy,cumamt,cumamt_yoy,open_interest,interest_wow,mc_close,close_wow,week,week_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"week":       "202001",
		"prd":        "CU",
		"start_week": "202001",
		"end_week":   "202003",
		"exchange":   "CFFEX",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FuturesWeeklyTradingReportItem{
		Exchange:     "exchange",
		Prd:          "prd",
		Name:         "name",
		Vol:          1,
		VolYoy:       1.5,
		Amount:       2.5,
		AmountYoy:    3.5,
		CumVol:       2,
		CumVolYoy:    4.5,
		CumAmt:       5.5,
		CumAmtYoy:    6.5,
		OpenInterest: 3,
		InterestWow:  7.5,
		McClose:      8.5,
		CloseWow:     9.5,
		Week:         "week",
		WeekDate:     "week_date",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFuturesWeeklyTradingReportParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FuturesWeeklyTradingReportParams
		want   string
	}{
		{
			name: "every parameter",
			params: FuturesWeeklyTradingReportParams{
				Week:      "202001",
				Prd:       "CU",
				StartWeek: "202001",
				EndWeek:   "202003",
				Exchange:  ExchangeCFFEX,
			},
			want: `{"week":"202001","prd":"CU","start_week":"202001","end_week":"202003","exchange":"CFFEX"}`,
		},
		{
			name:   "no parameter",
			params: FuturesWeeklyTradingReportParams{},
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

func TestFuturesWeeklyTradingReportInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FuturesWeeklyTradingReportParams
	}{
		{
			name: "week with dashes",
			params: &FuturesWeeklyTradingReportParams{
				Week:      "2020-01",
				Prd:       "CU",
				StartWeek: "202001",
				EndWeek:   "202003",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "week out of the calendar",
			params: &FuturesWeeklyTradingReportParams{
				Week:      "202054",
				Prd:       "CU",
				StartWeek: "202001",
				EndWeek:   "202003",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "start_week with dashes",
			params: &FuturesWeeklyTradingReportParams{
				Week:      "202001",
				Prd:       "CU",
				StartWeek: "2020-01",
				EndWeek:   "202003",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "start_week out of the calendar",
			params: &FuturesWeeklyTradingReportParams{
				Week:      "202001",
				Prd:       "CU",
				StartWeek: "202054",
				EndWeek:   "202003",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "end_week with dashes",
			params: &FuturesWeeklyTradingReportParams{
				Week:      "202001",
				Prd:       "CU",
				StartWeek: "202001",
				EndWeek:   "2020-01",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "end_week out of the calendar",
			params: &FuturesWeeklyTradingReportParams{
				Week:      "202001",
				Prd:       "CU",
				StartWeek: "202001",
				EndWeek:   "202054",
				Exchange:  ExchangeCFFEX,
			},
		},
		{
			name: "unknown exchange",
			params: &FuturesWeeklyTradingReportParams{
				Week:      "202001",
				Prd:       "CU",
				StartWeek: "202001",
				EndWeek:   "202003",
				Exchange:  "XXXX",
			},
		},
		{
			name: "unknown field",
			params: &FuturesWeeklyTradingReportParams{
				Week:      "202001",
				Prd:       "CU",
				StartWeek: "202001",
				EndWeek:   "202003",
				Exchange:  ExchangeCFFEX,
				Fields: []string{
					FuturesWeeklyTradingReportFieldExchange,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &FuturesWeeklyTradingReportParams{
				Week:      "202001",
				Prd:       "CU",
				StartWeek: "202001",
				EndWeek:   "202003",
				Exchange:  ExchangeCFFEX,
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesWeeklyTradingReport(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesWeeklyTradingReportAPIError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FuturesWeeklyTradingReport(context.Background(), &FuturesWeeklyTradingReportParams{
		Week:      "202001",
		Prd:       "CU",
		StartWeek: "202001",
		EndWeek:   "202003",
		Exchange:  ExchangeCFFEX,
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFuturesWeeklyTradingReportWithoutData(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesWeeklyTradingReport(context.Background(), &FuturesWeeklyTradingReportParams{
		Week:      "202001",
		Prd:       "CU",
		StartWeek: "202001",
		EndWeek:   "202003",
		Exchange:  ExchangeCFFEX,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFuturesWeeklyTradingReportDecodeError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["exchange","prd","name","vol","vol_yoy","amount","amout_yoy","cumvol","cumvol_yoy","cumamt","cumamt_yoy","open_interest","interest_wow","mc_close","close_wow","week","week_date"],"items":[["exchange","prd","name","0.5",1.5,2.5,3.5,2,4.5,5.5,6.5,3,7.5,8.5,9.5,"week","week_date"]]}}`))
	})

	items, err := api.FuturesWeeklyTradingReport(context.Background(), &FuturesWeeklyTradingReportParams{
		Week:      "202001",
		Prd:       "CU",
		StartWeek: "202001",
		EndWeek:   "202003",
		Exchange:  ExchangeCFFEX,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFuturesWeeklyTradingReportDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["exchange"],"items":[["exchange"]],"has_more":true}}`))
	})

	if _, err := api.FuturesWeeklyTradingReport(context.Background(), &FuturesWeeklyTradingReportParams{
		Week:      "202001",
		Prd:       "CU",
		StartWeek: "202001",
		EndWeek:   "202003",
		Exchange:  ExchangeCFFEX,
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

func TestFuturesWeeklyTradingReportInvalidRequestOption(t *testing.T) {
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

	params := &FuturesWeeklyTradingReportParams{
		Week:      "202001",
		Prd:       "CU",
		StartWeek: "202001",
		EndWeek:   "202003",
		Exchange:  ExchangeCFFEX,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesWeeklyTradingReport(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesWeeklyTradingReportNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesWeeklyTradingReport(context.Background(), nil)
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
