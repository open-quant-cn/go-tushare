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

func TestStockTop10FloatShareholder(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","holder_name","hold_amount"],"items":[["600000.SH","20180428","20171231","富德生命人寿保险股份有限公司-传统",2779437000],["600000.SH","20180830","20180630","上海国鑫投资发展有限公司",945569000]]}}`))
	})

	items, err := api.Top10FloatShareholder(context.Background(), &StockTop10FloatShareholderParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockTop10FloatShareholderFieldTSCode,
			StockTop10FloatShareholderFieldAnnDate,
			StockTop10FloatShareholderFieldEndDate,
			StockTop10FloatShareholderFieldHolderName,
			StockTop10FloatShareholderFieldHoldAmount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "top10_floatholders" {
		t.Fatalf("expected api_name %q, got %v", "top10_floatholders", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,end_date,holder_name,hold_amount" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,end_date,holder_name,hold_amount", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "600000.SH" {
		t.Fatalf("expected ts_code %q, got %v", "600000.SH", got)
	}

	if _, ok := params["period"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.AnnDate != "20180428" {
		t.Errorf("expected ann_date %q, got %q", "20180428", first.AnnDate)
	}
	if first.EndDate != "20171231" {
		t.Errorf("expected end_date %q, got %q", "20171231", first.EndDate)
	}
	if first.HolderName != "富德生命人寿保险股份有限公司-传统" {
		t.Errorf("expected holder_name %q, got %q", "富德生命人寿保险股份有限公司-传统", first.HolderName)
	}
	if first.HoldAmount != 2779437000 {
		t.Errorf("expected hold_amount %v, got %v", 2779437000, first.HoldAmount)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.AnnDate != "20180830" {
		t.Errorf("expected ann_date %q, got %q", "20180830", second.AnnDate)
	}
	if second.EndDate != "20180630" {
		t.Errorf("expected end_date %q, got %q", "20180630", second.EndDate)
	}
	if second.HolderName != "上海国鑫投资发展有限公司" {
		t.Errorf("expected holder_name %q, got %q", "上海国鑫投资发展有限公司", second.HolderName)
	}
	if second.HoldAmount != 945569000 {
		t.Errorf("expected hold_amount %v, got %v", 945569000, second.HoldAmount)
	}
}

func TestStockTop10FloatShareholderAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","holder_name","hold_amount","hold_ratio","hold_float_ratio","hold_change","holder_type"],"items":[["ts_code","ann_date","end_date","holder_name",5.5,6.5,7.5,8.5,"holder_type"]]}}`))
	})

	items, err := api.Top10FloatShareholder(context.Background(), &StockTop10FloatShareholderParams{
		TSCode: "600000.SH",
		Fields: stockTop10FloatShareholderFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,end_date,holder_name,hold_amount,hold_ratio,hold_float_ratio,hold_change,holder_type"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockTop10FloatShareholderItem{
		TSCode:         "ts_code",
		AnnDate:        "ann_date",
		EndDate:        "end_date",
		HolderName:     "holder_name",
		HoldAmount:     5.5,
		HoldRatio:      6.5,
		HoldFloatRatio: 7.5,
		HoldChange:     8.5,
		HolderType:     "holder_type",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockTop10FloatShareholderAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.Top10FloatShareholder(context.Background(), &StockTop10FloatShareholderParams{
		TSCode: "600000.SH",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockTop10FloatShareholderWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.Top10FloatShareholder(context.Background(), &StockTop10FloatShareholderParams{
		TSCode: "600000.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockTop10FloatShareholderAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.Top10FloatShareholder(context.Background(), &StockTop10FloatShareholderParams{
		TSCode:    "600000.SH",
		Period:    "20180331",
		AnnDate:   "20180502",
		StartDate: "20170101",
		EndDate:   "20171231",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"period":     "20180331",
		"ann_date":   "20180502",
		"start_date": "20170101",
		"end_date":   "20171231",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockTop10FloatShareholderInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockTop10FloatShareholderParams
	}{
		{"no parameter", nil},
		{"missing ts_code", &StockTop10FloatShareholderParams{}},
		{"ts_code without suffix", &StockTop10FloatShareholderParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockTop10FloatShareholderParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockTop10FloatShareholderParams{TSCode: "600000.SH, 600036.SH"}},
		{"period with dashes", &StockTop10FloatShareholderParams{TSCode: "600000.SH", Period: "2018-05-02"}},
		{"period out of the calendar", &StockTop10FloatShareholderParams{TSCode: "600000.SH", Period: "20180532"}},
		{"ann_date with dashes", &StockTop10FloatShareholderParams{TSCode: "600000.SH", AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &StockTop10FloatShareholderParams{TSCode: "600000.SH", AnnDate: "20180532"}},
		{"start_date with dashes", &StockTop10FloatShareholderParams{TSCode: "600000.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockTop10FloatShareholderParams{TSCode: "600000.SH", StartDate: "20180532"}},
		{"end_date with dashes", &StockTop10FloatShareholderParams{TSCode: "600000.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockTop10FloatShareholderParams{TSCode: "600000.SH", EndDate: "20180532"}},
		{"unknown field", &StockTop10FloatShareholderParams{TSCode: "600000.SH", Fields: []string{StockTop10FloatShareholderFieldTSCode, "gross_margin"}}},
		{"empty field", &StockTop10FloatShareholderParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.Top10FloatShareholder(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockTop10FloatShareholderInvalidRequestOption(t *testing.T) {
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

	params := &StockTop10FloatShareholderParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.Top10FloatShareholder(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockTop10FloatShareholderDoesNotPaginate(t *testing.T) {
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

	if _, err := api.Top10FloatShareholder(context.Background(), &StockTop10FloatShareholderParams{
		TSCode: "600000.SH",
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

func TestStockTop10FloatShareholderDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","hold_amount"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.Top10FloatShareholder(context.Background(), &StockTop10FloatShareholderParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockTop10FloatShareholderParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockTop10FloatShareholderParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockTop10FloatShareholderParams{
				TSCode:    "600000.SH",
				Period:    "20180331",
				AnnDate:   "20180502",
				StartDate: "20170101",
				EndDate:   "20171231",
			},
			want: `{"ts_code":"600000.SH","period":"20180331","ann_date":"20180502","start_date":"20170101","end_date":"20171231"}`,
		},
		{
			name:   "no parameter",
			params: StockTop10FloatShareholderParams{},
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
