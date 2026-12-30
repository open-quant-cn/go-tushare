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

func TestHKStockBasic(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","fullname","market","list_status","trade_unit","isin","curr_type"],"items":[["00001.HK","长和","长江和记实业有限公司","主板","L",500.0,"KYG217651051","HKD"],["00002.HK","中电控股","中华电力有限公司","主板","L",500.0,"HK0002007356","HKD"]]}}`))
	})

	items, err := api.HKStockBasic(context.Background(), &HKStockBasicParams{
		TSCode: "00001.HK",
		Fields: []string{
			HKStockBasicFieldTSCode,
			HKStockBasicFieldName,
			HKStockBasicFieldFullname,
			HKStockBasicFieldMarket,
			HKStockBasicFieldListStatus,
			HKStockBasicFieldTradeUnit,
			HKStockBasicFieldIsin,
			HKStockBasicFieldCurrType,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "hk_basic" {
		t.Fatalf("expected api_name %q, got %v", "hk_basic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,fullname,market,list_status,trade_unit,isin,curr_type" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,fullname,market,list_status,trade_unit,isin,curr_type", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "00001.HK" {
		t.Fatalf("expected ts_code %q, got %v", "00001.HK", got)
	}

	if _, ok := params["list_status"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "00001.HK" {
		t.Errorf("expected ts_code %q, got %q", "00001.HK", first.TSCode)
	}
	if first.Name != "长和" {
		t.Errorf("expected name %q, got %q", "长和", first.Name)
	}
	if first.Fullname != "长江和记实业有限公司" {
		t.Errorf("expected fullname %q, got %q", "长江和记实业有限公司", first.Fullname)
	}
	if first.Market != "主板" {
		t.Errorf("expected market %q, got %q", "主板", first.Market)
	}
	if first.ListStatus != "L" {
		t.Errorf("expected list_status %q, got %q", "L", first.ListStatus)
	}
	if first.TradeUnit != 500.0 {
		t.Errorf("expected trade_unit %v, got %v", 500.0, first.TradeUnit)
	}
	if first.Isin != "KYG217651051" {
		t.Errorf("expected isin %q, got %q", "KYG217651051", first.Isin)
	}
	if first.CurrType != "HKD" {
		t.Errorf("expected curr_type %q, got %q", "HKD", first.CurrType)
	}

	second := items[1]
	if second.TSCode != "00002.HK" {
		t.Errorf("expected ts_code %q, got %q", "00002.HK", second.TSCode)
	}
	if second.Name != "中电控股" {
		t.Errorf("expected name %q, got %q", "中电控股", second.Name)
	}
	if second.Fullname != "中华电力有限公司" {
		t.Errorf("expected fullname %q, got %q", "中华电力有限公司", second.Fullname)
	}
	if second.Market != "主板" {
		t.Errorf("expected market %q, got %q", "主板", second.Market)
	}
	if second.ListStatus != "L" {
		t.Errorf("expected list_status %q, got %q", "L", second.ListStatus)
	}
	if second.TradeUnit != 500.0 {
		t.Errorf("expected trade_unit %v, got %v", 500.0, second.TradeUnit)
	}
	if second.Isin != "HK0002007356" {
		t.Errorf("expected isin %q, got %q", "HK0002007356", second.Isin)
	}
	if second.CurrType != "HKD" {
		t.Errorf("expected curr_type %q, got %q", "HKD", second.CurrType)
	}
}

func TestHKStockBasicAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","fullname","enname","cn_spell","market","list_status","list_date","delist_date","trade_unit","isin","curr_type"],"items":[["ts_code","name","fullname","enname","cn_spell","market","list_status","list_date","delist_date",10.5,"isin","curr_type"]]}}`))
	})

	items, err := api.HKStockBasic(context.Background(), &HKStockBasicParams{
		TSCode: "00001.HK",
		Fields: HkStockBasicFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,fullname,enname,cn_spell,market,list_status,list_date,delist_date,trade_unit,isin,curr_type"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &HKStockBasicItem{
		TSCode:     "ts_code",
		Name:       "name",
		Fullname:   "fullname",
		Enname:     "enname",
		CnSpell:    "cn_spell",
		Market:     "market",
		ListStatus: "list_status",
		ListDate:   "list_date",
		DelistDate: "delist_date",
		TradeUnit:  10.5,
		Isin:       "isin",
		CurrType:   "curr_type",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestHKStockBasicAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.HKStockBasic(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestHKStockBasicWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.HKStockBasic(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestHKStockBasicAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.HKStockBasic(context.Background(), &HKStockBasicParams{
		TSCode:     "00001.HK",
		ListStatus: HKStockBasicListStatusListed,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":     "00001.HK",
		"list_status": "L",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestHKStockBasicInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *HKStockBasicParams
	}{
		{"unknown list_status", &HKStockBasicParams{TSCode: "00001.HK", ListStatus: "X"}},
		{"unknown field", &HKStockBasicParams{TSCode: "00001.HK", Fields: []string{HKStockBasicFieldTSCode, "gross_margin"}}},
		{"empty field", &HKStockBasicParams{TSCode: "00001.HK", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HKStockBasic(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestHKStockBasicInvalidRequestOption(t *testing.T) {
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

	params := &HKStockBasicParams{
		TSCode: "00001.HK",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HKStockBasic(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestHKStockBasicDoesNotPaginate(t *testing.T) {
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

	if _, err := api.HKStockBasic(context.Background(), &HKStockBasicParams{
		TSCode: "00001.HK",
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

func TestHKStockBasicDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_unit"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.HKStockBasic(context.Background(), &HKStockBasicParams{
		TSCode: "00001.HK",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestHKStockBasicParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params HKStockBasicParams
		want   string
	}{
		{
			name: "every parameter",
			params: HKStockBasicParams{
				TSCode:     "00001.HK",
				ListStatus: HKStockBasicListStatusListed,
			},
			want: `{"ts_code":"00001.HK","list_status":"L"}`,
		},
		{
			name:   "no parameter",
			params: HKStockBasicParams{},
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
