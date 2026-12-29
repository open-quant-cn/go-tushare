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

func TestFundETFBasic(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","extname","index_code","index_name","exchange","etf_type"],"items":[["159526.SZ","沪深300ETF","000300.SH","沪深300指数","SZ","境内"],["510330.SH","沪深300ETF华夏","000300.SH","沪深300指数","SH","境内"]]}}`))
	})

	items, err := api.ETFBasic(context.Background(), &FundETFBasicParams{
		ListStatus: FundETFBasicListStatusListed,
		Exchange:   FundETFBasicExchangeSZ,
		Fields: []string{
			FundETFBasicFieldTSCode,
			FundETFBasicFieldExtname,
			FundETFBasicFieldIndexCode,
			FundETFBasicFieldIndexName,
			FundETFBasicFieldExchange,
			FundETFBasicFieldEtfType,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "etf_basic" {
		t.Fatalf("expected api_name %q, got %v", "etf_basic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,extname,index_code,index_name,exchange,etf_type" {
		t.Fatalf("expected fields %q, got %v", "ts_code,extname,index_code,index_name,exchange,etf_type", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["list_status"]; got != "L" {
		t.Fatalf("expected list_status %q, got %v", "L", got)
	}

	if got := params["exchange"]; got != "SZ" {
		t.Fatalf("expected exchange %q, got %v", "SZ", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "159526.SZ" {
		t.Errorf("expected ts_code %q, got %q", "159526.SZ", first.TSCode)
	}
	if first.Extname != "沪深300ETF" {
		t.Errorf("expected extname %q, got %q", "沪深300ETF", first.Extname)
	}
	if first.IndexCode != "000300.SH" {
		t.Errorf("expected index_code %q, got %q", "000300.SH", first.IndexCode)
	}
	if first.IndexName != "沪深300指数" {
		t.Errorf("expected index_name %q, got %q", "沪深300指数", first.IndexName)
	}
	if first.Exchange != "SZ" {
		t.Errorf("expected exchange %q, got %q", "SZ", first.Exchange)
	}
	if first.EtfType != "境内" {
		t.Errorf("expected etf_type %q, got %q", "境内", first.EtfType)
	}

	second := items[1]
	if second.TSCode != "510330.SH" {
		t.Errorf("expected ts_code %q, got %q", "510330.SH", second.TSCode)
	}
	if second.Extname != "沪深300ETF华夏" {
		t.Errorf("expected extname %q, got %q", "沪深300ETF华夏", second.Extname)
	}
	if second.IndexCode != "000300.SH" {
		t.Errorf("expected index_code %q, got %q", "000300.SH", second.IndexCode)
	}
	if second.IndexName != "沪深300指数" {
		t.Errorf("expected index_name %q, got %q", "沪深300指数", second.IndexName)
	}
	if second.Exchange != "SH" {
		t.Errorf("expected exchange %q, got %q", "SH", second.Exchange)
	}
	if second.EtfType != "境内" {
		t.Errorf("expected etf_type %q, got %q", "境内", second.EtfType)
	}
}

func TestFundETFBasicAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","csname","extname","cname","index_code","index_name","setup_date","list_date","list_status","exchange","mgr_name","custod_name","mgt_fee","etf_type","etflof"],"items":[["ts_code","csname","extname","cname","index_code","index_name","setup_date","list_date","list_status","exchange","mgr_name","custod_name",13.5,"etf_type","etflof"]]}}`))
	})

	items, err := api.ETFBasic(context.Background(), &FundETFBasicParams{
		ListStatus: FundETFBasicListStatusListed,
		Exchange:   FundETFBasicExchangeSZ,
		Fields:     fundETFBasicFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,csname,extname,cname,index_code,index_name,setup_date,list_date,list_status,exchange,mgr_name,custod_name,mgt_fee,etf_type,etflof"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundETFBasicItem{
		TSCode:     "ts_code",
		Csname:     "csname",
		Extname:    "extname",
		Cname:      "cname",
		IndexCode:  "index_code",
		IndexName:  "index_name",
		SetupDate:  "setup_date",
		ListDate:   "list_date",
		ListStatus: "list_status",
		Exchange:   "exchange",
		MgrName:    "mgr_name",
		CustodName: "custod_name",
		MgtFee:     13.5,
		EtfType:    "etf_type",
		Etflof:     "etflof",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundETFBasicAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ETFBasic(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundETFBasicWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ETFBasic(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundETFBasicAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ETFBasic(context.Background(), &FundETFBasicParams{
		TSCode:     "159526.SZ",
		IndexCode:  "000300.SH",
		ListDate:   "20250102",
		ListStatus: FundETFBasicListStatusListed,
		Exchange:   FundETFBasicExchangeSZ,
		Mgr:        "嘉实基金",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":     "159526.SZ",
		"index_code":  "000300.SH",
		"list_date":   "20250102",
		"list_status": "L",
		"exchange":    "SZ",
		"mgr":         "嘉实基金",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundETFBasicInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundETFBasicParams
	}{
		{"ts_code without suffix", &FundETFBasicParams{ListStatus: FundETFBasicListStatusListed, Exchange: FundETFBasicExchangeSZ, TSCode: "600000"}},
		{"ts_code with an unknown suffix", &FundETFBasicParams{ListStatus: FundETFBasicListStatusListed, Exchange: FundETFBasicExchangeSZ, TSCode: "600000.HK"}},
		{"ts_code with a space", &FundETFBasicParams{ListStatus: FundETFBasicListStatusListed, Exchange: FundETFBasicExchangeSZ, TSCode: "600000.SH, 600036.SH"}},
		{"list_date with dashes", &FundETFBasicParams{ListStatus: FundETFBasicListStatusListed, Exchange: FundETFBasicExchangeSZ, ListDate: "2018-05-02"}},
		{"list_date out of the calendar", &FundETFBasicParams{ListStatus: FundETFBasicListStatusListed, Exchange: FundETFBasicExchangeSZ, ListDate: "20180532"}},
		{"unknown list_status", &FundETFBasicParams{Exchange: FundETFBasicExchangeSZ, ListStatus: "X"}},
		{"unknown exchange", &FundETFBasicParams{ListStatus: FundETFBasicListStatusListed, Exchange: "SSE"}},
		{"unknown field", &FundETFBasicParams{ListStatus: FundETFBasicListStatusListed, Exchange: FundETFBasicExchangeSZ, Fields: []string{FundETFBasicFieldTSCode, "gross_margin"}}},
		{"empty field", &FundETFBasicParams{ListStatus: FundETFBasicListStatusListed, Exchange: FundETFBasicExchangeSZ, Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFBasic(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFBasicInvalidRequestOption(t *testing.T) {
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

	params := &FundETFBasicParams{
		ListStatus: FundETFBasicListStatusListed,
		Exchange:   FundETFBasicExchangeSZ,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFBasic(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFBasicDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ETFBasic(context.Background(), &FundETFBasicParams{
		ListStatus: FundETFBasicListStatusListed,
		Exchange:   FundETFBasicExchangeSZ,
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

func TestFundETFBasicDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","mgt_fee"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ETFBasic(context.Background(), &FundETFBasicParams{
		ListStatus: FundETFBasicListStatusListed,
		Exchange:   FundETFBasicExchangeSZ,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundETFBasicParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundETFBasicParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundETFBasicParams{
				TSCode:     "159526.SZ",
				IndexCode:  "000300.SH",
				ListDate:   "20250102",
				ListStatus: FundETFBasicListStatusListed,
				Exchange:   FundETFBasicExchangeSZ,
				Mgr:        "嘉实基金",
			},
			want: `{"ts_code":"159526.SZ","index_code":"000300.SH","list_date":"20250102","list_status":"L","exchange":"SZ","mgr":"嘉实基金"}`,
		},
		{
			name:   "no parameter",
			params: FundETFBasicParams{},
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
