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

func TestFundBenchmarkIndex(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","symbol","name","fullname","bmk_level","bmk_type","bmk_src","idx_type"],"items":[["000001.SH","000001","上证指数","上证综合指数","一类库","宽基","中证指数","综合类指数"],["000002.SH","000002","A股指数","上证A股指数","二类库","宽基","中证指数","规模类指数"]]}}`))
	})

	items, err := api.BenchmarkIndex(context.Background(), &FundBenchmarkIndexParams{
		TSCode: "000001.SH",
		Fields: []string{
			FundBenchmarkIndexFieldTSCode,
			FundBenchmarkIndexFieldSymbol,
			FundBenchmarkIndexFieldName,
			FundBenchmarkIndexFieldFullname,
			FundBenchmarkIndexFieldBmkLevel,
			FundBenchmarkIndexFieldBmkType,
			FundBenchmarkIndexFieldBmkSrc,
			FundBenchmarkIndexFieldIdxType,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "mkt_idx_bmk" {
		t.Fatalf("expected api_name %q, got %v", "mkt_idx_bmk", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,symbol,name,fullname,bmk_level,bmk_type,bmk_src,idx_type" {
		t.Fatalf("expected fields %q, got %v", "ts_code,symbol,name,fullname,bmk_level,bmk_type,bmk_src,idx_type", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "000001.SH" {
		t.Fatalf("expected ts_code %q, got %v", "000001.SH", got)
	}

	if _, ok := params["bmk_type"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "000001.SH" {
		t.Errorf("expected ts_code %q, got %q", "000001.SH", first.TSCode)
	}
	if first.Symbol != "000001" {
		t.Errorf("expected symbol %q, got %q", "000001", first.Symbol)
	}
	if first.Name != "上证指数" {
		t.Errorf("expected name %q, got %q", "上证指数", first.Name)
	}
	if first.Fullname != "上证综合指数" {
		t.Errorf("expected fullname %q, got %q", "上证综合指数", first.Fullname)
	}
	if first.BmkLevel != "一类库" {
		t.Errorf("expected bmk_level %q, got %q", "一类库", first.BmkLevel)
	}
	if first.BmkType != "宽基" {
		t.Errorf("expected bmk_type %q, got %q", "宽基", first.BmkType)
	}
	if first.BmkSrc != "中证指数" {
		t.Errorf("expected bmk_src %q, got %q", "中证指数", first.BmkSrc)
	}
	if first.IdxType != "综合类指数" {
		t.Errorf("expected idx_type %q, got %q", "综合类指数", first.IdxType)
	}

	second := items[1]
	if second.TSCode != "000002.SH" {
		t.Errorf("expected ts_code %q, got %q", "000002.SH", second.TSCode)
	}
	if second.Symbol != "000002" {
		t.Errorf("expected symbol %q, got %q", "000002", second.Symbol)
	}
	if second.Name != "A股指数" {
		t.Errorf("expected name %q, got %q", "A股指数", second.Name)
	}
	if second.Fullname != "上证A股指数" {
		t.Errorf("expected fullname %q, got %q", "上证A股指数", second.Fullname)
	}
	if second.BmkLevel != "二类库" {
		t.Errorf("expected bmk_level %q, got %q", "二类库", second.BmkLevel)
	}
	if second.BmkType != "宽基" {
		t.Errorf("expected bmk_type %q, got %q", "宽基", second.BmkType)
	}
	if second.BmkSrc != "中证指数" {
		t.Errorf("expected bmk_src %q, got %q", "中证指数", second.BmkSrc)
	}
	if second.IdxType != "规模类指数" {
		t.Errorf("expected idx_type %q, got %q", "规模类指数", second.IdxType)
	}
}

func TestFundBenchmarkIndexAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","symbol","name","fullname","bmk_level","bmk_type","bmk_src","idx_type"],"items":[["ts_code","symbol","name","fullname","bmk_level","bmk_type","bmk_src","idx_type"]]}}`))
	})

	items, err := api.BenchmarkIndex(context.Background(), &FundBenchmarkIndexParams{
		TSCode: "000001.SH",
		Fields: FundBenchmarkIndexFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,symbol,name,fullname,bmk_level,bmk_type,bmk_src,idx_type"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundBenchmarkIndexItem{
		TSCode:   "ts_code",
		Symbol:   "symbol",
		Name:     "name",
		Fullname: "fullname",
		BmkLevel: "bmk_level",
		BmkType:  "bmk_type",
		BmkSrc:   "bmk_src",
		IdxType:  "idx_type",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundBenchmarkIndexAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.BenchmarkIndex(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundBenchmarkIndexWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.BenchmarkIndex(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundBenchmarkIndexAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.BenchmarkIndex(context.Background(), &FundBenchmarkIndexParams{
		TSCode:   "000001.SH",
		BmkType:  "宽基",
		BmkLevel: FundBenchmarkIndexBmkLevelFirst,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":   "000001.SH",
		"bmk_type":  "宽基",
		"bmk_level": "一类库",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundBenchmarkIndexInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundBenchmarkIndexParams
	}{
		{"unknown bmk_level", &FundBenchmarkIndexParams{TSCode: "000001.SH", BmkLevel: "三类库"}},
		{"unknown field", &FundBenchmarkIndexParams{TSCode: "000001.SH", Fields: []string{FundBenchmarkIndexFieldTSCode, "gross_margin"}}},
		{"empty field", &FundBenchmarkIndexParams{TSCode: "000001.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.BenchmarkIndex(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundBenchmarkIndexInvalidRequestOption(t *testing.T) {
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

	params := &FundBenchmarkIndexParams{
		TSCode: "000001.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.BenchmarkIndex(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundBenchmarkIndexDoesNotPaginate(t *testing.T) {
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

	if _, err := api.BenchmarkIndex(context.Background(), &FundBenchmarkIndexParams{
		TSCode: "000001.SH",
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

func TestFundBenchmarkIndexDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","symbol"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.BenchmarkIndex(context.Background(), &FundBenchmarkIndexParams{
		TSCode: "000001.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundBenchmarkIndexParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundBenchmarkIndexParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundBenchmarkIndexParams{
				TSCode:   "000001.SH",
				BmkType:  "宽基",
				BmkLevel: FundBenchmarkIndexBmkLevelFirst,
			},
			want: `{"ts_code":"000001.SH","bmk_type":"宽基","bmk_level":"一类库"}`,
		},
		{
			name:   "no parameter",
			params: FundBenchmarkIndexParams{},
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
