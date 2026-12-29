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

func TestCNGoldReserves(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","ann_date","gold_usd","gold_sdr","usd_sdr","gold_oz"],"items":[["202610","20261107",3064.11,2259.43,0.73738541,7830.0],["202609","20261107",3235.17,2379.25,0.73543276,7747.0]]}}`))
	})

	items, err := api.CNGoldReserves(context.Background(), &CNGoldReservesParams{
		Month: "202610",
		Fields: []string{
			CNGoldReservesFieldMonth,
			CNGoldReservesFieldAnnDate,
			CNGoldReservesFieldGoldUsd,
			CNGoldReservesFieldGoldSdr,
			CNGoldReservesFieldUsdSdr,
			CNGoldReservesFieldGoldOz,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "gold_reserves" {
		t.Fatalf("expected api_name %q, got %v", "gold_reserves", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "month,ann_date,gold_usd,gold_sdr,usd_sdr,gold_oz" {
		t.Fatalf("expected fields %q, got %v", "month,ann_date,gold_usd,gold_sdr,usd_sdr,gold_oz", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["month"]; got != "202610" {
		t.Fatalf("expected month %q, got %v", "202610", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Month != "202610" {
		t.Errorf("expected month %q, got %q", "202610", first.Month)
	}
	if first.AnnDate != "20261107" {
		t.Errorf("expected ann_date %q, got %q", "20261107", first.AnnDate)
	}
	if first.GoldUsd != 3064.11 {
		t.Errorf("expected gold_usd %v, got %v", 3064.11, first.GoldUsd)
	}
	if first.GoldSdr != 2259.43 {
		t.Errorf("expected gold_sdr %v, got %v", 2259.43, first.GoldSdr)
	}
	if first.UsdSdr != 0.73738541 {
		t.Errorf("expected usd_sdr %v, got %v", 0.73738541, first.UsdSdr)
	}
	if first.GoldOz != 7830.0 {
		t.Errorf("expected gold_oz %v, got %v", 7830.0, first.GoldOz)
	}

	second := items[1]
	if second.Month != "202609" {
		t.Errorf("expected month %q, got %q", "202609", second.Month)
	}
	if second.AnnDate != "20261107" {
		t.Errorf("expected ann_date %q, got %q", "20261107", second.AnnDate)
	}
	if second.GoldUsd != 3235.17 {
		t.Errorf("expected gold_usd %v, got %v", 3235.17, second.GoldUsd)
	}
	if second.GoldSdr != 2379.25 {
		t.Errorf("expected gold_sdr %v, got %v", 2379.25, second.GoldSdr)
	}
	if second.UsdSdr != 0.73543276 {
		t.Errorf("expected usd_sdr %v, got %v", 0.73543276, second.UsdSdr)
	}
	if second.GoldOz != 7747.0 {
		t.Errorf("expected gold_oz %v, got %v", 7747.0, second.GoldOz)
	}
}

func TestCNGoldReservesAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","ann_date","gold_usd","gold_sdr","usd_sdr","gold_oz"],"items":[["month","ann_date",3.5,4.5,5.5,6.5]]}}`))
	})

	items, err := api.CNGoldReserves(context.Background(), &CNGoldReservesParams{
		Month:  "202610",
		Fields: cnGoldReservesFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "month,ann_date,gold_usd,gold_sdr,usd_sdr,gold_oz"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &CNGoldReservesItem{
		Month:   "month",
		AnnDate: "ann_date",
		GoldUsd: 3.5,
		GoldSdr: 4.5,
		UsdSdr:  5.5,
		GoldOz:  6.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestCNGoldReservesAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.CNGoldReserves(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestCNGoldReservesWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.CNGoldReserves(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestCNGoldReservesAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.CNGoldReserves(context.Background(), &CNGoldReservesParams{
		Month:     "202610",
		StartDate: "202601",
		EndDate:   "202610",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"month":      "202610",
		"start_date": "202601",
		"end_date":   "202610",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestCNGoldReservesInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *CNGoldReservesParams
	}{
		{"unknown field", &CNGoldReservesParams{Month: "202610", Fields: []string{CNGoldReservesFieldMonth, "gross_margin"}}},
		{"empty field", &CNGoldReservesParams{Month: "202610", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNGoldReserves(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNGoldReservesInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &CNGoldReservesParams{
		Month: "202610",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNGoldReserves(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNGoldReservesDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.CNGoldReserves(context.Background(), &CNGoldReservesParams{
		Month: "202610",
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

func TestCNGoldReservesDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","gold_usd"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.CNGoldReserves(context.Background(), &CNGoldReservesParams{
		Month: "202610",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestCNGoldReservesParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params CNGoldReservesParams
		want   string
	}{
		{
			name: "every parameter",
			params: CNGoldReservesParams{
				Month:     "202610",
				StartDate: "202601",
				EndDate:   "202610",
			},
			want: `{"month":"202610","start_date":"202601","end_date":"202610"}`,
		},
		{
			name:   "no parameter",
			params: CNGoldReservesParams{},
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
