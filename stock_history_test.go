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

func TestStockHistory(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","industry","pe"],"items":[["20211012","300605.SZ","恒锋信息","软件服务",56.44],["20211012","301017.SZ","漱玉平民","医药商业",58.76]]}}`))
	})

	items, err := api.History(context.Background(), &StockHistoryParams{
		TradeDate: "20211012",
		Fields: []string{
			StockHistoryFieldTradeDate,
			StockHistoryFieldTSCode,
			StockHistoryFieldName,
			StockHistoryFieldIndustry,
			StockHistoryFieldPE,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "bak_basic" {
		t.Fatalf("expected api_name %q, got %v", "bak_basic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,name,industry,pe" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,name,industry,pe", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20211012" {
		t.Fatalf("expected trade_date %q, got %v", "20211012", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20211012" {
		t.Errorf("expected trade_date %q, got %q", "20211012", first.TradeDate)
	}
	if first.TSCode != "300605.SZ" {
		t.Errorf("expected ts_code %q, got %q", "300605.SZ", first.TSCode)
	}
	if first.Name != "恒锋信息" {
		t.Errorf("expected name %q, got %q", "恒锋信息", first.Name)
	}
	if first.Industry != "软件服务" {
		t.Errorf("expected industry %q, got %q", "软件服务", first.Industry)
	}
	if first.PE != 56.44 {
		t.Errorf("expected pe %v, got %v", 56.44, first.PE)
	}

	second := items[1]
	if second.TSCode != "301017.SZ" {
		t.Errorf("expected ts_code %q, got %q", "301017.SZ", second.TSCode)
	}
	if second.Name != "漱玉平民" {
		t.Errorf("expected name %q, got %q", "漱玉平民", second.Name)
	}
}

func TestStockHistoryAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","industry","area","pe","float_share","total_share","total_assets","liquid_assets","fixed_assets","reserved","reserved_pershare","eps","bvps","pb","list_date","undp","per_undp","rev_yoy","profit_yoy","gpr","npr","holder_num"],"items":[["20211012","300605.SZ","恒锋信息","软件服务","浙江",56.44,0.85,1.35,12.5,8.2,1.1,2.3,0.17,0.65,4.2,13.4,"20170313",1.2,0.09,25.3,30.1,45.2,18.6,12345]]}}`))
	})

	items, err := api.History(context.Background(), &StockHistoryParams{
		TradeDate: "20211012",
		Fields:    stockHistoryFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,name,industry,area,pe,float_share,total_share,total_assets,liquid_assets,fixed_assets,reserved,reserved_pershare,eps,bvps,pb,list_date,undp,per_undp,rev_yoy,profit_yoy,gpr,npr,holder_num"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockHistoryItem{
		TradeDate:        "20211012",
		TSCode:           "300605.SZ",
		Name:             "恒锋信息",
		Industry:         "软件服务",
		Area:             "浙江",
		PE:               56.44,
		FloatShare:       0.85,
		TotalShare:       1.35,
		TotalAssets:      12.5,
		LiquidAssets:     8.2,
		FixedAssets:      1.1,
		Reserved:         2.3,
		ReservedPershare: 0.17,
		EPS:              0.65,
		BVPS:             4.2,
		PB:               13.4,
		ListDate:         "20170313",
		Undp:             1.2,
		PerUndp:          0.09,
		RevYoy:           25.3,
		ProfitYoy:        30.1,
		GPR:              45.2,
		NPR:              18.6,
		HolderNum:        12345,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockHistoryAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.History(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockHistoryWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.History(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockHistoryAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.History(context.Background(), &StockHistoryParams{
		TradeDate: "20211012",
		TSCode:    "300605.SZ,688378.SH",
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
		"trade_date": "20211012",
		"ts_code":    "300605.SZ,688378.SH",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockHistoryMinDate(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.History(context.Background(), &StockHistoryParams{TradeDate: stockHistoryMinDate}); err != nil {
		t.Fatalf("expected %s to be accepted, got %v", stockHistoryMinDate, err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
}

func TestStockHistoryInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockHistoryParams
	}{
		{"ts_code without suffix", &StockHistoryParams{TSCode: "300605"}},
		{"ts_code with an unknown suffix", &StockHistoryParams{TSCode: "300605.HK"}},
		{"ts_code with a space", &StockHistoryParams{TSCode: "300605.SZ, 688378.SH"}},
		{"trade_date with dashes", &StockHistoryParams{TradeDate: "2021-10-12"}},
		{"trade_date out of the calendar", &StockHistoryParams{TradeDate: "20211032"}},
		{"trade_date before the first date", &StockHistoryParams{TradeDate: "20151231"}},
		{"unknown field", &StockHistoryParams{Fields: []string{StockHistoryFieldName, "symbol"}}},
		{"empty field", &StockHistoryParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.History(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockHistoryInvalidRequestOption(t *testing.T) {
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
			if _, err := api.History(context.Background(), nil, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockHistoryPaginates(t *testing.T) {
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

		writeTestPage(t, w, stockHistoryPageSize, calls.Add(1) == 1)
	})

	items, err := api.History(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*stockHistoryPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockHistoryPageSize, len(items))
	}

	if got := params[0]["limit"]; got != float64(stockHistoryPageSize) {
		t.Errorf("expected limit %d on the first page, got %v", stockHistoryPageSize, got)
	}
	if _, ok := params[0]["offset"]; ok {
		t.Errorf("expected no offset on the first page, got %v", params[0]["offset"])
	}
	if got := params[1]["offset"]; got != float64(stockHistoryPageSize) {
		t.Errorf("expected offset %d on the second page, got %v", stockHistoryPageSize, got)
	}
}

func TestStockHistoryStopsOnShortPage(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockHistoryPageSize-1, true)
	})

	items, err := api.History(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	if len(items) != stockHistoryPageSize-1 {
		t.Fatalf("expected %d items, got %d", stockHistoryPageSize-1, len(items))
	}
}

func TestStockHistoryMaxPages(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockHistoryPageSize, true)
	})

	items, err := api.History(context.Background(), nil, &RequestOption{
		RateLimit: &RateLimitConfig{},
		MaxPages:  2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*stockHistoryPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockHistoryPageSize, len(items))
	}
}

func TestStockHistoryDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code"],"items":[["20211012",300605]]}}`))
	})

	items, err := api.History(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockHistoryParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockHistoryParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockHistoryParams{
				TradeDate: "20211012",
				TSCode:    "300605.SZ",
				Fields:    []string{StockHistoryFieldName, StockHistoryFieldPE},
			},
			want: `{"trade_date":"20211012","ts_code":"300605.SZ"}`,
		},
		{
			name:   "no parameter",
			params: StockHistoryParams{},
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
