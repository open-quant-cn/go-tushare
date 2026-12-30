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

func TestCNPPI(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","ppi_yoy","ppi_mom","ppi_accu"],"items":[["202005",-3.7,-0.4,-1.7],["202004",-3.1,-1.3,-1.2]]}}`))
	})

	items, err := api.CNPPI(context.Background(), &CNPPIParams{
		Month: "202005",
		Fields: []string{
			CNPPIFieldMonth,
			CNPPIFieldPpiYoy,
			CNPPIFieldPpiMom,
			CNPPIFieldPpiAccu,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cn_ppi" {
		t.Fatalf("expected api_name %q, got %v", "cn_ppi", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "month,ppi_yoy,ppi_mom,ppi_accu" {
		t.Fatalf("expected fields %q, got %v", "month,ppi_yoy,ppi_mom,ppi_accu", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["m"]; got != "202005" {
		t.Fatalf("expected m %q, got %v", "202005", got)
	}

	if _, ok := params["start_m"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Month != "202005" {
		t.Errorf("expected month %q, got %q", "202005", first.Month)
	}
	if first.PpiYoy != -3.7 {
		t.Errorf("expected ppi_yoy %v, got %v", -3.7, first.PpiYoy)
	}
	if first.PpiMom != -0.4 {
		t.Errorf("expected ppi_mom %v, got %v", -0.4, first.PpiMom)
	}
	if first.PpiAccu != -1.7 {
		t.Errorf("expected ppi_accu %v, got %v", -1.7, first.PpiAccu)
	}

	second := items[1]
	if second.Month != "202004" {
		t.Errorf("expected month %q, got %q", "202004", second.Month)
	}
	if second.PpiYoy != -3.1 {
		t.Errorf("expected ppi_yoy %v, got %v", -3.1, second.PpiYoy)
	}
	if second.PpiMom != -1.3 {
		t.Errorf("expected ppi_mom %v, got %v", -1.3, second.PpiMom)
	}
	if second.PpiAccu != -1.2 {
		t.Errorf("expected ppi_accu %v, got %v", -1.2, second.PpiAccu)
	}
}

func TestCNPPIAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["month","ppi_yoy","ppi_mp_yoy","ppi_mp_qm_yoy","ppi_mp_rm_yoy","ppi_mp_p_yoy","ppi_cg_yoy","ppi_cg_f_yoy","ppi_cg_c_yoy","ppi_cg_adu_yoy","ppi_cg_dcg_yoy","ppi_mom","ppi_mp_mom","ppi_mp_qm_mom","ppi_mp_rm_mom","ppi_mp_p_mom","ppi_cg_mom","ppi_cg_f_mom","ppi_cg_c_mom","ppi_cg_adu_mom","ppi_cg_dcg_mom","ppi_accu","ppi_mp_accu","ppi_mp_qm_accu","ppi_mp_rm_accu","ppi_mp_p_accu","ppi_cg_accu","ppi_cg_f_accu","ppi_cg_c_accu","ppi_cg_adu_accu","ppi_cg_dcg_accu"],"items":[["month",2.5,3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,24.5,25.5,26.5,27.5,28.5,29.5,30.5,31.5]]}}`))
	})

	items, err := api.CNPPI(context.Background(), &CNPPIParams{
		Month:  "202005",
		Fields: CnppiFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "month,ppi_yoy,ppi_mp_yoy,ppi_mp_qm_yoy,ppi_mp_rm_yoy,ppi_mp_p_yoy,ppi_cg_yoy,ppi_cg_f_yoy,ppi_cg_c_yoy,ppi_cg_adu_yoy,ppi_cg_dcg_yoy,ppi_mom,ppi_mp_mom,ppi_mp_qm_mom,ppi_mp_rm_mom,ppi_mp_p_mom,ppi_cg_mom,ppi_cg_f_mom,ppi_cg_c_mom,ppi_cg_adu_mom,ppi_cg_dcg_mom,ppi_accu,ppi_mp_accu,ppi_mp_qm_accu,ppi_mp_rm_accu,ppi_mp_p_accu,ppi_cg_accu,ppi_cg_f_accu,ppi_cg_c_accu,ppi_cg_adu_accu,ppi_cg_dcg_accu"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &CNPPIItem{
		Month:        "month",
		PpiYoy:       2.5,
		PpiMpYoy:     3.5,
		PpiMpQmYoy:   4.5,
		PpiMpRmYoy:   5.5,
		PpiMpPYoy:    6.5,
		PpiCgYoy:     7.5,
		PpiCgFYoy:    8.5,
		PpiCgCYoy:    9.5,
		PpiCgAduYoy:  10.5,
		PpiCgDcgYoy:  11.5,
		PpiMom:       12.5,
		PpiMpMom:     13.5,
		PpiMpQmMom:   14.5,
		PpiMpRmMom:   15.5,
		PpiMpPMom:    16.5,
		PpiCgMom:     17.5,
		PpiCgFMom:    18.5,
		PpiCgCMom:    19.5,
		PpiCgAduMom:  20.5,
		PpiCgDcgMom:  21.5,
		PpiAccu:      22.5,
		PpiMpAccu:    23.5,
		PpiMpQmAccu:  24.5,
		PpiMpRmAccu:  25.5,
		PpiMpPAccu:   26.5,
		PpiCgAccu:    27.5,
		PpiCgFAccu:   28.5,
		PpiCgCAccu:   29.5,
		PpiCgAduAccu: 30.5,
		PpiCgDcgAccu: 31.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestCNPPIAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.CNPPI(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestCNPPIWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.CNPPI(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestCNPPIAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.CNPPI(context.Background(), &CNPPIParams{
		Month:      "202005",
		StartMonth: "202001",
		EndMonth:   "202005",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"m":       "202005",
		"start_m": "202001",
		"end_m":   "202005",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestCNPPIInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *CNPPIParams
	}{
		{"unknown field", &CNPPIParams{Month: "202005", Fields: []string{CNPPIFieldMonth, "gross_margin"}}},
		{"empty field", &CNPPIParams{Month: "202005", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNPPI(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNPPIInvalidRequestOption(t *testing.T) {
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

	params := &CNPPIParams{
		Month: "202005",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.CNPPI(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestCNPPIDoesNotPaginate(t *testing.T) {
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

	if _, err := api.CNPPI(context.Background(), &CNPPIParams{
		Month: "202005",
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

func TestCNPPIDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ppi_yoy"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.CNPPI(context.Background(), &CNPPIParams{
		Month: "202005",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestCNPPIParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params CNPPIParams
		want   string
	}{
		{
			name: "every parameter",
			params: CNPPIParams{
				Month:      "202005",
				StartMonth: "202001",
				EndMonth:   "202005",
			},
			want: `{"m":"202005","start_m":"202001","end_m":"202005"}`,
		},
		{
			name:   "no parameter",
			params: CNPPIParams{},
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
