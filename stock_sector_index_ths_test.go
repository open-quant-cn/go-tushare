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

func TestStockSectorIndexTHS(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","count","exchange","list_date","type"],"items":[["885835.TI","参股银行",126,"A","20190416","N"],["885472.TI","上海自贸区",51,"A","20130813","N"]]}}`))
	})

	items, err := api.SectorIndexTHS(context.Background(), &StockSectorIndexTHSParams{
		Exchange: StockSectorIndexTHSExchangeA,
		Fields: []string{
			StockSectorIndexTHSFieldTSCode,
			StockSectorIndexTHSFieldName,
			StockSectorIndexTHSFieldCount,
			StockSectorIndexTHSFieldExchange,
			StockSectorIndexTHSFieldListDate,
			StockSectorIndexTHSFieldType,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "ths_index" {
		t.Fatalf("expected api_name %q, got %v", "ths_index", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,count,exchange,list_date,type" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,count,exchange,list_date,type", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["exchange"]; got != "A" {
		t.Fatalf("expected exchange %q, got %v", "A", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "885835.TI" {
		t.Errorf("expected ts_code %q, got %q", "885835.TI", first.TSCode)
	}
	if first.Name != "参股银行" {
		t.Errorf("expected name %q, got %q", "参股银行", first.Name)
	}
	if first.Count != 126 {
		t.Errorf("expected count %v, got %v", 126, first.Count)
	}
	if first.Exchange != "A" {
		t.Errorf("expected exchange %q, got %q", "A", first.Exchange)
	}
	if first.ListDate != "20190416" {
		t.Errorf("expected list_date %q, got %q", "20190416", first.ListDate)
	}
	if first.Type != "N" {
		t.Errorf("expected type %q, got %q", "N", first.Type)
	}

	second := items[1]
	if second.TSCode != "885472.TI" {
		t.Errorf("expected ts_code %q, got %q", "885472.TI", second.TSCode)
	}
	if second.Name != "上海自贸区" {
		t.Errorf("expected name %q, got %q", "上海自贸区", second.Name)
	}
	if second.Count != 51 {
		t.Errorf("expected count %v, got %v", 51, second.Count)
	}
	if second.Exchange != "A" {
		t.Errorf("expected exchange %q, got %q", "A", second.Exchange)
	}
	if second.ListDate != "20130813" {
		t.Errorf("expected list_date %q, got %q", "20130813", second.ListDate)
	}
	if second.Type != "N" {
		t.Errorf("expected type %q, got %q", "N", second.Type)
	}
}

func TestStockSectorIndexTHSAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","count","exchange","list_date","type"],"items":[["ts_code","name",3,"exchange","list_date","type"]]}}`))
	})

	items, err := api.SectorIndexTHS(context.Background(), &StockSectorIndexTHSParams{
		Exchange: StockSectorIndexTHSExchangeA,
		Fields:   stockSectorIndexTHSFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,count,exchange,list_date,type"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSectorIndexTHSItem{
		TSCode:   "ts_code",
		Name:     "name",
		Count:    3,
		Exchange: "exchange",
		ListDate: "list_date",
		Type:     "type",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSectorIndexTHSAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SectorIndexTHS(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSectorIndexTHSWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SectorIndexTHS(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSectorIndexTHSAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SectorIndexTHS(context.Background(), &StockSectorIndexTHSParams{
		TSCode:   "885835.TI",
		Exchange: StockSectorIndexTHSExchangeA,
		Type:     StockSectorIndexTHSTypeConcept,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":  "885835.TI",
		"exchange": "A",
		"type":     "N",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSectorIndexTHSInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSectorIndexTHSParams
	}{
		{"unknown exchange", &StockSectorIndexTHSParams{Exchange: "X"}},
		{"unknown type", &StockSectorIndexTHSParams{Exchange: StockSectorIndexTHSExchangeA, Type: "X"}},
		{"unknown field", &StockSectorIndexTHSParams{Exchange: StockSectorIndexTHSExchangeA, Fields: []string{StockSectorIndexTHSFieldTSCode, "gross_margin"}}},
		{"empty field", &StockSectorIndexTHSParams{Exchange: StockSectorIndexTHSExchangeA, Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorIndexTHS(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorIndexTHSInvalidRequestOption(t *testing.T) {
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

	params := &StockSectorIndexTHSParams{
		Exchange: StockSectorIndexTHSExchangeA,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorIndexTHS(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorIndexTHSDoesNotPaginate(t *testing.T) {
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

	if _, err := api.SectorIndexTHS(context.Background(), &StockSectorIndexTHSParams{
		Exchange: StockSectorIndexTHSExchangeA,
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

func TestStockSectorIndexTHSDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","count"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.SectorIndexTHS(context.Background(), &StockSectorIndexTHSParams{
		Exchange: StockSectorIndexTHSExchangeA,
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSectorIndexTHSParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSectorIndexTHSParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSectorIndexTHSParams{
				TSCode:   "885835.TI",
				Exchange: StockSectorIndexTHSExchangeA,
				Type:     StockSectorIndexTHSTypeConcept,
			},
			want: `{"ts_code":"885835.TI","exchange":"A","type":"N"}`,
		},
		{
			name:   "no parameter",
			params: StockSectorIndexTHSParams{},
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
