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

func TestIndexBasic(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","market","publisher","category","base_date","base_point"],"items":[["801010.SI","农林牧渔","SW","申万","一级行业指数","19991230",1000.0],["801011.SI","林业Ⅱ","SW","申万","二级行业指数","19991230",1000.0]]}}`))
	})

	items, err := api.Basic(context.Background(), &IndexBasicParams{
		Market: IndexBasicMarketSW,
		Fields: []string{
			IndexBasicFieldTSCode,
			IndexBasicFieldName,
			IndexBasicFieldMarket,
			IndexBasicFieldPublisher,
			IndexBasicFieldCategory,
			IndexBasicFieldBaseDate,
			IndexBasicFieldBasePoint,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "index_basic" {
		t.Fatalf("expected api_name %q, got %v", "index_basic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,market,publisher,category,base_date,base_point" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,market,publisher,category,base_date,base_point", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["market"]; got != "SW" {
		t.Fatalf("expected market %q, got %v", "SW", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "801010.SI" {
		t.Errorf("expected ts_code %q, got %q", "801010.SI", first.TSCode)
	}
	if first.Name != "农林牧渔" {
		t.Errorf("expected name %q, got %q", "农林牧渔", first.Name)
	}
	if first.Market != "SW" {
		t.Errorf("expected market %q, got %q", "SW", first.Market)
	}
	if first.Publisher != "申万" {
		t.Errorf("expected publisher %q, got %q", "申万", first.Publisher)
	}
	if first.Category != "一级行业指数" {
		t.Errorf("expected category %q, got %q", "一级行业指数", first.Category)
	}
	if first.BaseDate != "19991230" {
		t.Errorf("expected base_date %q, got %q", "19991230", first.BaseDate)
	}
	if first.BasePoint != 1000.0 {
		t.Errorf("expected base_point %v, got %v", 1000.0, first.BasePoint)
	}

	second := items[1]
	if second.TSCode != "801011.SI" {
		t.Errorf("expected ts_code %q, got %q", "801011.SI", second.TSCode)
	}
	if second.Name != "林业Ⅱ" {
		t.Errorf("expected name %q, got %q", "林业Ⅱ", second.Name)
	}
	if second.Market != "SW" {
		t.Errorf("expected market %q, got %q", "SW", second.Market)
	}
	if second.Publisher != "申万" {
		t.Errorf("expected publisher %q, got %q", "申万", second.Publisher)
	}
	if second.Category != "二级行业指数" {
		t.Errorf("expected category %q, got %q", "二级行业指数", second.Category)
	}
	if second.BaseDate != "19991230" {
		t.Errorf("expected base_date %q, got %q", "19991230", second.BaseDate)
	}
	if second.BasePoint != 1000.0 {
		t.Errorf("expected base_point %v, got %v", 1000.0, second.BasePoint)
	}
}

func TestIndexBasicAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","fullname","market","publisher","index_type","category","base_date","base_point","list_date","weight_rule","desc","exp_date"],"items":[["ts_code","name","fullname","market","publisher","index_type","category","base_date",9.5,"list_date","weight_rule","desc","exp_date"]]}}`))
	})

	items, err := api.Basic(context.Background(), &IndexBasicParams{
		Market: IndexBasicMarketSW,
		Fields: IndexBasicFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,fullname,market,publisher,index_type,category,base_date,base_point,list_date,weight_rule,desc,exp_date"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &IndexBasicItem{
		TSCode:     "ts_code",
		Name:       "name",
		Fullname:   "fullname",
		Market:     "market",
		Publisher:  "publisher",
		IndexType:  "index_type",
		Category:   "category",
		BaseDate:   "base_date",
		BasePoint:  9.5,
		ListDate:   "list_date",
		WeightRule: "weight_rule",
		Desc:       "desc",
		ExpDate:    "exp_date",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestIndexBasicAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.Basic(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexBasicWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.Basic(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexBasicAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.Basic(context.Background(), &IndexBasicParams{
		TSCode:    "000300.SH",
		Symbol:    "000300",
		Name:      "沪深300",
		Market:    IndexBasicMarketSW,
		Publisher: "中证指数",
		Category:  "规模指数",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":   "000300.SH",
		"symbol":    "000300",
		"name":      "沪深300",
		"market":    "SW",
		"publisher": "中证指数",
		"category":  "规模指数",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexBasicInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexBasicParams
	}{
		{"unknown market", &IndexBasicParams{Market: "HKEX"}},
		{"unknown field", &IndexBasicParams{Market: IndexBasicMarketSW, Fields: []string{IndexBasicFieldTSCode, "gross_margin"}}},
		{"empty field", &IndexBasicParams{Market: IndexBasicMarketSW, Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.Basic(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexBasicInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &IndexBasicParams{
		Market: IndexBasicMarketSW,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.Basic(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexBasicDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.Basic(context.Background(), &IndexBasicParams{
		Market: IndexBasicMarketSW,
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

func TestIndexBasicDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","base_point"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.Basic(context.Background(), &IndexBasicParams{
		Market: IndexBasicMarketSW,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexBasicParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexBasicParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexBasicParams{
				TSCode:    "000300.SH",
				Symbol:    "000300",
				Name:      "沪深300",
				Market:    IndexBasicMarketSW,
				Publisher: "中证指数",
				Category:  "规模指数",
			},
			want: `{"ts_code":"000300.SH","symbol":"000300","name":"沪深300","market":"SW","publisher":"中证指数","category":"规模指数"}`,
		},
		{
			name:   "no parameter",
			params: IndexBasicParams{},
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
