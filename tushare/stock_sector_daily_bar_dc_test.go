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

func TestStockSectorDailyBarDC(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","open","high","low","pct_change"],"items":[["BK1063.DC","20250513",792.52,793.52,795.04,786.9,0.87],["BK1051.DC","20250513",12408.86,12510.25,12573.28,12350.89,4.37]]}}`))
	})

	items, err := api.SectorDailyBarDC(context.Background(), &StockSectorDailyBarDCParams{
		TradeDate: "20250513",
		Fields: []string{
			StockSectorDailyBarDCFieldTSCode,
			StockSectorDailyBarDCFieldTradeDate,
			StockSectorDailyBarDCFieldClose,
			StockSectorDailyBarDCFieldOpen,
			StockSectorDailyBarDCFieldHigh,
			StockSectorDailyBarDCFieldLow,
			StockSectorDailyBarDCFieldPctChange,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "dc_daily" {
		t.Fatalf("expected api_name %q, got %v", "dc_daily", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,close,open,high,low,pct_change" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,close,open,high,low,pct_change", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20250513" {
		t.Fatalf("expected trade_date %q, got %v", "20250513", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "BK1063.DC" {
		t.Errorf("expected ts_code %q, got %q", "BK1063.DC", first.TSCode)
	}
	if first.TradeDate != "20250513" {
		t.Errorf("expected trade_date %q, got %q", "20250513", first.TradeDate)
	}
	if first.Close != 792.52 {
		t.Errorf("expected close %v, got %v", 792.52, first.Close)
	}
	if first.Open != 793.52 {
		t.Errorf("expected open %v, got %v", 793.52, first.Open)
	}
	if first.High != 795.04 {
		t.Errorf("expected high %v, got %v", 795.04, first.High)
	}
	if first.Low != 786.9 {
		t.Errorf("expected low %v, got %v", 786.9, first.Low)
	}
	if first.PctChange != 0.87 {
		t.Errorf("expected pct_change %v, got %v", 0.87, first.PctChange)
	}

	second := items[1]
	if second.TSCode != "BK1051.DC" {
		t.Errorf("expected ts_code %q, got %q", "BK1051.DC", second.TSCode)
	}
	if second.TradeDate != "20250513" {
		t.Errorf("expected trade_date %q, got %q", "20250513", second.TradeDate)
	}
	if second.Close != 12408.86 {
		t.Errorf("expected close %v, got %v", 12408.86, second.Close)
	}
	if second.Open != 12510.25 {
		t.Errorf("expected open %v, got %v", 12510.25, second.Open)
	}
	if second.High != 12573.28 {
		t.Errorf("expected high %v, got %v", 12573.28, second.High)
	}
	if second.Low != 12350.89 {
		t.Errorf("expected low %v, got %v", 12350.89, second.Low)
	}
	if second.PctChange != 4.37 {
		t.Errorf("expected pct_change %v, got %v", 4.37, second.PctChange)
	}
}

func TestStockSectorDailyBarDCAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","open","high","low","change","pct_change","vol","amount","swing","turnover_rate","category"],"items":[["ts_code","trade_date",3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,"category"]]}}`))
	})

	items, err := api.SectorDailyBarDC(context.Background(), &StockSectorDailyBarDCParams{
		TradeDate: "20250513",
		Fields:    stockSectorDailyBarDCFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,close,open,high,low,change,pct_change,vol,amount,swing,turnover_rate,category"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSectorDailyBarDCItem{
		TSCode:       "ts_code",
		TradeDate:    "trade_date",
		Close:        3.5,
		Open:         4.5,
		High:         5.5,
		Low:          6.5,
		Change:       7.5,
		PctChange:    8.5,
		Vol:          9.5,
		Amount:       10.5,
		Swing:        11.5,
		TurnoverRate: 12.5,
		Category:     "category",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSectorDailyBarDCAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SectorDailyBarDC(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSectorDailyBarDCWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SectorDailyBarDC(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSectorDailyBarDCAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SectorDailyBarDC(context.Background(), &StockSectorDailyBarDCParams{
		TSCode:    "BK1063.DC",
		TradeDate: "20250513",
		StartDate: "20250512",
		EndDate:   "20250513",
		IdxType:   StockSectorDailyBarDCIdxTypeConcept,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "BK1063.DC",
		"trade_date": "20250513",
		"start_date": "20250512",
		"end_date":   "20250513",
		"idx_type":   "概念板块",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSectorDailyBarDCInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSectorDailyBarDCParams
	}{
		{"trade_date with dashes", &StockSectorDailyBarDCParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockSectorDailyBarDCParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockSectorDailyBarDCParams{TradeDate: "20250513", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockSectorDailyBarDCParams{TradeDate: "20250513", StartDate: "20180532"}},
		{"end_date with dashes", &StockSectorDailyBarDCParams{TradeDate: "20250513", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockSectorDailyBarDCParams{TradeDate: "20250513", EndDate: "20180532"}},
		{"unknown idx_type", &StockSectorDailyBarDCParams{TradeDate: "20250513", IdxType: "未知"}},
		{"unknown field", &StockSectorDailyBarDCParams{TradeDate: "20250513", Fields: []string{StockSectorDailyBarDCFieldTSCode, "gross_margin"}}},
		{"empty field", &StockSectorDailyBarDCParams{TradeDate: "20250513", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorDailyBarDC(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorDailyBarDCInvalidRequestOption(t *testing.T) {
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

	params := &StockSectorDailyBarDCParams{
		TradeDate: "20250513",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorDailyBarDC(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorDailyBarDCDoesNotPaginate(t *testing.T) {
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

	if _, err := api.SectorDailyBarDC(context.Background(), &StockSectorDailyBarDCParams{
		TradeDate: "20250513",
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

func TestStockSectorDailyBarDCDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","close"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.SectorDailyBarDC(context.Background(), &StockSectorDailyBarDCParams{
		TradeDate: "20250513",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSectorDailyBarDCParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSectorDailyBarDCParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSectorDailyBarDCParams{
				TSCode:    "BK1063.DC",
				TradeDate: "20250513",
				StartDate: "20250512",
				EndDate:   "20250513",
				IdxType:   StockSectorDailyBarDCIdxTypeConcept,
			},
			want: `{"ts_code":"BK1063.DC","trade_date":"20250513","start_date":"20250512","end_date":"20250513","idx_type":"概念板块"}`,
		},
		{
			name:   "no parameter",
			params: StockSectorDailyBarDCParams{},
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
