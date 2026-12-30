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

func TestStockSharePledgeStatistics(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","end_date","pledge_count","unrest_pledge","pledge_ratio"],"items":[["600000.SH","20180331",12,1218.75,65.86],["600000.SH","20180630",8,1234.56,70.12]]}}`))
	})

	items, err := api.SharePledgeStatistics(context.Background(), &StockSharePledgeStatisticsParams{
		Fields: []string{
			StockSharePledgeStatisticsFieldTSCode,
			StockSharePledgeStatisticsFieldEndDate,
			StockSharePledgeStatisticsFieldPledgeCount,
			StockSharePledgeStatisticsFieldUnrestPledge,
			StockSharePledgeStatisticsFieldPledgeRatio,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "pledge_stat" {
		t.Fatalf("expected api_name %q, got %v", "pledge_stat", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,end_date,pledge_count,unrest_pledge,pledge_ratio" {
		t.Fatalf("expected fields %q, got %v", "ts_code,end_date,pledge_count,unrest_pledge,pledge_ratio", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.EndDate != "20180331" {
		t.Errorf("expected end_date %q, got %q", "20180331", first.EndDate)
	}
	if first.PledgeCount != 12 {
		t.Errorf("expected pledge_count %v, got %v", 12, first.PledgeCount)
	}
	if first.UnrestPledge != 1218.75 {
		t.Errorf("expected unrest_pledge %v, got %v", 1218.75, first.UnrestPledge)
	}
	if first.PledgeRatio != 65.86 {
		t.Errorf("expected pledge_ratio %v, got %v", 65.86, first.PledgeRatio)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.EndDate != "20180630" {
		t.Errorf("expected end_date %q, got %q", "20180630", second.EndDate)
	}
	if second.PledgeCount != 8 {
		t.Errorf("expected pledge_count %v, got %v", 8, second.PledgeCount)
	}
	if second.UnrestPledge != 1234.56 {
		t.Errorf("expected unrest_pledge %v, got %v", 1234.56, second.UnrestPledge)
	}
	if second.PledgeRatio != 70.12 {
		t.Errorf("expected pledge_ratio %v, got %v", 70.12, second.PledgeRatio)
	}
}

func TestStockSharePledgeStatisticsAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","end_date","pledge_count","unrest_pledge","rest_pledge","total_share","pledge_ratio"],"items":[["ts_code","end_date",3,4.5,5.5,6.5,7.5]]}}`))
	})

	items, err := api.SharePledgeStatistics(context.Background(), &StockSharePledgeStatisticsParams{
		Fields: StockSharePledgeStatisticsFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,end_date,pledge_count,unrest_pledge,rest_pledge,total_share,pledge_ratio"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSharePledgeStatisticsItem{
		TSCode:       "ts_code",
		EndDate:      "end_date",
		PledgeCount:  3,
		UnrestPledge: 4.5,
		RestPledge:   5.5,
		TotalShare:   6.5,
		PledgeRatio:  7.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSharePledgeStatisticsAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SharePledgeStatistics(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSharePledgeStatisticsWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SharePledgeStatistics(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSharePledgeStatisticsAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SharePledgeStatistics(context.Background(), &StockSharePledgeStatisticsParams{
		TSCode:  "600000.SH",
		EndDate: "20180331",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":  "600000.SH",
		"end_date": "20180331",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSharePledgeStatisticsInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSharePledgeStatisticsParams
	}{
		{"ts_code without suffix", &StockSharePledgeStatisticsParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockSharePledgeStatisticsParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockSharePledgeStatisticsParams{TSCode: "600000.SH, 600036.SH"}},
		{"end_date with dashes", &StockSharePledgeStatisticsParams{EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockSharePledgeStatisticsParams{EndDate: "20180532"}},
		{"unknown field", &StockSharePledgeStatisticsParams{Fields: []string{StockSharePledgeStatisticsFieldTSCode, "gross_margin"}}},
		{"empty field", &StockSharePledgeStatisticsParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SharePledgeStatistics(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSharePledgeStatisticsInvalidRequestOption(t *testing.T) {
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

	params := &StockSharePledgeStatisticsParams{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SharePledgeStatistics(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSharePledgeStatisticsDoesNotPaginate(t *testing.T) {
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

	if _, err := api.SharePledgeStatistics(context.Background(), &StockSharePledgeStatisticsParams{}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockSharePledgeStatisticsDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","pledge_count"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.SharePledgeStatistics(context.Background(), &StockSharePledgeStatisticsParams{})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSharePledgeStatisticsParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSharePledgeStatisticsParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSharePledgeStatisticsParams{
				TSCode:  "600000.SH",
				EndDate: "20180331",
			},
			want: `{"ts_code":"600000.SH","end_date":"20180331"}`,
		},
		{
			name:   "no parameter",
			params: StockSharePledgeStatisticsParams{},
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
