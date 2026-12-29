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

func TestFundDailyNAV(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","nav_date","unit_nav","accum_nav","accum_div"],"items":[["165509.SZ","20181019","20181018",1.104,1.587,0.0],["165509.SZ","20181018","20181017",1.11,1.587,0.0]]}}`))
	})

	items, err := api.DailyNAV(context.Background(), &FundDailyNAVParams{
		TSCode: "165509.SZ",
		Fields: []string{
			FundDailyNAVFieldTSCode,
			FundDailyNAVFieldAnnDate,
			FundDailyNAVFieldNavDate,
			FundDailyNAVFieldUnitNav,
			FundDailyNAVFieldAccumNav,
			FundDailyNAVFieldAccumDiv,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_nav" {
		t.Fatalf("expected api_name %q, got %v", "fund_nav", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,nav_date,unit_nav,accum_nav,accum_div" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,nav_date,unit_nav,accum_nav,accum_div", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "165509.SZ" {
		t.Fatalf("expected ts_code %q, got %v", "165509.SZ", got)
	}

	if _, ok := params["nav_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "165509.SZ" {
		t.Errorf("expected ts_code %q, got %q", "165509.SZ", first.TSCode)
	}
	if first.AnnDate != "20181019" {
		t.Errorf("expected ann_date %q, got %q", "20181019", first.AnnDate)
	}
	if first.NavDate != "20181018" {
		t.Errorf("expected nav_date %q, got %q", "20181018", first.NavDate)
	}
	if first.UnitNav != 1.104 {
		t.Errorf("expected unit_nav %v, got %v", 1.104, first.UnitNav)
	}
	if first.AccumNav != 1.587 {
		t.Errorf("expected accum_nav %v, got %v", 1.587, first.AccumNav)
	}
	if first.AccumDiv != 0.0 {
		t.Errorf("expected accum_div %v, got %v", 0.0, first.AccumDiv)
	}

	second := items[1]
	if second.TSCode != "165509.SZ" {
		t.Errorf("expected ts_code %q, got %q", "165509.SZ", second.TSCode)
	}
	if second.AnnDate != "20181018" {
		t.Errorf("expected ann_date %q, got %q", "20181018", second.AnnDate)
	}
	if second.NavDate != "20181017" {
		t.Errorf("expected nav_date %q, got %q", "20181017", second.NavDate)
	}
	if second.UnitNav != 1.11 {
		t.Errorf("expected unit_nav %v, got %v", 1.11, second.UnitNav)
	}
	if second.AccumNav != 1.587 {
		t.Errorf("expected accum_nav %v, got %v", 1.587, second.AccumNav)
	}
	if second.AccumDiv != 0.0 {
		t.Errorf("expected accum_div %v, got %v", 0.0, second.AccumDiv)
	}
}

func TestFundDailyNAVAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","nav_date","unit_nav","accum_nav","accum_div","net_asset","total_netasset","adj_nav"],"items":[["ts_code","ann_date","nav_date",4.5,5.5,6.5,7.5,8.5,9.5]]}}`))
	})

	items, err := api.DailyNAV(context.Background(), &FundDailyNAVParams{
		TSCode: "165509.SZ",
		Fields: fundDailyNAVFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,nav_date,unit_nav,accum_nav,accum_div,net_asset,total_netasset,adj_nav"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundDailyNAVItem{
		TSCode:        "ts_code",
		AnnDate:       "ann_date",
		NavDate:       "nav_date",
		UnitNav:       4.5,
		AccumNav:      5.5,
		AccumDiv:      6.5,
		NetAsset:      7.5,
		TotalNetasset: 8.5,
		AdjNav:        9.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundDailyNAVAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyNAV(context.Background(), &FundDailyNAVParams{
		TSCode: "165509.SZ",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundDailyNAVWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyNAV(context.Background(), &FundDailyNAVParams{
		TSCode: "165509.SZ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundDailyNAVAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyNAV(context.Background(), &FundDailyNAVParams{
		TSCode:    "165509.SZ",
		NavDate:   "20181018",
		Market:    FundDailyNAVMarketExchange,
		StartDate: "20180101",
		EndDate:   "20181019",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "165509.SZ",
		"nav_date":   "20181018",
		"market":     "E",
		"start_date": "20180101",
		"end_date":   "20181019",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundDailyNAVInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundDailyNAVParams
	}{
		{"no parameter", nil},
		{"nav_date with dashes", &FundDailyNAVParams{TSCode: "165509.SZ", NavDate: "2018-05-02"}},
		{"nav_date out of the calendar", &FundDailyNAVParams{TSCode: "165509.SZ", NavDate: "20180532"}},
		{"unknown market", &FundDailyNAVParams{TSCode: "165509.SZ", Market: "X"}},
		{"start_date with dashes", &FundDailyNAVParams{TSCode: "165509.SZ", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &FundDailyNAVParams{TSCode: "165509.SZ", StartDate: "20180532"}},
		{"end_date with dashes", &FundDailyNAVParams{TSCode: "165509.SZ", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &FundDailyNAVParams{TSCode: "165509.SZ", EndDate: "20180532"}},
		{"unknown field", &FundDailyNAVParams{TSCode: "165509.SZ", Fields: []string{FundDailyNAVFieldTSCode, "gross_margin"}}},
		{"empty field", &FundDailyNAVParams{TSCode: "165509.SZ", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyNAV(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundDailyNAVInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &FundDailyNAVParams{
		TSCode: "165509.SZ",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyNAV(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundDailyNAVDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.DailyNAV(context.Background(), &FundDailyNAVParams{
		TSCode: "165509.SZ",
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

func TestFundDailyNAVDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","unit_nav"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyNAV(context.Background(), &FundDailyNAVParams{
		TSCode: "165509.SZ",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundDailyNAVParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundDailyNAVParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundDailyNAVParams{
				TSCode:    "165509.SZ",
				NavDate:   "20181018",
				Market:    FundDailyNAVMarketExchange,
				StartDate: "20180101",
				EndDate:   "20181019",
			},
			want: `{"ts_code":"165509.SZ","nav_date":"20181018","market":"E","start_date":"20180101","end_date":"20181019"}`,
		},
		{
			name:   "no parameter",
			params: FundDailyNAVParams{},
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
