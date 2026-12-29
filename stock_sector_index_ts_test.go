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

func TestStockSectorIndexTS(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","name","l1_code","l1_name","count"],"items":[["800001.TS","20261217","光刻机概念","C001","科技",175],["800002.TS","20261217","券商重组预期","C008","金融地产",18]]}}`))
	})

	items, err := api.SectorIndexTS(context.Background(), &StockSectorIndexTSParams{
		TradeDate: "20261217",
		Fields: []string{
			StockSectorIndexTSFieldTSCode,
			StockSectorIndexTSFieldTradeDate,
			StockSectorIndexTSFieldName,
			StockSectorIndexTSFieldL1Code,
			StockSectorIndexTSFieldL1Name,
			StockSectorIndexTSFieldCount,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "ts_index" {
		t.Fatalf("expected api_name %q, got %v", "ts_index", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,name,l1_code,l1_name,count" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,name,l1_code,l1_name,count", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20261217" {
		t.Fatalf("expected trade_date %q, got %v", "20261217", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "800001.TS" {
		t.Errorf("expected ts_code %q, got %q", "800001.TS", first.TSCode)
	}
	if first.TradeDate != "20261217" {
		t.Errorf("expected trade_date %q, got %q", "20261217", first.TradeDate)
	}
	if first.Name != "光刻机概念" {
		t.Errorf("expected name %q, got %q", "光刻机概念", first.Name)
	}
	if first.L1Code != "C001" {
		t.Errorf("expected l1_code %q, got %q", "C001", first.L1Code)
	}
	if first.L1Name != "科技" {
		t.Errorf("expected l1_name %q, got %q", "科技", first.L1Name)
	}
	if first.Count != 175 {
		t.Errorf("expected count %v, got %v", 175, first.Count)
	}

	second := items[1]
	if second.TSCode != "800002.TS" {
		t.Errorf("expected ts_code %q, got %q", "800002.TS", second.TSCode)
	}
	if second.TradeDate != "20261217" {
		t.Errorf("expected trade_date %q, got %q", "20261217", second.TradeDate)
	}
	if second.Name != "券商重组预期" {
		t.Errorf("expected name %q, got %q", "券商重组预期", second.Name)
	}
	if second.L1Code != "C008" {
		t.Errorf("expected l1_code %q, got %q", "C008", second.L1Code)
	}
	if second.L1Name != "金融地产" {
		t.Errorf("expected l1_name %q, got %q", "金融地产", second.L1Name)
	}
	if second.Count != 18 {
		t.Errorf("expected count %v, got %v", 18, second.Count)
	}
}

func TestStockSectorIndexTSAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","name","l1_code","l1_name","l2_code","l2_name","l3_code","l3_name","count"],"items":[["ts_code","trade_date","name","l1_code","l1_name","l2_code","l2_name","l3_code","l3_name",10]]}}`))
	})

	items, err := api.SectorIndexTS(context.Background(), &StockSectorIndexTSParams{
		TradeDate: "20261217",
		Fields:    stockSectorIndexTSFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,name,l1_code,l1_name,l2_code,l2_name,l3_code,l3_name,count"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSectorIndexTSItem{
		TSCode:    "ts_code",
		TradeDate: "trade_date",
		Name:      "name",
		L1Code:    "l1_code",
		L1Name:    "l1_name",
		L2Code:    "l2_code",
		L2Name:    "l2_name",
		L3Code:    "l3_code",
		L3Name:    "l3_name",
		Count:     10,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSectorIndexTSAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SectorIndexTS(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSectorIndexTSWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SectorIndexTS(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSectorIndexTSAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SectorIndexTS(context.Background(), &StockSectorIndexTSParams{
		TSCode:    "800001.TS",
		TradeDate: "20261217",
		StartDate: "20261216",
		EndDate:   "20261217",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "800001.TS",
		"trade_date": "20261217",
		"start_date": "20261216",
		"end_date":   "20261217",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSectorIndexTSInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSectorIndexTSParams
	}{
		{"trade_date with dashes", &StockSectorIndexTSParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockSectorIndexTSParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockSectorIndexTSParams{TradeDate: "20261217", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockSectorIndexTSParams{TradeDate: "20261217", StartDate: "20180532"}},
		{"end_date with dashes", &StockSectorIndexTSParams{TradeDate: "20261217", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockSectorIndexTSParams{TradeDate: "20261217", EndDate: "20180532"}},
		{"unknown field", &StockSectorIndexTSParams{TradeDate: "20261217", Fields: []string{StockSectorIndexTSFieldTSCode, "gross_margin"}}},
		{"empty field", &StockSectorIndexTSParams{TradeDate: "20261217", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorIndexTS(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorIndexTSInvalidRequestOption(t *testing.T) {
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

	params := &StockSectorIndexTSParams{
		TradeDate: "20261217",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorIndexTS(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorIndexTSDoesNotPaginate(t *testing.T) {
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

	if _, err := api.SectorIndexTS(context.Background(), &StockSectorIndexTSParams{
		TradeDate: "20261217",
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

func TestStockSectorIndexTSDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","count"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.SectorIndexTS(context.Background(), &StockSectorIndexTSParams{
		TradeDate: "20261217",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSectorIndexTSParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSectorIndexTSParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSectorIndexTSParams{
				TSCode:    "800001.TS",
				TradeDate: "20261217",
				StartDate: "20261216",
				EndDate:   "20261217",
			},
			want: `{"ts_code":"800001.TS","trade_date":"20261217","start_date":"20261216","end_date":"20261217"}`,
		},
		{
			name:   "no parameter",
			params: StockSectorIndexTSParams{},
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
