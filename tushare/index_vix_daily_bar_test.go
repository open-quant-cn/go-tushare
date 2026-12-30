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

func TestIndexVIXDailyBar(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","high","low","open","close","pct_change"],"items":[["20260916","18.94","16.4","16.81","17.2","2.97"],["20260915","17.84","16.89","16.99","17.1","0.58"]]}}`))
	})

	items, err := api.VIXDailyBar(context.Background(), &IndexVIXDailyBarParams{
		TradeDate: "20260916",
		Fields: []string{
			IndexVIXDailyBarFieldTradeDate,
			IndexVIXDailyBarFieldHigh,
			IndexVIXDailyBarFieldLow,
			IndexVIXDailyBarFieldOpen,
			IndexVIXDailyBarFieldClose,
			IndexVIXDailyBarFieldPctChange,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "vix_index" {
		t.Fatalf("expected api_name %q, got %v", "vix_index", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,high,low,open,close,pct_change" {
		t.Fatalf("expected fields %q, got %v", "trade_date,high,low,open,close,pct_change", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20260916" {
		t.Fatalf("expected trade_date %q, got %v", "20260916", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20260916" {
		t.Errorf("expected trade_date %q, got %q", "20260916", first.TradeDate)
	}
	if first.High != "18.94" {
		t.Errorf("expected high %q, got %q", "18.94", first.High)
	}
	if first.Low != "16.4" {
		t.Errorf("expected low %q, got %q", "16.4", first.Low)
	}
	if first.Open != "16.81" {
		t.Errorf("expected open %q, got %q", "16.81", first.Open)
	}
	if first.Close != "17.2" {
		t.Errorf("expected close %q, got %q", "17.2", first.Close)
	}
	if first.PctChange != "2.97" {
		t.Errorf("expected pct_change %q, got %q", "2.97", first.PctChange)
	}

	second := items[1]
	if second.TradeDate != "20260915" {
		t.Errorf("expected trade_date %q, got %q", "20260915", second.TradeDate)
	}
	if second.High != "17.84" {
		t.Errorf("expected high %q, got %q", "17.84", second.High)
	}
	if second.Low != "16.89" {
		t.Errorf("expected low %q, got %q", "16.89", second.Low)
	}
	if second.Open != "16.99" {
		t.Errorf("expected open %q, got %q", "16.99", second.Open)
	}
	if second.Close != "17.1" {
		t.Errorf("expected close %q, got %q", "17.1", second.Close)
	}
	if second.PctChange != "0.58" {
		t.Errorf("expected pct_change %q, got %q", "0.58", second.PctChange)
	}
}

func TestIndexVIXDailyBarAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","high","low","open","close","pct_change"],"items":[["trade_date","high","low","open","close","pct_change"]]}}`))
	})

	items, err := api.VIXDailyBar(context.Background(), &IndexVIXDailyBarParams{
		TradeDate: "20260916",
		Fields:    IndexVIXDailyBarFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,high,low,open,close,pct_change"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &IndexVIXDailyBarItem{
		TradeDate: "trade_date",
		High:      "high",
		Low:       "low",
		Open:      "open",
		Close:     "close",
		PctChange: "pct_change",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestIndexVIXDailyBarAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.VIXDailyBar(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexVIXDailyBarWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.VIXDailyBar(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexVIXDailyBarAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.VIXDailyBar(context.Background(), &IndexVIXDailyBarParams{
		TradeDate: "20260916",
		StartDate: "20260901",
		EndDate:   "20260916",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20260916",
		"start_date": "20260901",
		"end_date":   "20260916",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexVIXDailyBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexVIXDailyBarParams
	}{
		{"trade_date with dashes", &IndexVIXDailyBarParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &IndexVIXDailyBarParams{TradeDate: "20180532"}},
		{"start_date with dashes", &IndexVIXDailyBarParams{TradeDate: "20260916", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &IndexVIXDailyBarParams{TradeDate: "20260916", StartDate: "20180532"}},
		{"end_date with dashes", &IndexVIXDailyBarParams{TradeDate: "20260916", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &IndexVIXDailyBarParams{TradeDate: "20260916", EndDate: "20180532"}},
		{"unknown field", &IndexVIXDailyBarParams{TradeDate: "20260916", Fields: []string{IndexVIXDailyBarFieldTradeDate, "gross_margin"}}},
		{"empty field", &IndexVIXDailyBarParams{TradeDate: "20260916", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.VIXDailyBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexVIXDailyBarInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &IndexVIXDailyBarParams{
		TradeDate: "20260916",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.VIXDailyBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexVIXDailyBarDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.VIXDailyBar(context.Background(), &IndexVIXDailyBarParams{
		TradeDate: "20260916",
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

func TestIndexVIXDailyBarDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.VIXDailyBar(context.Background(), &IndexVIXDailyBarParams{
		TradeDate: "20260916",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexVIXDailyBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexVIXDailyBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexVIXDailyBarParams{
				TradeDate: "20260916",
				StartDate: "20260901",
				EndDate:   "20260916",
			},
			want: `{"trade_date":"20260916","start_date":"20260901","end_date":"20260916"}`,
		},
		{
			name:   "no parameter",
			params: IndexVIXDailyBarParams{},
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
