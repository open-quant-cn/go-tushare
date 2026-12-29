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

func TestCNCPI(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","nt_val","nt_yoy","nt_mom","nt_accu","town_val","town_yoy","town_mom","town_accu","cnt_val","cnt_yoy","cnt_mom","cnt_accu"],"items":[["201903",102.3,2.3,-0.4,101.8,102.3,2.3,-0.4,101.9,102.3,2.3,-0.3,101.8],["201902",101.5,1.5,1.0,101.6,101.5,1.5,1.0,101.6,101.4,1.4,0.9,101.5]]}}`))
	})

	items, err := api.CNCPI(context.Background(), &CNCPIParams{
		Month: "201903",
		Fields: []string{
			CNCPIFieldMonth,
			CNCPIFieldNtVal,
			CNCPIFieldNtYoy,
			CNCPIFieldNtMom,
			CNCPIFieldNtAccu,
			CNCPIFieldTownVal,
			CNCPIFieldTownYoy,
			CNCPIFieldTownMom,
			CNCPIFieldTownAccu,
			CNCPIFieldCntVal,
			CNCPIFieldCntYoy,
			CNCPIFieldCntMom,
			CNCPIFieldCntAccu,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cn_cpi" {
		t.Fatalf("expected api_name %q, got %v", "cn_cpi", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "month,nt_val,nt_yoy,nt_mom,nt_accu,town_val,town_yoy,town_mom,town_accu,cnt_val,cnt_yoy,cnt_mom,cnt_accu" {
		t.Fatalf("expected fields %q, got %v", "month,nt_val,nt_yoy,nt_mom,nt_accu,town_val,town_yoy,town_mom,town_accu,cnt_val,cnt_yoy,cnt_mom,cnt_accu", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["m"]; got != "201903" {
		t.Fatalf("expected m %q, got %v", "201903", got)
	}

	if _, ok := params["start_m"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Month != "201903" {
		t.Errorf("expected month %q, got %q", "201903", first.Month)
	}
	if first.NtVal != 102.3 {
		t.Errorf("expected nt_val %v, got %v", 102.3, first.NtVal)
	}
	if first.NtYoy != 2.3 {
		t.Errorf("expected nt_yoy %v, got %v", 2.3, first.NtYoy)
	}
	if first.NtMom != -0.4 {
		t.Errorf("expected nt_mom %v, got %v", -0.4, first.NtMom)
	}
	if first.NtAccu != 101.8 {
		t.Errorf("expected nt_accu %v, got %v", 101.8, first.NtAccu)
	}
	if first.TownVal != 102.3 {
		t.Errorf("expected town_val %v, got %v", 102.3, first.TownVal)
	}
	if first.TownYoy != 2.3 {
		t.Errorf("expected town_yoy %v, got %v", 2.3, first.TownYoy)
	}
	if first.TownMom != -0.4 {
		t.Errorf("expected town_mom %v, got %v", -0.4, first.TownMom)
	}
	if first.TownAccu != 101.9 {
		t.Errorf("expected town_accu %v, got %v", 101.9, first.TownAccu)
	}
	if first.CntVal != 102.3 {
		t.Errorf("expected cnt_val %v, got %v", 102.3, first.CntVal)
	}
	if first.CntYoy != 2.3 {
		t.Errorf("expected cnt_yoy %v, got %v", 2.3, first.CntYoy)
	}
	if first.CntMom != -0.3 {
		t.Errorf("expected cnt_mom %v, got %v", -0.3, first.CntMom)
	}
	if first.CntAccu != 101.8 {
		t.Errorf("expected cnt_accu %v, got %v", 101.8, first.CntAccu)
	}

	second := items[1]
	if second.Month != "201902" {
		t.Errorf("expected month %q, got %q", "201902", second.Month)
	}
	if second.NtVal != 101.5 {
		t.Errorf("expected nt_val %v, got %v", 101.5, second.NtVal)
	}
	if second.NtYoy != 1.5 {
		t.Errorf("expected nt_yoy %v, got %v", 1.5, second.NtYoy)
	}
	if second.NtMom != 1.0 {
		t.Errorf("expected nt_mom %v, got %v", 1.0, second.NtMom)
	}
	if second.NtAccu != 101.6 {
		t.Errorf("expected nt_accu %v, got %v", 101.6, second.NtAccu)
	}
	if second.TownVal != 101.5 {
		t.Errorf("expected town_val %v, got %v", 101.5, second.TownVal)
	}
	if second.TownYoy != 1.5 {
		t.Errorf("expected town_yoy %v, got %v", 1.5, second.TownYoy)
	}
	if second.TownMom != 1.0 {
		t.Errorf("expected town_mom %v, got %v", 1.0, second.TownMom)
	}
	if second.TownAccu != 101.6 {
		t.Errorf("expected town_accu %v, got %v", 101.6, second.TownAccu)
	}
	if second.CntVal != 101.4 {
		t.Errorf("expected cnt_val %v, got %v", 101.4, second.CntVal)
	}
	if second.CntYoy != 1.4 {
		t.Errorf("expected cnt_yoy %v, got %v", 1.4, second.CntYoy)
	}
	if second.CntMom != 0.9 {
		t.Errorf("expected cnt_mom %v, got %v", 0.9, second.CntMom)
	}
	if second.CntAccu != 101.5 {
		t.Errorf("expected cnt_accu %v, got %v", 101.5, second.CntAccu)
	}
}

func TestCNCPIAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","nt_val","nt_yoy","nt_mom","nt_accu","town_val","town_yoy","town_mom","town_accu","cnt_val","cnt_yoy","cnt_mom","cnt_accu"],"items":[["month",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5]]}}`))
	})

	items, err := api.CNCPI(context.Background(), &CNCPIParams{
		Month:  "201903",
		Fields: cncpiFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "month,nt_val,nt_yoy,nt_mom,nt_accu,town_val,town_yoy,town_mom,town_accu,cnt_val,cnt_yoy,cnt_mom,cnt_accu"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &CNCPIItem{
		Month:    "month",
		NtVal:    2.5,
		NtYoy:    3.5,
		NtMom:    4.5,
		NtAccu:   5.5,
		TownVal:  6.5,
		TownYoy:  7.5,
		TownMom:  8.5,
		TownAccu: 9.5,
		CntVal:   10.5,
		CntYoy:   11.5,
		CntMom:   12.5,
		CntAccu:  13.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestCNCPIAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.CNCPI(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestCNCPIWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.CNCPI(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestCNCPIAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.CNCPI(context.Background(), &CNCPIParams{
		Month:      "201903",
		StartMonth: "201901",
		EndMonth:   "201903",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"m":       "201903",
		"start_m": "201901",
		"end_m":   "201903",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestCNCPIInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *CNCPIParams
	}{
		{"unknown field", &CNCPIParams{Month: "201903", Fields: []string{CNCPIFieldMonth, "gross_margin"}}},
		{"empty field", &CNCPIParams{Month: "201903", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNCPI(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNCPIInvalidRequestOption(t *testing.T) {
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

	params := &CNCPIParams{
		Month: "201903",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNCPI(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNCPIDoesNotPaginate(t *testing.T) {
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

	if _, err := api.CNCPI(context.Background(), &CNCPIParams{
		Month: "201903",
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

func TestCNCPIDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","nt_val"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.CNCPI(context.Background(), &CNCPIParams{
		Month: "201903",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestCNCPIParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params CNCPIParams
		want   string
	}{
		{
			name: "every parameter",
			params: CNCPIParams{
				Month:      "201903",
				StartMonth: "201901",
				EndMonth:   "201903",
			},
			want: `{"m":"201903","start_m":"201901","end_m":"201903"}`,
		},
		{
			name:   "no parameter",
			params: CNCPIParams{},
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
