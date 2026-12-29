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

func TestConvertibleBondConversionResult(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","end_date","convert_price","convert_val","convert_ratio","acc_convert_ratio"],"items":[["110027.SH","2015-02-16",12.0,117572928.0,2.939323,99.9126],["110027.SH","2015-02-13",12.0,521211288.0,13.030282,96.9733]]}}`))
	})

	items, err := api.ConvertibleBondConversionResult(context.Background(), &ConvertibleBondConversionResultParams{
		TSCode: "110027.SH",
		Fields: []string{
			ConvertibleBondConversionResultFieldTSCode,
			ConvertibleBondConversionResultFieldEndDate,
			ConvertibleBondConversionResultFieldConvertPrice,
			ConvertibleBondConversionResultFieldConvertVal,
			ConvertibleBondConversionResultFieldConvertRatio,
			ConvertibleBondConversionResultFieldAccConvertRatio,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cb_share" {
		t.Fatalf("expected api_name %q, got %v", "cb_share", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,end_date,convert_price,convert_val,convert_ratio,acc_convert_ratio" {
		t.Fatalf("expected fields %q, got %v", "ts_code,end_date,convert_price,convert_val,convert_ratio,acc_convert_ratio", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "110027.SH" {
		t.Fatalf("expected ts_code %q, got %v", "110027.SH", got)
	}

	if _, ok := params["ann_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "110027.SH" {
		t.Errorf("expected ts_code %q, got %q", "110027.SH", first.TSCode)
	}
	if first.EndDate != "2015-02-16" {
		t.Errorf("expected end_date %q, got %q", "2015-02-16", first.EndDate)
	}
	if first.ConvertPrice != 12.0 {
		t.Errorf("expected convert_price %v, got %v", 12.0, first.ConvertPrice)
	}
	if first.ConvertVal != 117572928.0 {
		t.Errorf("expected convert_val %v, got %v", 117572928.0, first.ConvertVal)
	}
	if first.ConvertRatio != 2.939323 {
		t.Errorf("expected convert_ratio %v, got %v", 2.939323, first.ConvertRatio)
	}
	if first.AccConvertRatio != 99.9126 {
		t.Errorf("expected acc_convert_ratio %v, got %v", 99.9126, first.AccConvertRatio)
	}

	second := items[1]
	if second.TSCode != "110027.SH" {
		t.Errorf("expected ts_code %q, got %q", "110027.SH", second.TSCode)
	}
	if second.EndDate != "2015-02-13" {
		t.Errorf("expected end_date %q, got %q", "2015-02-13", second.EndDate)
	}
	if second.ConvertPrice != 12.0 {
		t.Errorf("expected convert_price %v, got %v", 12.0, second.ConvertPrice)
	}
	if second.ConvertVal != 521211288.0 {
		t.Errorf("expected convert_val %v, got %v", 521211288.0, second.ConvertVal)
	}
	if second.ConvertRatio != 13.030282 {
		t.Errorf("expected convert_ratio %v, got %v", 13.030282, second.ConvertRatio)
	}
	if second.AccConvertRatio != 96.9733 {
		t.Errorf("expected acc_convert_ratio %v, got %v", 96.9733, second.AccConvertRatio)
	}
}

func TestConvertibleBondConversionResultAllFields(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","bond_short_name","publish_date","end_date","issue_size","convert_price_initial","convert_price","convert_val","convert_vol","convert_ratio","acc_convert_val","acc_convert_vol","acc_convert_ratio","remain_size","total_shares"],"items":[["ts_code","bond_short_name","publish_date","end_date",5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5]]}}`))
	})

	items, err := api.ConvertibleBondConversionResult(context.Background(), &ConvertibleBondConversionResultParams{
		TSCode: "110027.SH",
		Fields: convertibleBondConversionResultFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,bond_short_name,publish_date,end_date,issue_size,convert_price_initial,convert_price,convert_val,convert_vol,convert_ratio,acc_convert_val,acc_convert_vol,acc_convert_ratio,remain_size,total_shares"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &ConvertibleBondConversionResultItem{
		TSCode:              "ts_code",
		BondShortName:       "bond_short_name",
		PublishDate:         "publish_date",
		EndDate:             "end_date",
		IssueSize:           5.5,
		ConvertPriceInitial: 6.5,
		ConvertPrice:        7.5,
		ConvertVal:          8.5,
		ConvertVol:          9.5,
		ConvertRatio:        10.5,
		AccConvertVal:       11.5,
		AccConvertVol:       12.5,
		AccConvertRatio:     13.5,
		RemainSize:          14.5,
		TotalShares:         15.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestConvertibleBondConversionResultAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ConvertibleBondConversionResult(context.Background(), &ConvertibleBondConversionResultParams{
		TSCode: "110027.SH",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestConvertibleBondConversionResultWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ConvertibleBondConversionResult(context.Background(), &ConvertibleBondConversionResultParams{
		TSCode: "110027.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestConvertibleBondConversionResultAllParams(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ConvertibleBondConversionResult(context.Background(), &ConvertibleBondConversionResultParams{
		TSCode:    "110027.SH",
		AnnDate:   "20150216",
		StartDate: "20150101",
		EndDate:   "20150216",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "110027.SH",
		"ann_date":   "20150216",
		"start_date": "20150101",
		"end_date":   "20150216",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestConvertibleBondConversionResultInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *ConvertibleBondConversionResultParams
	}{
		{"no parameter", nil},
		{"missing ts_code", &ConvertibleBondConversionResultParams{}},
		{"ts_code without suffix", &ConvertibleBondConversionResultParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &ConvertibleBondConversionResultParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &ConvertibleBondConversionResultParams{TSCode: "600000.SH, 600036.SH"}},
		{"ann_date with dashes", &ConvertibleBondConversionResultParams{TSCode: "110027.SH", AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &ConvertibleBondConversionResultParams{TSCode: "110027.SH", AnnDate: "20180532"}},
		{"start_date with dashes", &ConvertibleBondConversionResultParams{TSCode: "110027.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &ConvertibleBondConversionResultParams{TSCode: "110027.SH", StartDate: "20180532"}},
		{"end_date with dashes", &ConvertibleBondConversionResultParams{TSCode: "110027.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &ConvertibleBondConversionResultParams{TSCode: "110027.SH", EndDate: "20180532"}},
		{"unknown field", &ConvertibleBondConversionResultParams{TSCode: "110027.SH", Fields: []string{ConvertibleBondConversionResultFieldTSCode, "gross_margin"}}},
		{"empty field", &ConvertibleBondConversionResultParams{TSCode: "110027.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondConversionResult(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondConversionResultInvalidRequestOption(t *testing.T) {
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

	params := &ConvertibleBondConversionResultParams{
		TSCode: "110027.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondConversionResult(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondConversionResultDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ConvertibleBondConversionResult(context.Background(), &ConvertibleBondConversionResultParams{
		TSCode: "110027.SH",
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

func TestConvertibleBondConversionResultDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","issue_size"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ConvertibleBondConversionResult(context.Background(), &ConvertibleBondConversionResultParams{
		TSCode: "110027.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestConvertibleBondConversionResultParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params ConvertibleBondConversionResultParams
		want   string
	}{
		{
			name: "every parameter",
			params: ConvertibleBondConversionResultParams{
				TSCode:    "110027.SH",
				AnnDate:   "20150216",
				StartDate: "20150101",
				EndDate:   "20150216",
			},
			want: `{"ts_code":"110027.SH","ann_date":"20150216","start_date":"20150101","end_date":"20150216"}`,
		},
		{
			name:   "no parameter",
			params: ConvertibleBondConversionResultParams{},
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
