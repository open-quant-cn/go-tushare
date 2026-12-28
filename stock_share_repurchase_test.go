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

func TestStockShareRepurchase(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","proc","vol"],"items":[["600000.SH","20180502","20180331","实施",1218.75],["600000.SH","20180830","20180630","预案",1234.56]]}}`))
	})

	items, err := api.ShareRepurchase(context.Background(), &StockShareRepurchaseParams{
		Fields: []string{
			StockShareRepurchaseFieldTSCode,
			StockShareRepurchaseFieldAnnDate,
			StockShareRepurchaseFieldEndDate,
			StockShareRepurchaseFieldProc,
			StockShareRepurchaseFieldVol,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "repurchase" {
		t.Fatalf("expected api_name %q, got %v", "repurchase", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,end_date,proc,vol" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,end_date,proc,vol", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if _, ok := params["ann_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.AnnDate != "20180502" {
		t.Errorf("expected ann_date %q, got %q", "20180502", first.AnnDate)
	}
	if first.EndDate != "20180331" {
		t.Errorf("expected end_date %q, got %q", "20180331", first.EndDate)
	}
	if first.Proc != "实施" {
		t.Errorf("expected proc %q, got %q", "实施", first.Proc)
	}
	if first.Vol != 1218.75 {
		t.Errorf("expected vol %v, got %v", 1218.75, first.Vol)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.AnnDate != "20180830" {
		t.Errorf("expected ann_date %q, got %q", "20180830", second.AnnDate)
	}
	if second.EndDate != "20180630" {
		t.Errorf("expected end_date %q, got %q", "20180630", second.EndDate)
	}
	if second.Proc != "预案" {
		t.Errorf("expected proc %q, got %q", "预案", second.Proc)
	}
	if second.Vol != 1234.56 {
		t.Errorf("expected vol %v, got %v", 1234.56, second.Vol)
	}
}

func TestStockShareRepurchaseAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","proc","exp_date","vol","amount","high_limit","low_limit"],"items":[["ts_code","ann_date","end_date","proc","exp_date",6.5,7.5,8.5,9.5]]}}`))
	})

	items, err := api.ShareRepurchase(context.Background(), &StockShareRepurchaseParams{
		Fields: stockShareRepurchaseFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,end_date,proc,exp_date,vol,amount,high_limit,low_limit"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockShareRepurchaseItem{
		TSCode:    "ts_code",
		AnnDate:   "ann_date",
		EndDate:   "end_date",
		Proc:      "proc",
		ExpDate:   "exp_date",
		Vol:       6.5,
		Amount:    7.5,
		HighLimit: 8.5,
		LowLimit:  9.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockShareRepurchaseAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ShareRepurchase(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockShareRepurchaseWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ShareRepurchase(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockShareRepurchaseAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ShareRepurchase(context.Background(), &StockShareRepurchaseParams{
		AnnDate:   "20180502",
		StartDate: "20180101",
		EndDate:   "20180730",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ann_date":   "20180502",
		"start_date": "20180101",
		"end_date":   "20180730",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockShareRepurchaseInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockShareRepurchaseParams
	}{
		{"ann_date with dashes", &StockShareRepurchaseParams{AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &StockShareRepurchaseParams{AnnDate: "20180532"}},
		{"start_date with dashes", &StockShareRepurchaseParams{StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockShareRepurchaseParams{StartDate: "20180532"}},
		{"end_date with dashes", &StockShareRepurchaseParams{EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockShareRepurchaseParams{EndDate: "20180532"}},
		{"unknown field", &StockShareRepurchaseParams{Fields: []string{StockShareRepurchaseFieldTSCode, "gross_margin"}}},
		{"empty field", &StockShareRepurchaseParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ShareRepurchase(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockShareRepurchaseInvalidRequestOption(t *testing.T) {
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

	params := &StockShareRepurchaseParams{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ShareRepurchase(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockShareRepurchaseDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ShareRepurchase(context.Background(), &StockShareRepurchaseParams{}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockShareRepurchaseDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","vol"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ShareRepurchase(context.Background(), &StockShareRepurchaseParams{})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockShareRepurchaseParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockShareRepurchaseParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockShareRepurchaseParams{
				AnnDate:   "20180502",
				StartDate: "20180101",
				EndDate:   "20180730",
			},
			want: `{"ann_date":"20180502","start_date":"20180101","end_date":"20180730"}`,
		},
		{
			name:   "no parameter",
			params: StockShareRepurchaseParams{},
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
