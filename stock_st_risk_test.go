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

func TestStockSTRisk(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","pub_date","imp_date"],"items":[["300125.SZ","*ST聆达","20260127","20260128"],["300125.SZ","*ST聆达","20251119","20251119"]]}}`))
	})

	items, err := api.STRisk(context.Background(), &StockSTRiskParams{
		TSCode: "300125.SZ",
		Fields: []string{
			StockSTRiskFieldTSCode,
			StockSTRiskFieldName,
			StockSTRiskFieldPubDate,
			StockSTRiskFieldImpDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "st" {
		t.Fatalf("expected api_name %q, got %v", "st", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,pub_date,imp_date" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,pub_date,imp_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "300125.SZ" {
		t.Fatalf("expected ts_code %q, got %v", "300125.SZ", got)
	}

	if _, ok := params["pub_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "300125.SZ" {
		t.Errorf("expected ts_code %q, got %q", "300125.SZ", first.TSCode)
	}
	if first.Name != "*ST聆达" {
		t.Errorf("expected name %q, got %q", "*ST聆达", first.Name)
	}
	if first.PubDate != "20260127" {
		t.Errorf("expected pub_date %q, got %q", "20260127", first.PubDate)
	}
	if first.ImpDate != "20260128" {
		t.Errorf("expected imp_date %q, got %q", "20260128", first.ImpDate)
	}

	second := items[1]
	if second.PubDate != "20251119" {
		t.Errorf("expected pub_date %q, got %q", "20251119", second.PubDate)
	}
	if second.ImpDate != "20251119" {
		t.Errorf("expected imp_date %q, got %q", "20251119", second.ImpDate)
	}
}

func TestStockSTRiskAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","pub_date","imp_date","st_type","st_reason","st_explain"],"items":[["300125.SZ","*ST聆达","20260127","20260128","撤销叠加*ST","重整完成或和解协议执行完成或案件结束","公司重整计划已经执行完毕,符合申请撤销因重整而实施的退市风险警示的条件。"],["300125.SZ","ST聆达","20240427","20240430","ST","公司最近一年被出具无法表示意见或者否定意见的内部控制审计报告","根据《深圳证券交易所创业板股票上市规则》第9.7条等相关规定,公司股票将于2024年4月30日实施其他风险警示。"]]}}`))
	})

	items, err := api.STRisk(context.Background(), &StockSTRiskParams{
		TSCode: "300125.SZ",
		Fields: stockSTRiskFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,pub_date,imp_date,st_type,st_reason,st_explain"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	want := &StockSTRiskItem{
		TSCode:    "300125.SZ",
		Name:      "*ST聆达",
		PubDate:   "20260127",
		ImpDate:   "20260128",
		STType:    "撤销叠加*ST",
		STReason:  "重整完成或和解协议执行完成或案件结束",
		STExplain: "公司重整计划已经执行完毕,符合申请撤销因重整而实施的退市风险警示的条件。",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}

	if items[1].STType != "ST" {
		t.Errorf("expected st_type %q, got %q", "ST", items[1].STType)
	}
}

func TestStockSTRiskAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.STRisk(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSTRiskWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.STRisk(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSTRiskAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.STRisk(context.Background(), &StockSTRiskParams{
		TSCode:  "300125.SZ",
		PubDate: "20260127",
		ImpDate: "20260128",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":  "300125.SZ",
		"pub_date": "20260127",
		"imp_date": "20260128",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSTRiskInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSTRiskParams
	}{
		{"ts_code without suffix", &StockSTRiskParams{TSCode: "300125"}},
		{"ts_code with an unknown suffix", &StockSTRiskParams{TSCode: "300125.HK"}},
		{"ts_code with a space", &StockSTRiskParams{TSCode: "300125.SZ, 600381.SH"}},
		{"pub_date with dashes", &StockSTRiskParams{PubDate: "2026-01-27"}},
		{"pub_date out of the calendar", &StockSTRiskParams{PubDate: "20260132"}},
		{"imp_date with dashes", &StockSTRiskParams{ImpDate: "2026-01-28"}},
		{"imp_date out of the calendar", &StockSTRiskParams{ImpDate: "20260132"}},
		{"unknown field", &StockSTRiskParams{Fields: []string{StockSTRiskFieldName, "industry"}}},
		{"empty field", &StockSTRiskParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.STRisk(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSTRiskInvalidRequestOption(t *testing.T) {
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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.STRisk(context.Background(), nil, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSTRiskDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["300125.SZ"]],"has_more":true}}`))
	})

	if _, err := api.STRisk(context.Background(), &StockSTRiskParams{TSCode: "300125.SZ"}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockSTRiskDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","pub_date"],"items":[["300125.SZ",20260127]]}}`))
	})

	items, err := api.STRisk(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSTRiskParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSTRiskParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSTRiskParams{
				TSCode:  "300125.SZ",
				PubDate: "20260127",
				ImpDate: "20260128",
				Fields:  []string{StockSTRiskFieldSTType, StockSTRiskFieldSTReason},
			},
			want: `{"ts_code":"300125.SZ","pub_date":"20260127","imp_date":"20260128"}`,
		},
		{
			name:   "no parameter",
			params: StockSTRiskParams{},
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
