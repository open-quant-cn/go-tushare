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

func TestStockCompany(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","com_name","exchange"],"items":[["000002.SZ","万科企业股份有限公司","SZSE"],["000006.SZ","深圳市振业(集团)股份有限公司","SZSE"]]}}`))
	})

	items, err := api.StockCompany(context.Background(), &StockCompanyParams{
		Exchange: ExchangeSZSE,
		Fields: []string{
			StockCompanyFieldTSCode,
			StockCompanyFieldComName,
			StockCompanyFieldExchange,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stock_company" {
		t.Fatalf("expected api_name %q, got %v", "stock_company", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,com_name,exchange" {
		t.Fatalf("expected fields %q, got %v", "ts_code,com_name,exchange", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["exchange"]; got != "SZSE" {
		t.Fatalf("expected exchange %q, got %v", "SZSE", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "000002.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000002.SZ", first.TSCode)
	}
	if first.ComName != "万科企业股份有限公司" {
		t.Errorf("expected com_name %q, got %q", "万科企业股份有限公司", first.ComName)
	}
	if first.Exchange != ExchangeSZSE {
		t.Errorf("expected exchange %q, got %q", ExchangeSZSE, first.Exchange)
	}

	if items[1].TSCode != "000006.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000006.SZ", items[1].TSCode)
	}
}

func TestStockCompanyAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","com_name","com_id","exchange","chairman","manager","secretary","reg_capital","setup_date","province","city","introduction","website","email","office","employees","main_business","business_scope"],"items":[["600000.SH","上海浦东发展银行股份有限公司","91310000132207895X","SSE","张三","李四","王五",2935208.75,"19921019","上海","上海市",null,"http://www.spdb.com.cn","ir@example.com",null,59800,null,null]]}}`))
	})

	items, err := api.StockCompany(context.Background(), &StockCompanyParams{
		Fields: stockCompanyFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,com_name,com_id,exchange,chairman,manager,secretary,reg_capital,setup_date,province,city,introduction,website,email,office,employees,main_business,business_scope"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.ComName != "上海浦东发展银行股份有限公司" {
		t.Errorf("expected com_name %q, got %q", "上海浦东发展银行股份有限公司", first.ComName)
	}
	if first.ComID != "91310000132207895X" {
		t.Errorf("expected com_id %q, got %q", "91310000132207895X", first.ComID)
	}
	if first.Exchange != ExchangeSSE {
		t.Errorf("expected exchange %q, got %q", ExchangeSSE, first.Exchange)
	}
	if first.Chairman != "张三" {
		t.Errorf("expected chairman %q, got %q", "张三", first.Chairman)
	}
	if first.Manager != "李四" {
		t.Errorf("expected manager %q, got %q", "李四", first.Manager)
	}
	if first.Secretary != "王五" {
		t.Errorf("expected secretary %q, got %q", "王五", first.Secretary)
	}
	if first.RegCapital != 2935208.75 {
		t.Errorf("expected reg_capital %v, got %v", 2935208.75, first.RegCapital)
	}
	if first.SetupDate != "19921019" {
		t.Errorf("expected setup_date %q, got %q", "19921019", first.SetupDate)
	}
	if first.Province != "上海" {
		t.Errorf("expected province %q, got %q", "上海", first.Province)
	}
	if first.City != "上海市" {
		t.Errorf("expected city %q, got %q", "上海市", first.City)
	}
	if first.Introduction != "" {
		t.Errorf("expected an empty introduction, got %q", first.Introduction)
	}
	if first.Website != "http://www.spdb.com.cn" {
		t.Errorf("expected website %q, got %q", "http://www.spdb.com.cn", first.Website)
	}
	if first.Email != "ir@example.com" {
		t.Errorf("expected email %q, got %q", "ir@example.com", first.Email)
	}
	if first.Office != "" {
		t.Errorf("expected an empty office, got %q", first.Office)
	}
	if first.Employees != 59800 {
		t.Errorf("expected employees %d, got %d", 59800, first.Employees)
	}
	if first.MainBusiness != "" {
		t.Errorf("expected an empty main_business, got %q", first.MainBusiness)
	}
	if first.BusinessScope != "" {
		t.Errorf("expected an empty business_scope, got %q", first.BusinessScope)
	}
}

func TestStockCompanyAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.StockCompany(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockCompanyWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.StockCompany(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockCompanyAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.StockCompany(context.Background(), &StockCompanyParams{
		TSCode:   "600000.SH,000002.SZ",
		Exchange: ExchangeBSE,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}
	delete(params, "limit")
	delete(params, "offset")

	want := map[string]any{
		"ts_code":  "600000.SH,000002.SZ",
		"exchange": "BSE",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockCompanyInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockCompanyParams
	}{
		{"ts_code without suffix", &StockCompanyParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockCompanyParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockCompanyParams{TSCode: "600000.SH, 000002.SZ"}},
		{"unknown exchange", &StockCompanyParams{Exchange: "HKEX"}},
		{"exchange not supported by stock_company", &StockCompanyParams{Exchange: ExchangeCFFEX}},
		{"unknown field", &StockCompanyParams{Fields: []string{StockCompanyFieldTSCode, "pe"}}},
		{"empty field", &StockCompanyParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.StockCompany(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockCompanyInvalidRequestOption(t *testing.T) {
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
			if _, err := api.StockCompany(context.Background(), nil, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockCompanyPaginates(t *testing.T) {
	var calls atomic.Int32
	var params []map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = append(params, body.Params)

		writeTestPage(t, w, stockCompanyPageSize, calls.Add(1) == 1)
	})

	items, err := api.StockCompany(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*stockCompanyPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockCompanyPageSize, len(items))
	}

	if got := params[0]["limit"]; got != float64(stockCompanyPageSize) {
		t.Errorf("expected limit %d on the first page, got %v", stockCompanyPageSize, got)
	}
	if _, ok := params[0]["offset"]; ok {
		t.Errorf("expected no offset on the first page, got %v", params[0]["offset"])
	}
	if got := params[1]["offset"]; got != float64(stockCompanyPageSize) {
		t.Errorf("expected offset %d on the second page, got %v", stockCompanyPageSize, got)
	}
}

func TestStockCompanyStopsOnShortPage(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockCompanyPageSize-1, true)
	})

	items, err := api.StockCompany(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	if len(items) != stockCompanyPageSize-1 {
		t.Fatalf("expected %d items, got %d", stockCompanyPageSize-1, len(items))
	}
}

func TestStockCompanyMaxPages(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockCompanyPageSize, true)
	})

	items, err := api.StockCompany(context.Background(), nil, &RequestOption{
		RateLimit: &RateLimitConfig{},
		MaxPages:  2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*stockCompanyPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockCompanyPageSize, len(items))
	}
}

func TestStockCompanyDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","employees"],"items":[["600000.SH","many"]]}}`))
	})

	items, err := api.StockCompany(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockCompanyParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockCompanyParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockCompanyParams{
				TSCode:   "600000.SH",
				Exchange: ExchangeSZSE,
				Fields:   []string{StockCompanyFieldTSCode, StockCompanyFieldComName},
			},
			want: `{"ts_code":"600000.SH","exchange":"SZSE"}`,
		},
		{
			name:   "no parameter",
			params: StockCompanyParams{},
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
