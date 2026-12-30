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

func TestStockSectorIndexDC(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","turnover_rate","up_num","down_num"],"items":[["BK1186.DC","首发经济",8.37,4,31],["BK1185.DC","冰雪经济",4.08,2,32]]}}`))
	})

	items, err := api.SectorIndexDC(context.Background(), &StockSectorIndexDCParams{
		TradeDate: "20250103",
		IdxType:   StockSectorIndexDCIdxTypeConcept,
		Fields: []string{
			StockSectorIndexDCFieldTSCode,
			StockSectorIndexDCFieldName,
			StockSectorIndexDCFieldTurnoverRate,
			StockSectorIndexDCFieldUpNum,
			StockSectorIndexDCFieldDownNum,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "dc_index" {
		t.Fatalf("expected api_name %q, got %v", "dc_index", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,turnover_rate,up_num,down_num" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,turnover_rate,up_num,down_num", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20250103" {
		t.Fatalf("expected trade_date %q, got %v", "20250103", got)
	}

	if got := params["idx_type"]; got != "概念板块" {
		t.Fatalf("expected idx_type %q, got %v", "概念板块", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "BK1186.DC" {
		t.Errorf("expected ts_code %q, got %q", "BK1186.DC", first.TSCode)
	}
	if first.Name != "首发经济" {
		t.Errorf("expected name %q, got %q", "首发经济", first.Name)
	}
	if first.TurnoverRate != 8.37 {
		t.Errorf("expected turnover_rate %v, got %v", 8.37, first.TurnoverRate)
	}
	if first.UpNum != 4 {
		t.Errorf("expected up_num %v, got %v", 4, first.UpNum)
	}
	if first.DownNum != 31 {
		t.Errorf("expected down_num %v, got %v", 31, first.DownNum)
	}

	second := items[1]
	if second.TSCode != "BK1185.DC" {
		t.Errorf("expected ts_code %q, got %q", "BK1185.DC", second.TSCode)
	}
	if second.Name != "冰雪经济" {
		t.Errorf("expected name %q, got %q", "冰雪经济", second.Name)
	}
	if second.TurnoverRate != 4.08 {
		t.Errorf("expected turnover_rate %v, got %v", 4.08, second.TurnoverRate)
	}
	if second.UpNum != 2 {
		t.Errorf("expected up_num %v, got %v", 2, second.UpNum)
	}
	if second.DownNum != 32 {
		t.Errorf("expected down_num %v, got %v", 32, second.DownNum)
	}
}

func TestStockSectorIndexDCAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","name","leading","leading_code","pct_change","leading_pct","total_mv","turnover_rate","up_num","down_num","idx_type","level"],"items":[["ts_code","trade_date","name","leading","leading_code",6.5,7.5,8.5,9.5,10,11,"idx_type","level"]]}}`))
	})

	items, err := api.SectorIndexDC(context.Background(), &StockSectorIndexDCParams{
		TradeDate: "20250103",
		IdxType:   StockSectorIndexDCIdxTypeConcept,
		Fields:    StockSectorIndexDCFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,name,leading,leading_code,pct_change,leading_pct,total_mv,turnover_rate,up_num,down_num,idx_type,level"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSectorIndexDCItem{
		TSCode:       "ts_code",
		TradeDate:    "trade_date",
		Name:         "name",
		Leading:      "leading",
		LeadingCode:  "leading_code",
		PctChange:    6.5,
		LeadingPct:   7.5,
		TotalMV:      8.5,
		TurnoverRate: 9.5,
		UpNum:        10,
		DownNum:      11,
		IdxType:      "idx_type",
		Level:        "level",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSectorIndexDCAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SectorIndexDC(context.Background(), &StockSectorIndexDCParams{
		TradeDate: "20250103",
		IdxType:   StockSectorIndexDCIdxTypeConcept,
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSectorIndexDCWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SectorIndexDC(context.Background(), &StockSectorIndexDCParams{
		TradeDate: "20250103",
		IdxType:   StockSectorIndexDCIdxTypeConcept,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSectorIndexDCAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SectorIndexDC(context.Background(), &StockSectorIndexDCParams{
		TSCode:    "BK1186.DC",
		Name:      "首发经济",
		TradeDate: "20250103",
		StartDate: "20250102",
		EndDate:   "20250103",
		IdxType:   StockSectorIndexDCIdxTypeConcept,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "BK1186.DC",
		"name":       "首发经济",
		"trade_date": "20250103",
		"start_date": "20250102",
		"end_date":   "20250103",
		"idx_type":   "概念板块",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSectorIndexDCInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSectorIndexDCParams
	}{
		{"no parameter", nil},
		{"missing idx_type", &StockSectorIndexDCParams{TradeDate: "20250103"}},
		{"trade_date with dashes", &StockSectorIndexDCParams{IdxType: StockSectorIndexDCIdxTypeConcept, TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockSectorIndexDCParams{IdxType: StockSectorIndexDCIdxTypeConcept, TradeDate: "20180532"}},
		{"start_date with dashes", &StockSectorIndexDCParams{TradeDate: "20250103", IdxType: StockSectorIndexDCIdxTypeConcept, StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockSectorIndexDCParams{TradeDate: "20250103", IdxType: StockSectorIndexDCIdxTypeConcept, StartDate: "20180532"}},
		{"end_date with dashes", &StockSectorIndexDCParams{TradeDate: "20250103", IdxType: StockSectorIndexDCIdxTypeConcept, EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockSectorIndexDCParams{TradeDate: "20250103", IdxType: StockSectorIndexDCIdxTypeConcept, EndDate: "20180532"}},
		{"unknown idx_type", &StockSectorIndexDCParams{TradeDate: "20250103", IdxType: "未知"}},
		{"unknown field", &StockSectorIndexDCParams{TradeDate: "20250103", IdxType: StockSectorIndexDCIdxTypeConcept, Fields: []string{StockSectorIndexDCFieldTSCode, "gross_margin"}}},
		{"empty field", &StockSectorIndexDCParams{TradeDate: "20250103", IdxType: StockSectorIndexDCIdxTypeConcept, Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorIndexDC(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorIndexDCInvalidRequestOption(t *testing.T) {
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

	params := &StockSectorIndexDCParams{
		TradeDate: "20250103",
		IdxType:   StockSectorIndexDCIdxTypeConcept,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorIndexDC(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorIndexDCDoesNotPaginate(t *testing.T) {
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

	if _, err := api.SectorIndexDC(context.Background(), &StockSectorIndexDCParams{
		TradeDate: "20250103",
		IdxType:   StockSectorIndexDCIdxTypeConcept,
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

func TestStockSectorIndexDCDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","pct_change"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.SectorIndexDC(context.Background(), &StockSectorIndexDCParams{
		TradeDate: "20250103",
		IdxType:   StockSectorIndexDCIdxTypeConcept,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSectorIndexDCParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSectorIndexDCParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSectorIndexDCParams{
				TSCode:    "BK1186.DC",
				Name:      "首发经济",
				TradeDate: "20250103",
				StartDate: "20250102",
				EndDate:   "20250103",
				IdxType:   StockSectorIndexDCIdxTypeConcept,
			},
			want: `{"ts_code":"BK1186.DC","name":"首发经济","trade_date":"20250103","start_date":"20250102","end_date":"20250103","idx_type":"概念板块"}`,
		},
		{
			name:   "no parameter",
			params: StockSectorIndexDCParams{},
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
