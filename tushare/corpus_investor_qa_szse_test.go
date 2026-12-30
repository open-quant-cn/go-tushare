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

func TestInvestorQASZSE(t *testing.T) {
	var body map[string]any

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","trade_date","q","a","pub_time","industry"],"items":[["ts_code","name","trade_date","q","a","pub_time","industry"]]}}`))
	})

	items, err := api.InvestorQASZSE(context.Background(), &InvestorQASZSEParams{
		TSCode:    "600000.SH",
		TradeDate: "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
		PubStart:  "2025-06-03 16:43:03",
		PubEnd:    "2025-06-03 18:43:23",
		Fields: []string{
			InvestorQASZSEFieldTSCode,
			InvestorQASZSEFieldName,
			InvestorQASZSEFieldTradeDate,
			InvestorQASZSEFieldQ,
			InvestorQASZSEFieldA,
			InvestorQASZSEFieldPubTime,
			InvestorQASZSEFieldIndustry,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "irm_qa_sz" {
		t.Fatalf("expected api_name %q, got %v", "irm_qa_sz", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,trade_date,q,a,pub_time,industry" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,trade_date,q,a,pub_time,industry", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":    "600000.SH",
		"trade_date": "20250102",
		"start_date": "20250102",
		"end_date":   "20250131",
		"pub_start":  "2025-06-03 16:43:03",
		"pub_end":    "2025-06-03 18:43:23",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &InvestorQASZSEItem{
		TSCode:    "ts_code",
		Name:      "name",
		TradeDate: "trade_date",
		Q:         "q",
		A:         "a",
		PubTime:   "pub_time",
		Industry:  "industry",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestInvestorQASZSEParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params InvestorQASZSEParams
		want   string
	}{
		{
			name: "every parameter",
			params: InvestorQASZSEParams{
				TSCode:    "600000.SH",
				TradeDate: "20250102",
				StartDate: "20250102",
				EndDate:   "20250131",
				PubStart:  "2025-06-03 16:43:03",
				PubEnd:    "2025-06-03 18:43:23",
			},
			want: `{"ts_code":"600000.SH","trade_date":"20250102","start_date":"20250102","end_date":"20250131","pub_start":"2025-06-03 16:43:03","pub_end":"2025-06-03 18:43:23"}`,
		},
		{
			name:   "no parameter",
			params: InvestorQASZSEParams{},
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

func TestInvestorQASZSEInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *InvestorQASZSEParams
	}{
		{
			name: "trade_date with dashes",
			params: &InvestorQASZSEParams{
				TSCode:    "600000.SH",
				TradeDate: "2018-05-02",
				StartDate: "20250102",
				EndDate:   "20250131",
				PubStart:  "2025-06-03 16:43:03",
				PubEnd:    "2025-06-03 18:43:23",
			},
		},
		{
			name: "trade_date out of the calendar",
			params: &InvestorQASZSEParams{
				TSCode:    "600000.SH",
				TradeDate: "20180532",
				StartDate: "20250102",
				EndDate:   "20250131",
				PubStart:  "2025-06-03 16:43:03",
				PubEnd:    "2025-06-03 18:43:23",
			},
		},
		{
			name: "start_date with dashes",
			params: &InvestorQASZSEParams{
				TSCode:    "600000.SH",
				TradeDate: "20250102",
				StartDate: "2018-05-02",
				EndDate:   "20250131",
				PubStart:  "2025-06-03 16:43:03",
				PubEnd:    "2025-06-03 18:43:23",
			},
		},
		{
			name: "start_date out of the calendar",
			params: &InvestorQASZSEParams{
				TSCode:    "600000.SH",
				TradeDate: "20250102",
				StartDate: "20180532",
				EndDate:   "20250131",
				PubStart:  "2025-06-03 16:43:03",
				PubEnd:    "2025-06-03 18:43:23",
			},
		},
		{
			name: "end_date with dashes",
			params: &InvestorQASZSEParams{
				TSCode:    "600000.SH",
				TradeDate: "20250102",
				StartDate: "20250102",
				EndDate:   "2018-05-02",
				PubStart:  "2025-06-03 16:43:03",
				PubEnd:    "2025-06-03 18:43:23",
			},
		},
		{
			name: "end_date out of the calendar",
			params: &InvestorQASZSEParams{
				TSCode:    "600000.SH",
				TradeDate: "20250102",
				StartDate: "20250102",
				EndDate:   "20180532",
				PubStart:  "2025-06-03 16:43:03",
				PubEnd:    "2025-06-03 18:43:23",
			},
		},
		{
			name: "unknown field",
			params: &InvestorQASZSEParams{
				TSCode:    "600000.SH",
				TradeDate: "20250102",
				StartDate: "20250102",
				EndDate:   "20250131",
				PubStart:  "2025-06-03 16:43:03",
				PubEnd:    "2025-06-03 18:43:23",
				Fields: []string{
					InvestorQASZSEFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &InvestorQASZSEParams{
				TSCode:    "600000.SH",
				TradeDate: "20250102",
				StartDate: "20250102",
				EndDate:   "20250131",
				PubStart:  "2025-06-03 16:43:03",
				PubEnd:    "2025-06-03 18:43:23",
				Fields:    []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.InvestorQASZSE(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestInvestorQASZSEAPIError(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.InvestorQASZSE(context.Background(), &InvestorQASZSEParams{
		TSCode:    "600000.SH",
		TradeDate: "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
		PubStart:  "2025-06-03 16:43:03",
		PubEnd:    "2025-06-03 18:43:23",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestInvestorQASZSEWithoutData(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.InvestorQASZSE(context.Background(), &InvestorQASZSEParams{
		TSCode:    "600000.SH",
		TradeDate: "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
		PubStart:  "2025-06-03 16:43:03",
		PubEnd:    "2025-06-03 18:43:23",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestInvestorQASZSEDecodeError(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","trade_date","q","a","pub_time","industry"],"items":[[1,"name","trade_date","q","a","pub_time","industry"]]}}`))
	})

	items, err := api.InvestorQASZSE(context.Background(), &InvestorQASZSEParams{
		TSCode:    "600000.SH",
		TradeDate: "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
		PubStart:  "2025-06-03 16:43:03",
		PubEnd:    "2025-06-03 18:43:23",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestInvestorQASZSEDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.InvestorQASZSE(context.Background(), &InvestorQASZSEParams{
		TSCode:    "600000.SH",
		TradeDate: "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
		PubStart:  "2025-06-03 16:43:03",
		PubEnd:    "2025-06-03 18:43:23",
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

func TestInvestorQASZSEInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &InvestorQASZSEParams{
		TSCode:    "600000.SH",
		TradeDate: "20250102",
		StartDate: "20250102",
		EndDate:   "20250131",
		PubStart:  "2025-06-03 16:43:03",
		PubEnd:    "2025-06-03 18:43:23",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.InvestorQASZSE(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestInvestorQASZSENilParams(t *testing.T) {
	var calls atomic.Int32

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.InvestorQASZSE(context.Background(), nil)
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
