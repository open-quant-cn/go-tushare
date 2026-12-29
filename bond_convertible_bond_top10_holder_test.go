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

func TestConvertibleBondTop10Holder(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","end_date","holder_rank","holder_name","hold_amount","hold_ratio"],"items":[["110059.SH","20250630",1,"中国移动通信集团广东有限公司",9085.323,23.78],["110059.SH","20250630",2,"中信建投证券股份有限公司",2449.408,6.41]]}}`))
	})

	items, err := api.ConvertibleBondTop10Holder(context.Background(), &ConvertibleBondTop10HolderParams{
		TSCode: "110059.SH",
		Fields: []string{
			ConvertibleBondTop10HolderFieldTSCode,
			ConvertibleBondTop10HolderFieldEndDate,
			ConvertibleBondTop10HolderFieldHolderRank,
			ConvertibleBondTop10HolderFieldHolderName,
			ConvertibleBondTop10HolderFieldHoldAmount,
			ConvertibleBondTop10HolderFieldHoldRatio,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "top10_cb_holders" {
		t.Fatalf("expected api_name %q, got %v", "top10_cb_holders", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,end_date,holder_rank,holder_name,hold_amount,hold_ratio" {
		t.Fatalf("expected fields %q, got %v", "ts_code,end_date,holder_rank,holder_name,hold_amount,hold_ratio", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "110059.SH" {
		t.Fatalf("expected ts_code %q, got %v", "110059.SH", got)
	}

	if _, ok := params["period"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "110059.SH" {
		t.Errorf("expected ts_code %q, got %q", "110059.SH", first.TSCode)
	}
	if first.EndDate != "20250630" {
		t.Errorf("expected end_date %q, got %q", "20250630", first.EndDate)
	}
	if first.HolderRank != 1 {
		t.Errorf("expected holder_rank %v, got %v", 1, first.HolderRank)
	}
	if first.HolderName != "中国移动通信集团广东有限公司" {
		t.Errorf("expected holder_name %q, got %q", "中国移动通信集团广东有限公司", first.HolderName)
	}
	if first.HoldAmount != 9085.323 {
		t.Errorf("expected hold_amount %v, got %v", 9085.323, first.HoldAmount)
	}
	if first.HoldRatio != 23.78 {
		t.Errorf("expected hold_ratio %v, got %v", 23.78, first.HoldRatio)
	}

	second := items[1]
	if second.TSCode != "110059.SH" {
		t.Errorf("expected ts_code %q, got %q", "110059.SH", second.TSCode)
	}
	if second.EndDate != "20250630" {
		t.Errorf("expected end_date %q, got %q", "20250630", second.EndDate)
	}
	if second.HolderRank != 2 {
		t.Errorf("expected holder_rank %v, got %v", 2, second.HolderRank)
	}
	if second.HolderName != "中信建投证券股份有限公司" {
		t.Errorf("expected holder_name %q, got %q", "中信建投证券股份有限公司", second.HolderName)
	}
	if second.HoldAmount != 2449.408 {
		t.Errorf("expected hold_amount %v, got %v", 2449.408, second.HoldAmount)
	}
	if second.HoldRatio != 6.41 {
		t.Errorf("expected hold_ratio %v, got %v", 6.41, second.HoldRatio)
	}
}

func TestConvertibleBondTop10HolderAllFields(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","end_date","holder_rank","holder_name","hold_amount","hold_ratio"],"items":[["ts_code","end_date",3,"holder_name",5.5,6.5]]}}`))
	})

	items, err := api.ConvertibleBondTop10Holder(context.Background(), &ConvertibleBondTop10HolderParams{
		TSCode: "110059.SH",
		Fields: convertibleBondTop10HolderFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,end_date,holder_rank,holder_name,hold_amount,hold_ratio"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &ConvertibleBondTop10HolderItem{
		TSCode:     "ts_code",
		EndDate:    "end_date",
		HolderRank: 3,
		HolderName: "holder_name",
		HoldAmount: 5.5,
		HoldRatio:  6.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestConvertibleBondTop10HolderAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ConvertibleBondTop10Holder(context.Background(), &ConvertibleBondTop10HolderParams{
		TSCode: "110059.SH",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestConvertibleBondTop10HolderWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ConvertibleBondTop10Holder(context.Background(), &ConvertibleBondTop10HolderParams{
		TSCode: "110059.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestConvertibleBondTop10HolderAllParams(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ConvertibleBondTop10Holder(context.Background(), &ConvertibleBondTop10HolderParams{
		TSCode:    "110059.SH",
		Period:    "20250630",
		StartDate: "20250101",
		EndDate:   "20250630",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "110059.SH",
		"period":     "20250630",
		"start_date": "20250101",
		"end_date":   "20250630",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestConvertibleBondTop10HolderInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *ConvertibleBondTop10HolderParams
	}{
		{"no parameter", nil},
		{"missing ts_code", &ConvertibleBondTop10HolderParams{}},
		{"ts_code without suffix", &ConvertibleBondTop10HolderParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &ConvertibleBondTop10HolderParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &ConvertibleBondTop10HolderParams{TSCode: "600000.SH, 600036.SH"}},
		{"period with dashes", &ConvertibleBondTop10HolderParams{TSCode: "110059.SH", Period: "2018-05-02"}},
		{"period out of the calendar", &ConvertibleBondTop10HolderParams{TSCode: "110059.SH", Period: "20180532"}},
		{"start_date with dashes", &ConvertibleBondTop10HolderParams{TSCode: "110059.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &ConvertibleBondTop10HolderParams{TSCode: "110059.SH", StartDate: "20180532"}},
		{"end_date with dashes", &ConvertibleBondTop10HolderParams{TSCode: "110059.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &ConvertibleBondTop10HolderParams{TSCode: "110059.SH", EndDate: "20180532"}},
		{"unknown field", &ConvertibleBondTop10HolderParams{TSCode: "110059.SH", Fields: []string{ConvertibleBondTop10HolderFieldTSCode, "gross_margin"}}},
		{"empty field", &ConvertibleBondTop10HolderParams{TSCode: "110059.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondTop10Holder(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondTop10HolderInvalidRequestOption(t *testing.T) {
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

	params := &ConvertibleBondTop10HolderParams{
		TSCode: "110059.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondTop10Holder(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondTop10HolderDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ConvertibleBondTop10Holder(context.Background(), &ConvertibleBondTop10HolderParams{
		TSCode: "110059.SH",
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

func TestConvertibleBondTop10HolderDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","holder_rank"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ConvertibleBondTop10Holder(context.Background(), &ConvertibleBondTop10HolderParams{
		TSCode: "110059.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestConvertibleBondTop10HolderParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params ConvertibleBondTop10HolderParams
		want   string
	}{
		{
			name: "every parameter",
			params: ConvertibleBondTop10HolderParams{
				TSCode:    "110059.SH",
				Period:    "20250630",
				StartDate: "20250101",
				EndDate:   "20250630",
			},
			want: `{"ts_code":"110059.SH","period":"20250630","start_date":"20250101","end_date":"20250630"}`,
		},
		{
			name:   "no parameter",
			params: ConvertibleBondTop10HolderParams{},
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
