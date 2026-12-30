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

func TestStockFinancialMainBusiness(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","end_date","bz_item","bz_code","bz_sales"],"items":[["600000.SH","20180331","银行业务","P",1218.75],["600000.SH","20180630","零售业务","D",1234.56]]}}`))
	})

	items, err := api.FinancialMainBusiness(context.Background(), &StockFinancialMainBusinessParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockFinancialMainBusinessFieldTSCode,
			StockFinancialMainBusinessFieldEndDate,
			StockFinancialMainBusinessFieldBzItem,
			StockFinancialMainBusinessFieldBzCode,
			StockFinancialMainBusinessFieldBzSales,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fina_mainbz" {
		t.Fatalf("expected api_name %q, got %v", "fina_mainbz", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,end_date,bz_item,bz_code,bz_sales" {
		t.Fatalf("expected fields %q, got %v", "ts_code,end_date,bz_item,bz_code,bz_sales", got)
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
	if first.EndDate != "20180331" {
		t.Errorf("expected end_date %q, got %q", "20180331", first.EndDate)
	}
	if first.BzItem != "银行业务" {
		t.Errorf("expected bz_item %q, got %q", "银行业务", first.BzItem)
	}
	if first.BzCode != "P" {
		t.Errorf("expected bz_code %q, got %q", "P", first.BzCode)
	}
	if first.BzSales != 1218.75 {
		t.Errorf("expected bz_sales %v, got %v", 1218.75, first.BzSales)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.EndDate != "20180630" {
		t.Errorf("expected end_date %q, got %q", "20180630", second.EndDate)
	}
	if second.BzItem != "零售业务" {
		t.Errorf("expected bz_item %q, got %q", "零售业务", second.BzItem)
	}
	if second.BzCode != "D" {
		t.Errorf("expected bz_code %q, got %q", "D", second.BzCode)
	}
	if second.BzSales != 1234.56 {
		t.Errorf("expected bz_sales %v, got %v", 1234.56, second.BzSales)
	}
}

func TestStockFinancialMainBusinessAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","end_date","bz_item","bz_code","bz_sales","bz_profit","bz_cost","curr_type","update_flag"],"items":[["ts_code","end_date","bz_item","bz_code",5.5,6.5,7.5,"curr_type","update_flag"]]}}`))
	})

	items, err := api.FinancialMainBusiness(context.Background(), &StockFinancialMainBusinessParams{
		TSCode: "600000.SH",
		Fields: StockFinancialMainBusinessFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,end_date,bz_item,bz_code,bz_sales,bz_profit,bz_cost,curr_type,update_flag"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockFinancialMainBusinessItem{
		TSCode:     "ts_code",
		EndDate:    "end_date",
		BzItem:     "bz_item",
		BzCode:     "bz_code",
		BzSales:    5.5,
		BzProfit:   6.5,
		BzCost:     7.5,
		CurrType:   "curr_type",
		UpdateFlag: "update_flag",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockFinancialMainBusinessAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FinancialMainBusiness(context.Background(), &StockFinancialMainBusinessParams{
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

func TestStockFinancialMainBusinessWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FinancialMainBusiness(context.Background(), &StockFinancialMainBusinessParams{
		TSCode: "600000.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockFinancialMainBusinessAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.FinancialMainBusiness(context.Background(), &StockFinancialMainBusinessParams{
		TSCode:    "600000.SH",
		Period:    "20180331",
		Type:      StockFinancialMainBusinessTypeProduct,
		StartDate: "20170101",
		EndDate:   "20180730",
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
		"type":       "P",
		"start_date": "20170101",
		"end_date":   "20180730",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockFinancialMainBusinessInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockFinancialMainBusinessParams
	}{
		{"no parameter", nil},
		{"missing ts_code", &StockFinancialMainBusinessParams{}},
		{"ts_code without suffix", &StockFinancialMainBusinessParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockFinancialMainBusinessParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockFinancialMainBusinessParams{TSCode: "600000.SH, 600036.SH"}},
		{"period with dashes", &StockFinancialMainBusinessParams{TSCode: "600000.SH", Period: "2018-05-02"}},
		{"period out of the calendar", &StockFinancialMainBusinessParams{TSCode: "600000.SH", Period: "20180532"}},
		{"unknown type", &StockFinancialMainBusinessParams{TSCode: "600000.SH", Type: "p"}},
		{"start_date with dashes", &StockFinancialMainBusinessParams{TSCode: "600000.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockFinancialMainBusinessParams{TSCode: "600000.SH", StartDate: "20180532"}},
		{"end_date with dashes", &StockFinancialMainBusinessParams{TSCode: "600000.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockFinancialMainBusinessParams{TSCode: "600000.SH", EndDate: "20180532"}},
		{"unknown field", &StockFinancialMainBusinessParams{TSCode: "600000.SH", Fields: []string{StockFinancialMainBusinessFieldTSCode, "gross_margin"}}},
		{"empty field", &StockFinancialMainBusinessParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FinancialMainBusiness(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockFinancialMainBusinessInvalidRequestOption(t *testing.T) {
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

	params := &StockFinancialMainBusinessParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FinancialMainBusiness(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockFinancialMainBusinessDoesNotPaginate(t *testing.T) {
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

	if _, err := api.FinancialMainBusiness(context.Background(), &StockFinancialMainBusinessParams{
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

func TestStockFinancialMainBusinessDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","bz_sales"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.FinancialMainBusiness(context.Background(), &StockFinancialMainBusinessParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockFinancialMainBusinessParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockFinancialMainBusinessParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockFinancialMainBusinessParams{
				TSCode:    "600000.SH",
				Period:    "20180331",
				Type:      StockFinancialMainBusinessTypeProduct,
				StartDate: "20170101",
				EndDate:   "20180730",
			},
			want: `{"ts_code":"600000.SH","period":"20180331","type":"P","start_date":"20170101","end_date":"20180730"}`,
		},
		{
			name:   "no parameter",
			params: StockFinancialMainBusinessParams{},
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
