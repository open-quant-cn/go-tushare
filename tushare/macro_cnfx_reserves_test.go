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

func TestCNFXReserves(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","ann_date","fc_res_usd","fc_res_sdr","usd_sdr"],"items":[["202610","20261107",34051.78,25109.27,0.73738495],["202609","20261107",34002.51,25006.53,0.73543188]]}}`))
	})

	items, err := api.CNFXReserves(context.Background(), &CNFXReservesParams{
		Month: "202610",
		Fields: []string{
			CNFXReservesFieldMonth,
			CNFXReservesFieldAnnDate,
			CNFXReservesFieldFcResUsd,
			CNFXReservesFieldFcResSdr,
			CNFXReservesFieldUsdSdr,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fx_reserves" {
		t.Fatalf("expected api_name %q, got %v", "fx_reserves", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "month,ann_date,fc_res_usd,fc_res_sdr,usd_sdr" {
		t.Fatalf("expected fields %q, got %v", "month,ann_date,fc_res_usd,fc_res_sdr,usd_sdr", got)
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
	if first.FcResUsd != 34051.78 {
		t.Errorf("expected fc_res_usd %v, got %v", 34051.78, first.FcResUsd)
	}
	if first.FcResSdr != 25109.27 {
		t.Errorf("expected fc_res_sdr %v, got %v", 25109.27, first.FcResSdr)
	}
	if first.UsdSdr != 0.73738495 {
		t.Errorf("expected usd_sdr %v, got %v", 0.73738495, first.UsdSdr)
	}

	second := items[1]
	if second.Month != "202609" {
		t.Errorf("expected month %q, got %q", "202609", second.Month)
	}
	if second.AnnDate != "20261107" {
		t.Errorf("expected ann_date %q, got %q", "20261107", second.AnnDate)
	}
	if second.FcResUsd != 34002.51 {
		t.Errorf("expected fc_res_usd %v, got %v", 34002.51, second.FcResUsd)
	}
	if second.FcResSdr != 25006.53 {
		t.Errorf("expected fc_res_sdr %v, got %v", 25006.53, second.FcResSdr)
	}
	if second.UsdSdr != 0.73543188 {
		t.Errorf("expected usd_sdr %v, got %v", 0.73543188, second.UsdSdr)
	}
}

func TestCNFXReservesAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","ann_date","fc_res_usd","fc_res_sdr","usd_sdr"],"items":[["month","ann_date",3.5,4.5,5.5]]}}`))
	})

	items, err := api.CNFXReserves(context.Background(), &CNFXReservesParams{
		Month:  "202610",
		Fields: CnfxReservesFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "month,ann_date,fc_res_usd,fc_res_sdr,usd_sdr"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &CNFXReservesItem{
		Month:    "month",
		AnnDate:  "ann_date",
		FcResUsd: 3.5,
		FcResSdr: 4.5,
		UsdSdr:   5.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestCNFXReservesAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.CNFXReserves(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestCNFXReservesWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.CNFXReserves(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestCNFXReservesAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.CNFXReserves(context.Background(), &CNFXReservesParams{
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

func TestCNFXReservesInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *CNFXReservesParams
	}{
		{"unknown field", &CNFXReservesParams{Month: "202610", Fields: []string{CNFXReservesFieldMonth, "gross_margin"}}},
		{"empty field", &CNFXReservesParams{Month: "202610", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNFXReserves(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNFXReservesInvalidRequestOption(t *testing.T) {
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

	params := &CNFXReservesParams{
		Month: "202610",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNFXReserves(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNFXReservesDoesNotPaginate(t *testing.T) {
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

	if _, err := api.CNFXReserves(context.Background(), &CNFXReservesParams{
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

func TestCNFXReservesDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","fc_res_usd"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.CNFXReserves(context.Background(), &CNFXReservesParams{
		Month: "202610",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestCNFXReservesParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params CNFXReservesParams
		want   string
	}{
		{
			name: "every parameter",
			params: CNFXReservesParams{
				Month:     "202610",
				StartDate: "202601",
				EndDate:   "202610",
			},
			want: `{"month":"202610","start_date":"202601","end_date":"202610"}`,
		},
		{
			name:   "no parameter",
			params: CNFXReservesParams{},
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
