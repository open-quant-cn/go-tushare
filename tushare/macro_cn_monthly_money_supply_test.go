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

func TestCNMonthlyMoneySupply(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","m0","m0_yoy","m0_mom","m1","m1_yoy","m1_mom","m2","m2_yoy","m2_mom"],"items":[["202003",83000.0,10.8,-5.9,575100.0,5.0,4.05,2080900.0,10.1,2.47],["202002",88200.0,10.9,-5.36,552700.0,4.8,1.32,2030800.0,8.8,0.38]]}}`))
	})

	items, err := api.CNMonthlyMoneySupply(context.Background(), &CNMonthlyMoneySupplyParams{
		Month: "202003",
		Fields: []string{
			CNMonthlyMoneySupplyFieldMonth,
			CNMonthlyMoneySupplyFieldM0,
			CNMonthlyMoneySupplyFieldM0Yoy,
			CNMonthlyMoneySupplyFieldM0Mom,
			CNMonthlyMoneySupplyFieldM1,
			CNMonthlyMoneySupplyFieldM1Yoy,
			CNMonthlyMoneySupplyFieldM1Mom,
			CNMonthlyMoneySupplyFieldM2,
			CNMonthlyMoneySupplyFieldM2Yoy,
			CNMonthlyMoneySupplyFieldM2Mom,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cn_m" {
		t.Fatalf("expected api_name %q, got %v", "cn_m", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "month,m0,m0_yoy,m0_mom,m1,m1_yoy,m1_mom,m2,m2_yoy,m2_mom" {
		t.Fatalf("expected fields %q, got %v", "month,m0,m0_yoy,m0_mom,m1,m1_yoy,m1_mom,m2,m2_yoy,m2_mom", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["m"]; got != "202003" {
		t.Fatalf("expected m %q, got %v", "202003", got)
	}

	if _, ok := params["start_m"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Month != "202003" {
		t.Errorf("expected month %q, got %q", "202003", first.Month)
	}
	if first.M0 != 83000.0 {
		t.Errorf("expected m0 %v, got %v", 83000.0, first.M0)
	}
	if first.M0Yoy != 10.8 {
		t.Errorf("expected m0_yoy %v, got %v", 10.8, first.M0Yoy)
	}
	if first.M0Mom != -5.9 {
		t.Errorf("expected m0_mom %v, got %v", -5.9, first.M0Mom)
	}
	if first.M1 != 575100.0 {
		t.Errorf("expected m1 %v, got %v", 575100.0, first.M1)
	}
	if first.M1Yoy != 5.0 {
		t.Errorf("expected m1_yoy %v, got %v", 5.0, first.M1Yoy)
	}
	if first.M1Mom != 4.05 {
		t.Errorf("expected m1_mom %v, got %v", 4.05, first.M1Mom)
	}
	if first.M2 != 2080900.0 {
		t.Errorf("expected m2 %v, got %v", 2080900.0, first.M2)
	}
	if first.M2Yoy != 10.1 {
		t.Errorf("expected m2_yoy %v, got %v", 10.1, first.M2Yoy)
	}
	if first.M2Mom != 2.47 {
		t.Errorf("expected m2_mom %v, got %v", 2.47, first.M2Mom)
	}

	second := items[1]
	if second.Month != "202002" {
		t.Errorf("expected month %q, got %q", "202002", second.Month)
	}
	if second.M0 != 88200.0 {
		t.Errorf("expected m0 %v, got %v", 88200.0, second.M0)
	}
	if second.M0Yoy != 10.9 {
		t.Errorf("expected m0_yoy %v, got %v", 10.9, second.M0Yoy)
	}
	if second.M0Mom != -5.36 {
		t.Errorf("expected m0_mom %v, got %v", -5.36, second.M0Mom)
	}
	if second.M1 != 552700.0 {
		t.Errorf("expected m1 %v, got %v", 552700.0, second.M1)
	}
	if second.M1Yoy != 4.8 {
		t.Errorf("expected m1_yoy %v, got %v", 4.8, second.M1Yoy)
	}
	if second.M1Mom != 1.32 {
		t.Errorf("expected m1_mom %v, got %v", 1.32, second.M1Mom)
	}
	if second.M2 != 2030800.0 {
		t.Errorf("expected m2 %v, got %v", 2030800.0, second.M2)
	}
	if second.M2Yoy != 8.8 {
		t.Errorf("expected m2_yoy %v, got %v", 8.8, second.M2Yoy)
	}
	if second.M2Mom != 0.38 {
		t.Errorf("expected m2_mom %v, got %v", 0.38, second.M2Mom)
	}
}

func TestCNMonthlyMoneySupplyAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","m0","m0_yoy","m0_mom","m1","m1_yoy","m1_mom","m2","m2_yoy","m2_mom"],"items":[["month",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5]]}}`))
	})

	items, err := api.CNMonthlyMoneySupply(context.Background(), &CNMonthlyMoneySupplyParams{
		Month:  "202003",
		Fields: CnMonthlyMoneySupplyFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "month,m0,m0_yoy,m0_mom,m1,m1_yoy,m1_mom,m2,m2_yoy,m2_mom"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &CNMonthlyMoneySupplyItem{
		Month: "month",
		M0:    2.5,
		M0Yoy: 3.5,
		M0Mom: 4.5,
		M1:    5.5,
		M1Yoy: 6.5,
		M1Mom: 7.5,
		M2:    8.5,
		M2Yoy: 9.5,
		M2Mom: 10.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestCNMonthlyMoneySupplyAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.CNMonthlyMoneySupply(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestCNMonthlyMoneySupplyWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.CNMonthlyMoneySupply(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestCNMonthlyMoneySupplyAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.CNMonthlyMoneySupply(context.Background(), &CNMonthlyMoneySupplyParams{
		Month:      "202003",
		StartMonth: "202001",
		EndMonth:   "202003",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"m":       "202003",
		"start_m": "202001",
		"end_m":   "202003",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestCNMonthlyMoneySupplyInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *CNMonthlyMoneySupplyParams
	}{
		{"unknown field", &CNMonthlyMoneySupplyParams{Month: "202003", Fields: []string{CNMonthlyMoneySupplyFieldMonth, "gross_margin"}}},
		{"empty field", &CNMonthlyMoneySupplyParams{Month: "202003", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNMonthlyMoneySupply(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNMonthlyMoneySupplyInvalidRequestOption(t *testing.T) {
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

	params := &CNMonthlyMoneySupplyParams{
		Month: "202003",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNMonthlyMoneySupply(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNMonthlyMoneySupplyDoesNotPaginate(t *testing.T) {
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

	if _, err := api.CNMonthlyMoneySupply(context.Background(), &CNMonthlyMoneySupplyParams{
		Month: "202003",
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

func TestCNMonthlyMoneySupplyDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","m0"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.CNMonthlyMoneySupply(context.Background(), &CNMonthlyMoneySupplyParams{
		Month: "202003",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestCNMonthlyMoneySupplyParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params CNMonthlyMoneySupplyParams
		want   string
	}{
		{
			name: "every parameter",
			params: CNMonthlyMoneySupplyParams{
				Month:      "202003",
				StartMonth: "202001",
				EndMonth:   "202003",
			},
			want: `{"m":"202003","start_m":"202001","end_m":"202003"}`,
		},
		{
			name:   "no parameter",
			params: CNMonthlyMoneySupplyParams{},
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
