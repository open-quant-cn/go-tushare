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

func TestStockMonthlyMarginMarketStatistics(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","tgt_sec_cnt","rzmre","rzye","avg_maint_ratio"],"items":[["202611","4492",29160.9,18500.5,285.5],["202610","4480",27800.25,18400.25,283.25]]}}`))
	})

	items, err := api.MonthlyMarginMarketStatistics(context.Background(), &StockMonthlyMarginMarketStatisticsParams{
		Month: "202611",
		Fields: []string{
			StockMonthlyMarginMarketStatisticsFieldMonth,
			StockMonthlyMarginMarketStatisticsFieldTgtSecCnt,
			StockMonthlyMarginMarketStatisticsFieldRzmre,
			StockMonthlyMarginMarketStatisticsFieldRzye,
			StockMonthlyMarginMarketStatisticsFieldAvgMaintRatio,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "margin_mkt_m" {
		t.Fatalf("expected api_name %q, got %v", "margin_mkt_m", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "month,tgt_sec_cnt,rzmre,rzye,avg_maint_ratio" {
		t.Fatalf("expected fields %q, got %v", "month,tgt_sec_cnt,rzmre,rzye,avg_maint_ratio", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["month"]; got != "202611" {
		t.Fatalf("expected month %q, got %v", "202611", got)
	}

	if _, ok := params["start_month"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Month != "202611" {
		t.Errorf("expected month %q, got %q", "202611", first.Month)
	}
	if first.TgtSecCnt != "4492" {
		t.Errorf("expected tgt_sec_cnt %q, got %q", "4492", first.TgtSecCnt)
	}
	if first.Rzmre != 29160.9 {
		t.Errorf("expected rzmre %v, got %v", 29160.9, first.Rzmre)
	}
	if first.Rzye != 18500.5 {
		t.Errorf("expected rzye %v, got %v", 18500.5, first.Rzye)
	}
	if first.AvgMaintRatio != 285.5 {
		t.Errorf("expected avg_maint_ratio %v, got %v", 285.5, first.AvgMaintRatio)
	}

	second := items[1]
	if second.Month != "202610" {
		t.Errorf("expected month %q, got %q", "202610", second.Month)
	}
	if second.TgtSecCnt != "4480" {
		t.Errorf("expected tgt_sec_cnt %q, got %q", "4480", second.TgtSecCnt)
	}
	if second.Rzmre != 27800.25 {
		t.Errorf("expected rzmre %v, got %v", 27800.25, second.Rzmre)
	}
	if second.Rzye != 18400.25 {
		t.Errorf("expected rzye %v, got %v", 18400.25, second.Rzye)
	}
	if second.AvgMaintRatio != 283.25 {
		t.Errorf("expected avg_maint_ratio %v, got %v", 283.25, second.AvgMaintRatio)
	}
}

func TestStockMonthlyMarginMarketStatisticsAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","tgt_sec_cnt","rzmre","rq_mre_amt","rzrq_mre_amt","rzye","rqye","rzrqye","broker_cnt","dept_cnt","end_acct_cnt","new_acct_cnt","margin_stk_val","margin_bond_fund","margin_sec_val","margin_cash","margin_other_val","margin_total_val","avg_maint_ratio"],"items":[["month","tgt_sec_cnt",3.5,4.5,5.5,6.5,7.5,8.5,"broker_cnt","dept_cnt",11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5]]}}`))
	})

	items, err := api.MonthlyMarginMarketStatistics(context.Background(), &StockMonthlyMarginMarketStatisticsParams{
		Month:  "202611",
		Fields: stockMonthlyMarginMarketStatisticsFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "month,tgt_sec_cnt,rzmre,rq_mre_amt,rzrq_mre_amt,rzye,rqye,rzrqye,broker_cnt,dept_cnt,end_acct_cnt,new_acct_cnt,margin_stk_val,margin_bond_fund,margin_sec_val,margin_cash,margin_other_val,margin_total_val,avg_maint_ratio"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockMonthlyMarginMarketStatisticsItem{
		Month:          "month",
		TgtSecCnt:      "tgt_sec_cnt",
		Rzmre:          3.5,
		RqMreAmt:       4.5,
		RzrqMreAmt:     5.5,
		Rzye:           6.5,
		Rqye:           7.5,
		Rzrqye:         8.5,
		BrokerCnt:      "broker_cnt",
		DeptCnt:        "dept_cnt",
		EndAcctCnt:     11.5,
		NewAcctCnt:     12.5,
		MarginStkVal:   13.5,
		MarginBondFund: 14.5,
		MarginSecVal:   15.5,
		MarginCash:     16.5,
		MarginOtherVal: 17.5,
		MarginTotalVal: 18.5,
		AvgMaintRatio:  19.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockMonthlyMarginMarketStatisticsAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.MonthlyMarginMarketStatistics(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockMonthlyMarginMarketStatisticsWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.MonthlyMarginMarketStatistics(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockMonthlyMarginMarketStatisticsAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.MonthlyMarginMarketStatistics(context.Background(), &StockMonthlyMarginMarketStatisticsParams{
		Month:      "202611",
		StartMonth: "202601",
		EndMonth:   "202611",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"month":       "202611",
		"start_month": "202601",
		"end_month":   "202611",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockMonthlyMarginMarketStatisticsInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockMonthlyMarginMarketStatisticsParams
	}{
		{"month with a dash", &StockMonthlyMarginMarketStatisticsParams{Month: "2026-11"}},
		{"month out of the calendar", &StockMonthlyMarginMarketStatisticsParams{Month: "202613"}},
		{"month with a day", &StockMonthlyMarginMarketStatisticsParams{Month: "20261101"}},
		{"start_month with a dash", &StockMonthlyMarginMarketStatisticsParams{StartMonth: "2026-11"}},
		{"start_month out of the calendar", &StockMonthlyMarginMarketStatisticsParams{StartMonth: "202613"}},
		{"end_month with a dash", &StockMonthlyMarginMarketStatisticsParams{EndMonth: "2026-11"}},
		{"end_month out of the calendar", &StockMonthlyMarginMarketStatisticsParams{EndMonth: "202613"}},
		{"unknown field", &StockMonthlyMarginMarketStatisticsParams{Month: "202611", Fields: []string{StockMonthlyMarginMarketStatisticsFieldMonth, "gross_margin"}}},
		{"empty field", &StockMonthlyMarginMarketStatisticsParams{Month: "202611", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.MonthlyMarginMarketStatistics(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockMonthlyMarginMarketStatisticsInvalidRequestOption(t *testing.T) {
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

	params := &StockMonthlyMarginMarketStatisticsParams{
		Month: "202611",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.MonthlyMarginMarketStatistics(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockMonthlyMarginMarketStatisticsDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["600000.SH"]],"has_more":true}}`))
	})

	if _, err := api.MonthlyMarginMarketStatistics(context.Background(), &StockMonthlyMarginMarketStatisticsParams{
		Month: "202611",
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

func TestStockMonthlyMarginMarketStatisticsDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","rzmre"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.MonthlyMarginMarketStatistics(context.Background(), &StockMonthlyMarginMarketStatisticsParams{
		Month: "202611",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockMonthlyMarginMarketStatisticsParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockMonthlyMarginMarketStatisticsParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockMonthlyMarginMarketStatisticsParams{
				Month:      "202611",
				StartMonth: "202601",
				EndMonth:   "202611",
			},
			want: `{"month":"202611","start_month":"202601","end_month":"202611"}`,
		},
		{
			name:   "no parameter",
			params: StockMonthlyMarginMarketStatisticsParams{},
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
