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

func TestStockConceptMemberKPL(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","con_name","con_code","trade_date"],"items":[["801862.KP","高股息精选","贵州茅台","600519.SH","20240927"],["801856.KP","破净股概念","万科A","000002.SZ","20240927"]]}}`))
	})

	items, err := api.ConceptMemberKPL(context.Background(), &StockConceptMemberKPLParams{
		TradeDate: "20240927",
		Fields: []string{
			StockConceptMemberKPLFieldTSCode,
			StockConceptMemberKPLFieldName,
			StockConceptMemberKPLFieldConName,
			StockConceptMemberKPLFieldConCode,
			StockConceptMemberKPLFieldTradeDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "kpl_concept_cons" {
		t.Fatalf("expected api_name %q, got %v", "kpl_concept_cons", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,con_name,con_code,trade_date" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,con_name,con_code,trade_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20240927" {
		t.Fatalf("expected trade_date %q, got %v", "20240927", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "801862.KP" {
		t.Errorf("expected ts_code %q, got %q", "801862.KP", first.TSCode)
	}
	if first.Name != "高股息精选" {
		t.Errorf("expected name %q, got %q", "高股息精选", first.Name)
	}
	if first.ConName != "贵州茅台" {
		t.Errorf("expected con_name %q, got %q", "贵州茅台", first.ConName)
	}
	if first.ConCode != "600519.SH" {
		t.Errorf("expected con_code %q, got %q", "600519.SH", first.ConCode)
	}
	if first.TradeDate != "20240927" {
		t.Errorf("expected trade_date %q, got %q", "20240927", first.TradeDate)
	}

	second := items[1]
	if second.TSCode != "801856.KP" {
		t.Errorf("expected ts_code %q, got %q", "801856.KP", second.TSCode)
	}
	if second.Name != "破净股概念" {
		t.Errorf("expected name %q, got %q", "破净股概念", second.Name)
	}
	if second.ConName != "万科A" {
		t.Errorf("expected con_name %q, got %q", "万科A", second.ConName)
	}
	if second.ConCode != "000002.SZ" {
		t.Errorf("expected con_code %q, got %q", "000002.SZ", second.ConCode)
	}
	if second.TradeDate != "20240927" {
		t.Errorf("expected trade_date %q, got %q", "20240927", second.TradeDate)
	}
}

func TestStockConceptMemberKPLAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","con_name","con_code","trade_date","desc","hot_num"],"items":[["ts_code","name","con_name","con_code","trade_date","desc",7]]}}`))
	})

	items, err := api.ConceptMemberKPL(context.Background(), &StockConceptMemberKPLParams{
		TradeDate: "20240927",
		Fields:    StockConceptMemberKPLFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,con_name,con_code,trade_date,desc,hot_num"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockConceptMemberKPLItem{
		TSCode:    "ts_code",
		Name:      "name",
		ConName:   "con_name",
		ConCode:   "con_code",
		TradeDate: "trade_date",
		Desc:      "desc",
		HotNum:    7,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockConceptMemberKPLAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ConceptMemberKPL(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockConceptMemberKPLWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ConceptMemberKPL(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockConceptMemberKPLAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ConceptMemberKPL(context.Background(), &StockConceptMemberKPLParams{
		TradeDate: "20240927",
		TSCode:    "801862.KP",
		ConCode:   "600000.SH",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20240927",
		"ts_code":    "801862.KP",
		"con_code":   "600000.SH",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockConceptMemberKPLInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockConceptMemberKPLParams
	}{
		{"trade_date with dashes", &StockConceptMemberKPLParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockConceptMemberKPLParams{TradeDate: "20180532"}},
		{"con_code without suffix", &StockConceptMemberKPLParams{TradeDate: "20240927", ConCode: "600000"}},
		{"con_code with an unknown suffix", &StockConceptMemberKPLParams{TradeDate: "20240927", ConCode: "600000.HK"}},
		{"con_code with a space", &StockConceptMemberKPLParams{TradeDate: "20240927", ConCode: "600000.SH, 600036.SH"}},
		{"unknown field", &StockConceptMemberKPLParams{TradeDate: "20240927", Fields: []string{StockConceptMemberKPLFieldTSCode, "gross_margin"}}},
		{"empty field", &StockConceptMemberKPLParams{TradeDate: "20240927", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConceptMemberKPL(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockConceptMemberKPLInvalidRequestOption(t *testing.T) {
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

	params := &StockConceptMemberKPLParams{
		TradeDate: "20240927",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConceptMemberKPL(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockConceptMemberKPLDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ConceptMemberKPL(context.Background(), &StockConceptMemberKPLParams{
		TradeDate: "20240927",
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

func TestStockConceptMemberKPLDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","hot_num"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ConceptMemberKPL(context.Background(), &StockConceptMemberKPLParams{
		TradeDate: "20240927",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockConceptMemberKPLParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockConceptMemberKPLParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockConceptMemberKPLParams{
				TradeDate: "20240927",
				TSCode:    "801862.KP",
				ConCode:   "600000.SH",
			},
			want: `{"trade_date":"20240927","ts_code":"801862.KP","con_code":"600000.SH"}`,
		},
		{
			name:   "no parameter",
			params: StockConceptMemberKPLParams{},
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
