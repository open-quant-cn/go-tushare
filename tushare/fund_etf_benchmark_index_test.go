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

func TestFundETFBenchmarkIndex(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","indx_name","pub_date","bp"],"items":[["000068.SH","上证自然资源指数","20100528",1000.0],["000001.SH","上证综合指数","19910715",100.0]]}}`))
	})

	items, err := api.ETFBenchmarkIndex(context.Background(), &FundETFBenchmarkIndexParams{
		TSCode: "000068.SH",
		Fields: []string{
			FundETFBenchmarkIndexFieldTSCode,
			FundETFBenchmarkIndexFieldIndxName,
			FundETFBenchmarkIndexFieldPubDate,
			FundETFBenchmarkIndexFieldBp,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "etf_index" {
		t.Fatalf("expected api_name %q, got %v", "etf_index", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,indx_name,pub_date,bp" {
		t.Fatalf("expected fields %q, got %v", "ts_code,indx_name,pub_date,bp", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "000068.SH" {
		t.Fatalf("expected ts_code %q, got %v", "000068.SH", got)
	}

	if _, ok := params["pub_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "000068.SH" {
		t.Errorf("expected ts_code %q, got %q", "000068.SH", first.TSCode)
	}
	if first.IndxName != "上证自然资源指数" {
		t.Errorf("expected indx_name %q, got %q", "上证自然资源指数", first.IndxName)
	}
	if first.PubDate != "20100528" {
		t.Errorf("expected pub_date %q, got %q", "20100528", first.PubDate)
	}
	if first.Bp != 1000.0 {
		t.Errorf("expected bp %v, got %v", 1000.0, first.Bp)
	}

	second := items[1]
	if second.TSCode != "000001.SH" {
		t.Errorf("expected ts_code %q, got %q", "000001.SH", second.TSCode)
	}
	if second.IndxName != "上证综合指数" {
		t.Errorf("expected indx_name %q, got %q", "上证综合指数", second.IndxName)
	}
	if second.PubDate != "19910715" {
		t.Errorf("expected pub_date %q, got %q", "19910715", second.PubDate)
	}
	if second.Bp != 100.0 {
		t.Errorf("expected bp %v, got %v", 100.0, second.Bp)
	}
}

func TestFundETFBenchmarkIndexAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","indx_name","indx_csname","pub_party_name","pub_date","base_date","bp","adj_circle"],"items":[["ts_code","indx_name","indx_csname","pub_party_name","pub_date","base_date",7.5,"adj_circle"]]}}`))
	})

	items, err := api.ETFBenchmarkIndex(context.Background(), &FundETFBenchmarkIndexParams{
		TSCode: "000068.SH",
		Fields: FundETFBenchmarkIndexFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,indx_name,indx_csname,pub_party_name,pub_date,base_date,bp,adj_circle"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundETFBenchmarkIndexItem{
		TSCode:       "ts_code",
		IndxName:     "indx_name",
		IndxCsname:   "indx_csname",
		PubPartyName: "pub_party_name",
		PubDate:      "pub_date",
		BaseDate:     "base_date",
		Bp:           7.5,
		AdjCircle:    "adj_circle",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundETFBenchmarkIndexAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ETFBenchmarkIndex(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundETFBenchmarkIndexWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ETFBenchmarkIndex(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundETFBenchmarkIndexAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ETFBenchmarkIndex(context.Background(), &FundETFBenchmarkIndexParams{
		TSCode:   "000068.SH",
		PubDate:  "20100528",
		BaseDate: "20091231",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":   "000068.SH",
		"pub_date":  "20100528",
		"base_date": "20091231",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundETFBenchmarkIndexInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundETFBenchmarkIndexParams
	}{
		{"pub_date with dashes", &FundETFBenchmarkIndexParams{TSCode: "000068.SH", PubDate: "2018-05-02"}},
		{"pub_date out of the calendar", &FundETFBenchmarkIndexParams{TSCode: "000068.SH", PubDate: "20180532"}},
		{"base_date with dashes", &FundETFBenchmarkIndexParams{TSCode: "000068.SH", BaseDate: "2018-05-02"}},
		{"base_date out of the calendar", &FundETFBenchmarkIndexParams{TSCode: "000068.SH", BaseDate: "20180532"}},
		{"unknown field", &FundETFBenchmarkIndexParams{TSCode: "000068.SH", Fields: []string{FundETFBenchmarkIndexFieldTSCode, "gross_margin"}}},
		{"empty field", &FundETFBenchmarkIndexParams{TSCode: "000068.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFBenchmarkIndex(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFBenchmarkIndexInvalidRequestOption(t *testing.T) {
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

	params := &FundETFBenchmarkIndexParams{
		TSCode: "000068.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFBenchmarkIndex(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFBenchmarkIndexDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ETFBenchmarkIndex(context.Background(), &FundETFBenchmarkIndexParams{
		TSCode: "000068.SH",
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

func TestFundETFBenchmarkIndexDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","bp"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ETFBenchmarkIndex(context.Background(), &FundETFBenchmarkIndexParams{
		TSCode: "000068.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundETFBenchmarkIndexParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundETFBenchmarkIndexParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundETFBenchmarkIndexParams{
				TSCode:   "000068.SH",
				PubDate:  "20100528",
				BaseDate: "20091231",
			},
			want: `{"ts_code":"000068.SH","pub_date":"20100528","base_date":"20091231"}`,
		},
		{
			name:   "no parameter",
			params: FundETFBenchmarkIndexParams{},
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
