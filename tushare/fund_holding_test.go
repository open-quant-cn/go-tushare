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

func TestFundHolding(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","symbol","mkv","amount","stk_mkv_ratio","stk_float_ratio"],"items":[["001753.OF","20180823","20180630","603019.SH",3130994.46,68258.0,4.37,0.01],["001753.OF","20180718","20180630","600845.SH",3594140.0,136400.0,5.02,0.02]]}}`))
	})

	items, err := api.Holding(context.Background(), &FundHoldingParams{
		TSCode: "001753.OF",
		Fields: []string{
			FundHoldingFieldTSCode,
			FundHoldingFieldAnnDate,
			FundHoldingFieldEndDate,
			FundHoldingFieldSymbol,
			FundHoldingFieldMkv,
			FundHoldingFieldAmount,
			FundHoldingFieldStkMkvRatio,
			FundHoldingFieldStkFloatRatio,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_portfolio" {
		t.Fatalf("expected api_name %q, got %v", "fund_portfolio", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,end_date,symbol,mkv,amount,stk_mkv_ratio,stk_float_ratio" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,end_date,symbol,mkv,amount,stk_mkv_ratio,stk_float_ratio", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "001753.OF" {
		t.Fatalf("expected ts_code %q, got %v", "001753.OF", got)
	}

	if _, ok := params["symbol"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "001753.OF" {
		t.Errorf("expected ts_code %q, got %q", "001753.OF", first.TSCode)
	}
	if first.AnnDate != "20180823" {
		t.Errorf("expected ann_date %q, got %q", "20180823", first.AnnDate)
	}
	if first.EndDate != "20180630" {
		t.Errorf("expected end_date %q, got %q", "20180630", first.EndDate)
	}
	if first.Symbol != "603019.SH" {
		t.Errorf("expected symbol %q, got %q", "603019.SH", first.Symbol)
	}
	if first.Mkv != 3130994.46 {
		t.Errorf("expected mkv %v, got %v", 3130994.46, first.Mkv)
	}
	if first.Amount != 68258.0 {
		t.Errorf("expected amount %v, got %v", 68258.0, first.Amount)
	}
	if first.StkMkvRatio != 4.37 {
		t.Errorf("expected stk_mkv_ratio %v, got %v", 4.37, first.StkMkvRatio)
	}
	if first.StkFloatRatio != 0.01 {
		t.Errorf("expected stk_float_ratio %v, got %v", 0.01, first.StkFloatRatio)
	}

	second := items[1]
	if second.TSCode != "001753.OF" {
		t.Errorf("expected ts_code %q, got %q", "001753.OF", second.TSCode)
	}
	if second.AnnDate != "20180718" {
		t.Errorf("expected ann_date %q, got %q", "20180718", second.AnnDate)
	}
	if second.EndDate != "20180630" {
		t.Errorf("expected end_date %q, got %q", "20180630", second.EndDate)
	}
	if second.Symbol != "600845.SH" {
		t.Errorf("expected symbol %q, got %q", "600845.SH", second.Symbol)
	}
	if second.Mkv != 3594140.0 {
		t.Errorf("expected mkv %v, got %v", 3594140.0, second.Mkv)
	}
	if second.Amount != 136400.0 {
		t.Errorf("expected amount %v, got %v", 136400.0, second.Amount)
	}
	if second.StkMkvRatio != 5.02 {
		t.Errorf("expected stk_mkv_ratio %v, got %v", 5.02, second.StkMkvRatio)
	}
	if second.StkFloatRatio != 0.02 {
		t.Errorf("expected stk_float_ratio %v, got %v", 0.02, second.StkFloatRatio)
	}
}

func TestFundHoldingAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","symbol","mkv","amount","stk_mkv_ratio","stk_float_ratio"],"items":[["ts_code","ann_date","end_date","symbol",5.5,6.5,7.5,8.5]]}}`))
	})

	items, err := api.Holding(context.Background(), &FundHoldingParams{
		TSCode: "001753.OF",
		Fields: FundHoldingFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,end_date,symbol,mkv,amount,stk_mkv_ratio,stk_float_ratio"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundHoldingItem{
		TSCode:        "ts_code",
		AnnDate:       "ann_date",
		EndDate:       "end_date",
		Symbol:        "symbol",
		Mkv:           5.5,
		Amount:        6.5,
		StkMkvRatio:   7.5,
		StkFloatRatio: 8.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundHoldingAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.Holding(context.Background(), &FundHoldingParams{
		TSCode: "001753.OF",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundHoldingWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.Holding(context.Background(), &FundHoldingParams{
		TSCode: "001753.OF",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundHoldingAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.Holding(context.Background(), &FundHoldingParams{
		TSCode:    "001753.OF",
		Symbol:    "600000.SH",
		AnnDate:   "20180823",
		Period:    "20180630",
		StartDate: "20180101",
		EndDate:   "20180630",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "001753.OF",
		"symbol":     "600000.SH",
		"ann_date":   "20180823",
		"period":     "20180630",
		"start_date": "20180101",
		"end_date":   "20180630",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundHoldingInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundHoldingParams
	}{
		{"no parameter", nil},
		{"symbol without suffix", &FundHoldingParams{TSCode: "001753.OF", Symbol: "600000"}},
		{"symbol with an unknown suffix", &FundHoldingParams{TSCode: "001753.OF", Symbol: "600000.HK"}},
		{"symbol with a space", &FundHoldingParams{TSCode: "001753.OF", Symbol: "600000.SH, 600036.SH"}},
		{"ann_date with dashes", &FundHoldingParams{TSCode: "001753.OF", AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &FundHoldingParams{TSCode: "001753.OF", AnnDate: "20180532"}},
		{"period with dashes", &FundHoldingParams{TSCode: "001753.OF", Period: "2018-05-02"}},
		{"period out of the calendar", &FundHoldingParams{TSCode: "001753.OF", Period: "20180532"}},
		{"start_date with dashes", &FundHoldingParams{TSCode: "001753.OF", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &FundHoldingParams{TSCode: "001753.OF", StartDate: "20180532"}},
		{"end_date with dashes", &FundHoldingParams{TSCode: "001753.OF", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &FundHoldingParams{TSCode: "001753.OF", EndDate: "20180532"}},
		{"unknown field", &FundHoldingParams{TSCode: "001753.OF", Fields: []string{FundHoldingFieldTSCode, "gross_margin"}}},
		{"empty field", &FundHoldingParams{TSCode: "001753.OF", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.Holding(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundHoldingInvalidRequestOption(t *testing.T) {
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

	params := &FundHoldingParams{
		TSCode: "001753.OF",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.Holding(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundHoldingDoesNotPaginate(t *testing.T) {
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

	if _, err := api.Holding(context.Background(), &FundHoldingParams{
		TSCode: "001753.OF",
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

func TestFundHoldingDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","mkv"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.Holding(context.Background(), &FundHoldingParams{
		TSCode: "001753.OF",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundHoldingParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundHoldingParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundHoldingParams{
				TSCode:    "001753.OF",
				Symbol:    "600000.SH",
				AnnDate:   "20180823",
				Period:    "20180630",
				StartDate: "20180101",
				EndDate:   "20180630",
			},
			want: `{"ts_code":"001753.OF","symbol":"600000.SH","ann_date":"20180823","period":"20180630","start_date":"20180101","end_date":"20180630"}`,
		},
		{
			name:   "no parameter",
			params: FundHoldingParams{},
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
