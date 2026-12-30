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

func TestNewShare(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","ipo_date"],"items":[["002939.SZ","长城证券","20181017"],["002940.SZ","昂利康","20181011"]]}}`))
	})

	items, err := api.NewShare(context.Background(), &NewShareParams{
		StartDate: "20180901",
		Fields:    []string{NewShareFieldTSCode, NewShareFieldName, NewShareFieldIPODate},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "new_share" {
		t.Fatalf("expected api_name %q, got %v", "new_share", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,ipo_date" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,ipo_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["start_date"]; got != "20180901" {
		t.Fatalf("expected start_date %q, got %v", "20180901", got)
	}

	if _, ok := params["end_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "002939.SZ" {
		t.Errorf("expected ts_code %q, got %q", "002939.SZ", first.TSCode)
	}
	if first.Name != "长城证券" {
		t.Errorf("expected name %q, got %q", "长城证券", first.Name)
	}
	if first.IPODate != "20181017" {
		t.Errorf("expected ipo_date %q, got %q", "20181017", first.IPODate)
	}

	if items[1].TSCode != "002940.SZ" {
		t.Errorf("expected ts_code %q, got %q", "002940.SZ", items[1].TSCode)
	}
}

func TestNewShareAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","sub_code","name","ipo_date","issue_date","amount","market_amount","price","pe","limit_amount","funds","ballot"],"items":[["601162.SH","780162","天风证券","20181009","20181019",51800.0,46620.0,1.79,22.86,15.5,0.0,0.25],["002939.SZ","002939","长城证券","20181017",null,31034.0,27931.0,6.31,22.98,9.3,19.582,0.16]]}}`))
	})

	items, err := api.NewShare(context.Background(), &NewShareParams{
		Fields: NewShareFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,sub_code,name,ipo_date,issue_date,amount,market_amount,price,pe,limit_amount,funds,ballot"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "601162.SH" {
		t.Errorf("expected ts_code %q, got %q", "601162.SH", first.TSCode)
	}
	if first.SubCode != "780162" {
		t.Errorf("expected sub_code %q, got %q", "780162", first.SubCode)
	}
	if first.Name != "天风证券" {
		t.Errorf("expected name %q, got %q", "天风证券", first.Name)
	}
	if first.IPODate != "20181009" {
		t.Errorf("expected ipo_date %q, got %q", "20181009", first.IPODate)
	}
	if first.IssueDate != "20181019" {
		t.Errorf("expected issue_date %q, got %q", "20181019", first.IssueDate)
	}
	if first.Amount != 51800 {
		t.Errorf("expected amount %v, got %v", 51800.0, first.Amount)
	}
	if first.MarketAmount != 46620 {
		t.Errorf("expected market_amount %v, got %v", 46620.0, first.MarketAmount)
	}
	if first.Price != 1.79 {
		t.Errorf("expected price %v, got %v", 1.79, first.Price)
	}
	if first.PE != 22.86 {
		t.Errorf("expected pe %v, got %v", 22.86, first.PE)
	}
	if first.LimitAmount != 15.5 {
		t.Errorf("expected limit_amount %v, got %v", 15.5, first.LimitAmount)
	}
	if first.Funds != 0 {
		t.Errorf("expected funds %v, got %v", 0.0, first.Funds)
	}
	if first.Ballot != 0.25 {
		t.Errorf("expected ballot %v, got %v", 0.25, first.Ballot)
	}

	second := items[1]
	if second.IssueDate != "" {
		t.Errorf("expected an empty issue_date, got %q", second.IssueDate)
	}
	if second.Funds != 19.582 {
		t.Errorf("expected funds %v, got %v", 19.582, second.Funds)
	}
}

func TestNewShareAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.NewShare(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestNewShareWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.NewShare(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestNewShareAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.NewShare(context.Background(), &NewShareParams{
		StartDate: "20180901",
		EndDate:   "20181018",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}
	delete(params, "limit")
	delete(params, "offset")

	want := map[string]any{
		"start_date": "20180901",
		"end_date":   "20181018",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestNewShareInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *NewShareParams
	}{
		{"start_date with dashes", &NewShareParams{StartDate: "2018-09-01"}},
		{"start_date with seven digits", &NewShareParams{StartDate: "2018090"}},
		{"start_date out of the calendar", &NewShareParams{StartDate: "20180931"}},
		{"end_date with a time", &NewShareParams{EndDate: "20181018 00:00:00"}},
		{"end_date out of the calendar", &NewShareParams{EndDate: "20181301"}},
		{"unknown field", &NewShareParams{Fields: []string{NewShareFieldTSCode, "pe_lyr"}}},
		{"empty field", &NewShareParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.NewShare(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestNewShareInvalidRequestOption(t *testing.T) {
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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.NewShare(context.Background(), nil, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestNewSharePaginates(t *testing.T) {
	var calls atomic.Int32
	var params []map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = append(params, body.Params)

		writeTestPage(t, w, newSharePageSize, calls.Add(1) == 1)
	})

	items, err := api.NewShare(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*newSharePageSize {
		t.Fatalf("expected %d items, got %d", 2*newSharePageSize, len(items))
	}

	if got := params[0]["limit"]; got != float64(newSharePageSize) {
		t.Errorf("expected limit %d on the first page, got %v", newSharePageSize, got)
	}
	if _, ok := params[0]["offset"]; ok {
		t.Errorf("expected no offset on the first page, got %v", params[0]["offset"])
	}
	if got := params[1]["offset"]; got != float64(newSharePageSize) {
		t.Errorf("expected offset %d on the second page, got %v", newSharePageSize, got)
	}
}

func TestNewShareStopsOnShortPage(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, newSharePageSize-1, true)
	})

	items, err := api.NewShare(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	if len(items) != newSharePageSize-1 {
		t.Fatalf("expected %d items, got %d", newSharePageSize-1, len(items))
	}
}

func TestNewShareMaxPages(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, newSharePageSize, true)
	})

	items, err := api.NewShare(context.Background(), nil, &RequestOption{
		RateLimit: &RateLimitConfig{},
		MaxPages:  2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*newSharePageSize {
		t.Fatalf("expected %d items, got %d", 2*newSharePageSize, len(items))
	}
}

func TestNewShareDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","price"],"items":[["601162.SH","1.79"]]}}`))
	})

	items, err := api.NewShare(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestNewShareParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params NewShareParams
		want   string
	}{
		{
			name: "every parameter",
			params: NewShareParams{
				StartDate: "20180901",
				EndDate:   "20181018",
				Fields:    []string{NewShareFieldTSCode, NewShareFieldName},
			},
			want: `{"start_date":"20180901","end_date":"20181018"}`,
		},
		{
			name:   "no parameter",
			params: NewShareParams{},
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
