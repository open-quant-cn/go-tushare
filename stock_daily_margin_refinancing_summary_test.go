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

func TestStockDailyMarginRefinancingSummary(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ob","repo_amount","repay_amount","cb"],"items":[["20240620",1435.5,3.1,3.1,1435.5],["20240619",1435.5,2.7,2.7,1435.5]]}}`))
	})

	items, err := api.DailyMarginRefinancingSummary(context.Background(), &StockDailyMarginRefinancingSummaryParams{
		StartDate: "20240601",
		EndDate:   "20240620",
		Fields: []string{
			StockDailyMarginRefinancingSummaryFieldTradeDate,
			StockDailyMarginRefinancingSummaryFieldOb,
			StockDailyMarginRefinancingSummaryFieldRepoAmount,
			StockDailyMarginRefinancingSummaryFieldRepayAmount,
			StockDailyMarginRefinancingSummaryFieldCb,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "slb_len" {
		t.Fatalf("expected api_name %q, got %v", "slb_len", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ob,repo_amount,repay_amount,cb" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ob,repo_amount,repay_amount,cb", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["start_date"]; got != "20240601" {
		t.Fatalf("expected start_date %q, got %v", "20240601", got)
	}

	if got := params["end_date"]; got != "20240620" {
		t.Fatalf("expected end_date %q, got %v", "20240620", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20240620" {
		t.Errorf("expected trade_date %q, got %q", "20240620", first.TradeDate)
	}
	if first.Ob != 1435.5 {
		t.Errorf("expected ob %v, got %v", 1435.5, first.Ob)
	}
	if first.RepoAmount != 3.1 {
		t.Errorf("expected repo_amount %v, got %v", 3.1, first.RepoAmount)
	}
	if first.RepayAmount != 3.1 {
		t.Errorf("expected repay_amount %v, got %v", 3.1, first.RepayAmount)
	}
	if first.Cb != 1435.5 {
		t.Errorf("expected cb %v, got %v", 1435.5, first.Cb)
	}

	second := items[1]
	if second.TradeDate != "20240619" {
		t.Errorf("expected trade_date %q, got %q", "20240619", second.TradeDate)
	}
	if second.Ob != 1435.5 {
		t.Errorf("expected ob %v, got %v", 1435.5, second.Ob)
	}
	if second.RepoAmount != 2.7 {
		t.Errorf("expected repo_amount %v, got %v", 2.7, second.RepoAmount)
	}
	if second.RepayAmount != 2.7 {
		t.Errorf("expected repay_amount %v, got %v", 2.7, second.RepayAmount)
	}
	if second.Cb != 1435.5 {
		t.Errorf("expected cb %v, got %v", 1435.5, second.Cb)
	}
}

func TestStockDailyMarginRefinancingSummaryAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ob","auc_amount","repo_amount","repay_amount","cb"],"items":[["trade_date",2.5,3.5,4.5,5.5,6.5]]}}`))
	})

	items, err := api.DailyMarginRefinancingSummary(context.Background(), &StockDailyMarginRefinancingSummaryParams{
		StartDate: "20240601",
		EndDate:   "20240620",
		Fields:    stockDailyMarginRefinancingSummaryFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ob,auc_amount,repo_amount,repay_amount,cb"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyMarginRefinancingSummaryItem{
		TradeDate:   "trade_date",
		Ob:          2.5,
		AucAmount:   3.5,
		RepoAmount:  4.5,
		RepayAmount: 5.5,
		Cb:          6.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyMarginRefinancingSummaryAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyMarginRefinancingSummary(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyMarginRefinancingSummaryWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyMarginRefinancingSummary(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyMarginRefinancingSummaryAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyMarginRefinancingSummary(context.Background(), &StockDailyMarginRefinancingSummaryParams{
		TradeDate: "20240620",
		StartDate: "20240601",
		EndDate:   "20240620",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20240620",
		"start_date": "20240601",
		"end_date":   "20240620",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyMarginRefinancingSummaryInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyMarginRefinancingSummaryParams
	}{
		{"trade_date with dashes", &StockDailyMarginRefinancingSummaryParams{StartDate: "20240601", EndDate: "20240620", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyMarginRefinancingSummaryParams{StartDate: "20240601", EndDate: "20240620", TradeDate: "20180532"}},
		{"start_date with dashes", &StockDailyMarginRefinancingSummaryParams{EndDate: "20240620", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyMarginRefinancingSummaryParams{EndDate: "20240620", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyMarginRefinancingSummaryParams{StartDate: "20240601", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyMarginRefinancingSummaryParams{StartDate: "20240601", EndDate: "20180532"}},
		{"unknown field", &StockDailyMarginRefinancingSummaryParams{StartDate: "20240601", EndDate: "20240620", Fields: []string{StockDailyMarginRefinancingSummaryFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockDailyMarginRefinancingSummaryParams{StartDate: "20240601", EndDate: "20240620", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyMarginRefinancingSummary(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyMarginRefinancingSummaryInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyMarginRefinancingSummaryParams{
		StartDate: "20240601",
		EndDate:   "20240620",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyMarginRefinancingSummary(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyMarginRefinancingSummaryDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyMarginRefinancingSummary(context.Background(), &StockDailyMarginRefinancingSummaryParams{
		StartDate: "20240601",
		EndDate:   "20240620",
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

func TestStockDailyMarginRefinancingSummaryDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ob"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyMarginRefinancingSummary(context.Background(), &StockDailyMarginRefinancingSummaryParams{
		StartDate: "20240601",
		EndDate:   "20240620",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyMarginRefinancingSummaryParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyMarginRefinancingSummaryParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyMarginRefinancingSummaryParams{
				TradeDate: "20240620",
				StartDate: "20240601",
				EndDate:   "20240620",
			},
			want: `{"trade_date":"20240620","start_date":"20240601","end_date":"20240620"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyMarginRefinancingSummaryParams{},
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
