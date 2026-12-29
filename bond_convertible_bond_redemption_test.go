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

func TestConvertibleBondRedemption(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","call_type","is_call","ann_date","call_date","call_price"],"items":[["113012.SH","强赎","公告强赎","20210818","20210903",100.67],["125069.SZ","强赎","公告强赎","20050429","20050422",101.8]]}}`))
	})

	items, err := api.ConvertibleBondRedemption(context.Background(), &ConvertibleBondRedemptionParams{
		TSCode: "113012.SH",
		Fields: []string{
			ConvertibleBondRedemptionFieldTSCode,
			ConvertibleBondRedemptionFieldCallType,
			ConvertibleBondRedemptionFieldIsCall,
			ConvertibleBondRedemptionFieldAnnDate,
			ConvertibleBondRedemptionFieldCallDate,
			ConvertibleBondRedemptionFieldCallPrice,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cb_call" {
		t.Fatalf("expected api_name %q, got %v", "cb_call", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,call_type,is_call,ann_date,call_date,call_price" {
		t.Fatalf("expected fields %q, got %v", "ts_code,call_type,is_call,ann_date,call_date,call_price", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "113012.SH" {
		t.Fatalf("expected ts_code %q, got %v", "113012.SH", got)
	}

	if _, ok := params["ann_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "113012.SH" {
		t.Errorf("expected ts_code %q, got %q", "113012.SH", first.TSCode)
	}
	if first.CallType != "强赎" {
		t.Errorf("expected call_type %q, got %q", "强赎", first.CallType)
	}
	if first.IsCall != "公告强赎" {
		t.Errorf("expected is_call %q, got %q", "公告强赎", first.IsCall)
	}
	if first.AnnDate != "20210818" {
		t.Errorf("expected ann_date %q, got %q", "20210818", first.AnnDate)
	}
	if first.CallDate != "20210903" {
		t.Errorf("expected call_date %q, got %q", "20210903", first.CallDate)
	}
	if first.CallPrice != 100.67 {
		t.Errorf("expected call_price %v, got %v", 100.67, first.CallPrice)
	}

	second := items[1]
	if second.TSCode != "125069.SZ" {
		t.Errorf("expected ts_code %q, got %q", "125069.SZ", second.TSCode)
	}
	if second.CallType != "强赎" {
		t.Errorf("expected call_type %q, got %q", "强赎", second.CallType)
	}
	if second.IsCall != "公告强赎" {
		t.Errorf("expected is_call %q, got %q", "公告强赎", second.IsCall)
	}
	if second.AnnDate != "20050429" {
		t.Errorf("expected ann_date %q, got %q", "20050429", second.AnnDate)
	}
	if second.CallDate != "20050422" {
		t.Errorf("expected call_date %q, got %q", "20050422", second.CallDate)
	}
	if second.CallPrice != 101.8 {
		t.Errorf("expected call_price %v, got %v", 101.8, second.CallPrice)
	}
}

func TestConvertibleBondRedemptionAllFields(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","call_type","is_call","ann_date","call_date","call_price","call_price_tax","call_vol","call_amount","payment_date","call_reg_date"],"items":[["ts_code","call_type","is_call","ann_date","call_date",6.5,7.5,8.5,9.5,"payment_date","call_reg_date"]]}}`))
	})

	items, err := api.ConvertibleBondRedemption(context.Background(), &ConvertibleBondRedemptionParams{
		TSCode: "113012.SH",
		Fields: convertibleBondRedemptionFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,call_type,is_call,ann_date,call_date,call_price,call_price_tax,call_vol,call_amount,payment_date,call_reg_date"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &ConvertibleBondRedemptionItem{
		TSCode:       "ts_code",
		CallType:     "call_type",
		IsCall:       "is_call",
		AnnDate:      "ann_date",
		CallDate:     "call_date",
		CallPrice:    6.5,
		CallPriceTax: 7.5,
		CallVol:      8.5,
		CallAmount:   9.5,
		PaymentDate:  "payment_date",
		CallRegDate:  "call_reg_date",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestConvertibleBondRedemptionAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ConvertibleBondRedemption(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestConvertibleBondRedemptionWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ConvertibleBondRedemption(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestConvertibleBondRedemptionAllParams(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ConvertibleBondRedemption(context.Background(), &ConvertibleBondRedemptionParams{
		TSCode:    "113012.SH",
		AnnDate:   "20210818",
		StartDate: "20210101",
		EndDate:   "20210821",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "113012.SH",
		"ann_date":   "20210818",
		"start_date": "20210101",
		"end_date":   "20210821",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestConvertibleBondRedemptionInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *ConvertibleBondRedemptionParams
	}{
		{"ts_code without suffix", &ConvertibleBondRedemptionParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &ConvertibleBondRedemptionParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &ConvertibleBondRedemptionParams{TSCode: "600000.SH, 600036.SH"}},
		{"ann_date with dashes", &ConvertibleBondRedemptionParams{TSCode: "113012.SH", AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &ConvertibleBondRedemptionParams{TSCode: "113012.SH", AnnDate: "20180532"}},
		{"start_date with dashes", &ConvertibleBondRedemptionParams{TSCode: "113012.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &ConvertibleBondRedemptionParams{TSCode: "113012.SH", StartDate: "20180532"}},
		{"end_date with dashes", &ConvertibleBondRedemptionParams{TSCode: "113012.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &ConvertibleBondRedemptionParams{TSCode: "113012.SH", EndDate: "20180532"}},
		{"unknown field", &ConvertibleBondRedemptionParams{TSCode: "113012.SH", Fields: []string{ConvertibleBondRedemptionFieldTSCode, "gross_margin"}}},
		{"empty field", &ConvertibleBondRedemptionParams{TSCode: "113012.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondRedemption(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondRedemptionInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &ConvertibleBondRedemptionParams{
		TSCode: "113012.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondRedemption(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondRedemptionDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.ConvertibleBondRedemption(context.Background(), &ConvertibleBondRedemptionParams{
		TSCode: "113012.SH",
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

func TestConvertibleBondRedemptionDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","call_price"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ConvertibleBondRedemption(context.Background(), &ConvertibleBondRedemptionParams{
		TSCode: "113012.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestConvertibleBondRedemptionParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params ConvertibleBondRedemptionParams
		want   string
	}{
		{
			name: "every parameter",
			params: ConvertibleBondRedemptionParams{
				TSCode:    "113012.SH",
				AnnDate:   "20210818",
				StartDate: "20210101",
				EndDate:   "20210821",
			},
			want: `{"ts_code":"113012.SH","ann_date":"20210818","start_date":"20210101","end_date":"20210821"}`,
		},
		{
			name:   "no parameter",
			params: ConvertibleBondRedemptionParams{},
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
