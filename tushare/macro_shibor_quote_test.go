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

func TestSHIBORQuote(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","bank","on_b","on_a","1w_b","1w_a","2w_b","2w_a","1m_b","1m_a"],"items":[["20181101","民生银行",2.54,2.54,2.65,2.65,2.67,2.67,2.68,2.68],["20181101","国开行",2.57,2.57,2.71,2.71,2.75,2.75,2.69,2.69]]}}`))
	})

	items, err := api.SHIBORQuote(context.Background(), &SHIBORQuoteParams{
		Date: "20181101",
		Fields: []string{
			SHIBORQuoteFieldDate,
			SHIBORQuoteFieldBank,
			SHIBORQuoteFieldOvernightBid,
			SHIBORQuoteFieldOvernightAsk,
			SHIBORQuoteFieldOneWeekBid,
			SHIBORQuoteFieldOneWeekAsk,
			SHIBORQuoteFieldTwoWeekBid,
			SHIBORQuoteFieldTwoWeekAsk,
			SHIBORQuoteFieldOneMonthBid,
			SHIBORQuoteFieldOneMonthAsk,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "shibor_quote" {
		t.Fatalf("expected api_name %q, got %v", "shibor_quote", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "date,bank,on_b,on_a,1w_b,1w_a,2w_b,2w_a,1m_b,1m_a" {
		t.Fatalf("expected fields %q, got %v", "date,bank,on_b,on_a,1w_b,1w_a,2w_b,2w_a,1m_b,1m_a", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["date"]; got != "20181101" {
		t.Fatalf("expected date %q, got %v", "20181101", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Date != "20181101" {
		t.Errorf("expected date %q, got %q", "20181101", first.Date)
	}
	if first.Bank != "民生银行" {
		t.Errorf("expected bank %q, got %q", "民生银行", first.Bank)
	}
	if first.OvernightBid != 2.54 {
		t.Errorf("expected on_b %v, got %v", 2.54, first.OvernightBid)
	}
	if first.OvernightAsk != 2.54 {
		t.Errorf("expected on_a %v, got %v", 2.54, first.OvernightAsk)
	}
	if first.OneWeekBid != 2.65 {
		t.Errorf("expected 1w_b %v, got %v", 2.65, first.OneWeekBid)
	}
	if first.OneWeekAsk != 2.65 {
		t.Errorf("expected 1w_a %v, got %v", 2.65, first.OneWeekAsk)
	}
	if first.TwoWeekBid != 2.67 {
		t.Errorf("expected 2w_b %v, got %v", 2.67, first.TwoWeekBid)
	}
	if first.TwoWeekAsk != 2.67 {
		t.Errorf("expected 2w_a %v, got %v", 2.67, first.TwoWeekAsk)
	}
	if first.OneMonthBid != 2.68 {
		t.Errorf("expected 1m_b %v, got %v", 2.68, first.OneMonthBid)
	}
	if first.OneMonthAsk != 2.68 {
		t.Errorf("expected 1m_a %v, got %v", 2.68, first.OneMonthAsk)
	}

	second := items[1]
	if second.Date != "20181101" {
		t.Errorf("expected date %q, got %q", "20181101", second.Date)
	}
	if second.Bank != "国开行" {
		t.Errorf("expected bank %q, got %q", "国开行", second.Bank)
	}
	if second.OvernightBid != 2.57 {
		t.Errorf("expected on_b %v, got %v", 2.57, second.OvernightBid)
	}
	if second.OvernightAsk != 2.57 {
		t.Errorf("expected on_a %v, got %v", 2.57, second.OvernightAsk)
	}
	if second.OneWeekBid != 2.71 {
		t.Errorf("expected 1w_b %v, got %v", 2.71, second.OneWeekBid)
	}
	if second.OneWeekAsk != 2.71 {
		t.Errorf("expected 1w_a %v, got %v", 2.71, second.OneWeekAsk)
	}
	if second.TwoWeekBid != 2.75 {
		t.Errorf("expected 2w_b %v, got %v", 2.75, second.TwoWeekBid)
	}
	if second.TwoWeekAsk != 2.75 {
		t.Errorf("expected 2w_a %v, got %v", 2.75, second.TwoWeekAsk)
	}
	if second.OneMonthBid != 2.69 {
		t.Errorf("expected 1m_b %v, got %v", 2.69, second.OneMonthBid)
	}
	if second.OneMonthAsk != 2.69 {
		t.Errorf("expected 1m_a %v, got %v", 2.69, second.OneMonthAsk)
	}
}

func TestSHIBORQuoteAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["date","bank","on_b","on_a","1w_b","1w_a","2w_b","2w_a","1m_b","1m_a","3m_b","3m_a","6m_b","6m_a","9m_b","9m_a","1y_b","1y_a"],"items":[["date","bank",3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5]]}}`))
	})

	items, err := api.SHIBORQuote(context.Background(), &SHIBORQuoteParams{
		Date:   "20181101",
		Fields: ShiborQuoteFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "date,bank,on_b,on_a,1w_b,1w_a,2w_b,2w_a,1m_b,1m_a,3m_b,3m_a,6m_b,6m_a,9m_b,9m_a,1y_b,1y_a"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &SHIBORQuoteItem{
		Date:          "date",
		Bank:          "bank",
		OvernightBid:  3.5,
		OvernightAsk:  4.5,
		OneWeekBid:    5.5,
		OneWeekAsk:    6.5,
		TwoWeekBid:    7.5,
		TwoWeekAsk:    8.5,
		OneMonthBid:   9.5,
		OneMonthAsk:   10.5,
		ThreeMonthBid: 11.5,
		ThreeMonthAsk: 12.5,
		SixMonthBid:   13.5,
		SixMonthAsk:   14.5,
		NineMonthBid:  15.5,
		NineMonthAsk:  16.5,
		OneYearBid:    17.5,
		OneYearAsk:    18.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestSHIBORQuoteAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SHIBORQuote(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestSHIBORQuoteWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SHIBORQuote(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestSHIBORQuoteAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SHIBORQuote(context.Background(), &SHIBORQuoteParams{
		Date:      "20181101",
		StartDate: "20180101",
		EndDate:   "20181101",
		Bank:      "民生银行",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"date":       "20181101",
		"start_date": "20180101",
		"end_date":   "20181101",
		"bank":       "民生银行",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestSHIBORQuoteInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *SHIBORQuoteParams
	}{
		{"date with dashes", &SHIBORQuoteParams{Date: "2018-05-02"}},
		{"date out of the calendar", &SHIBORQuoteParams{Date: "20180532"}},
		{"start_date with dashes", &SHIBORQuoteParams{Date: "20181101", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &SHIBORQuoteParams{Date: "20181101", StartDate: "20180532"}},
		{"end_date with dashes", &SHIBORQuoteParams{Date: "20181101", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &SHIBORQuoteParams{Date: "20181101", EndDate: "20180532"}},
		{"unknown field", &SHIBORQuoteParams{Date: "20181101", Fields: []string{SHIBORQuoteFieldDate, "gross_margin"}}},
		{"empty field", &SHIBORQuoteParams{Date: "20181101", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SHIBORQuote(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestSHIBORQuoteInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &SHIBORQuoteParams{
		Date: "20181101",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SHIBORQuote(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestSHIBORQuoteDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.SHIBORQuote(context.Background(), &SHIBORQuoteParams{
		Date: "20181101",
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

func TestSHIBORQuoteDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","on_b"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.SHIBORQuote(context.Background(), &SHIBORQuoteParams{
		Date: "20181101",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestSHIBORQuoteParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params SHIBORQuoteParams
		want   string
	}{
		{
			name: "every parameter",
			params: SHIBORQuoteParams{
				Date:      "20181101",
				StartDate: "20180101",
				EndDate:   "20181101",
				Bank:      "民生银行",
			},
			want: `{"date":"20181101","start_date":"20180101","end_date":"20181101","bank":"民生银行"}`,
		},
		{
			name:   "no parameter",
			params: SHIBORQuoteParams{},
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
