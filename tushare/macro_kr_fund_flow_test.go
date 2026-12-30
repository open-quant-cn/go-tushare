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

func TestKRFundFlow(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","public_private","total_establishment","total_termination","total_change"],"items":[["20261103","ALL",363493.0,307402.0,56092.0],["20261103","ALL",388884.0,333752.0,55132.0]]}}`))
	})

	items, err := api.KRFundFlow(context.Background(), &KRFundFlowParams{
		TradeDate: "20261103",
		Fields: []string{
			KRFundFlowFieldTradeDate,
			KRFundFlowFieldPublicPrivate,
			KRFundFlowFieldTotalEstablishment,
			KRFundFlowFieldTotalTermination,
			KRFundFlowFieldTotalChange,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_flow_kofia" {
		t.Fatalf("expected api_name %q, got %v", "fund_flow_kofia", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,public_private,total_establishment,total_termination,total_change" {
		t.Fatalf("expected fields %q, got %v", "trade_date,public_private,total_establishment,total_termination,total_change", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20261103" {
		t.Fatalf("expected trade_date %q, got %v", "20261103", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20261103" {
		t.Errorf("expected trade_date %q, got %q", "20261103", first.TradeDate)
	}
	if first.PublicPrivate != "ALL" {
		t.Errorf("expected public_private %q, got %q", "ALL", first.PublicPrivate)
	}
	if first.TotalEstablishment != 363493.0 {
		t.Errorf("expected total_establishment %v, got %v", 363493.0, first.TotalEstablishment)
	}
	if first.TotalTermination != 307402.0 {
		t.Errorf("expected total_termination %v, got %v", 307402.0, first.TotalTermination)
	}
	if first.TotalChange != 56092.0 {
		t.Errorf("expected total_change %v, got %v", 56092.0, first.TotalChange)
	}

	second := items[1]
	if second.TradeDate != "20261103" {
		t.Errorf("expected trade_date %q, got %q", "20261103", second.TradeDate)
	}
	if second.PublicPrivate != "ALL" {
		t.Errorf("expected public_private %q, got %q", "ALL", second.PublicPrivate)
	}
	if second.TotalEstablishment != 388884.0 {
		t.Errorf("expected total_establishment %v, got %v", 388884.0, second.TotalEstablishment)
	}
	if second.TotalTermination != 333752.0 {
		t.Errorf("expected total_termination %v, got %v", 333752.0, second.TotalTermination)
	}
	if second.TotalChange != 55132.0 {
		t.Errorf("expected total_change %v, got %v", 55132.0, second.TotalChange)
	}
}

func TestKRFundFlowAllFields(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","cis_type","public_private","fund_category","etf_included","total_establishment","total_termination","total_change","domestic_establishment","domestic_termination","domestic_change","overseas_establishment","overseas_termination","overseas_change"],"items":[["trade_date","cis_type","public_private","fund_category","etf_included",6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5]]}}`))
	})

	items, err := api.KRFundFlow(context.Background(), &KRFundFlowParams{
		TradeDate: "20261103",
		Fields:    KrFundFlowFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,cis_type,public_private,fund_category,etf_included,total_establishment,total_termination,total_change,domestic_establishment,domestic_termination,domestic_change,overseas_establishment,overseas_termination,overseas_change"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &KRFundFlowItem{
		TradeDate:             "trade_date",
		CisType:               "cis_type",
		PublicPrivate:         "public_private",
		FundCategory:          "fund_category",
		EtfIncluded:           "etf_included",
		TotalEstablishment:    6.5,
		TotalTermination:      7.5,
		TotalChange:           8.5,
		DomesticEstablishment: 9.5,
		DomesticTermination:   10.5,
		DomesticChange:        11.5,
		OverseasEstablishment: 12.5,
		OverseasTermination:   13.5,
		OverseasChange:        14.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestKRFundFlowAPIError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.KRFundFlow(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestKRFundFlowWithoutData(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.KRFundFlow(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestKRFundFlowAllParams(t *testing.T) {
	var body map[string]any

	api := newMacroTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.KRFundFlow(context.Background(), &KRFundFlowParams{
		TradeDate: "20261103",
		StartDate: "20260101",
		EndDate:   "20261103",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20261103",
		"start_date": "20260101",
		"end_date":   "20261103",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestKRFundFlowInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *KRFundFlowParams
	}{
		{"trade_date with dashes", &KRFundFlowParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &KRFundFlowParams{TradeDate: "20180532"}},
		{"start_date with dashes", &KRFundFlowParams{TradeDate: "20261103", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &KRFundFlowParams{TradeDate: "20261103", StartDate: "20180532"}},
		{"end_date with dashes", &KRFundFlowParams{TradeDate: "20261103", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &KRFundFlowParams{TradeDate: "20261103", EndDate: "20180532"}},
		{"unknown field", &KRFundFlowParams{TradeDate: "20261103", Fields: []string{KRFundFlowFieldTradeDate, "gross_margin"}}},
		{"empty field", &KRFundFlowParams{TradeDate: "20261103", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KRFundFlow(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKRFundFlowInvalidRequestOption(t *testing.T) {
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

	params := &KRFundFlowParams{
		TradeDate: "20261103",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.KRFundFlow(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestKRFundFlowDoesNotPaginate(t *testing.T) {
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

	if _, err := api.KRFundFlow(context.Background(), &KRFundFlowParams{
		TradeDate: "20261103",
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

func TestKRFundFlowDecodeError(t *testing.T) {
	api := newMacroTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","total_establishment"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.KRFundFlow(context.Background(), &KRFundFlowParams{
		TradeDate: "20261103",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestKRFundFlowParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params KRFundFlowParams
		want   string
	}{
		{
			name: "every parameter",
			params: KRFundFlowParams{
				TradeDate: "20261103",
				StartDate: "20260101",
				EndDate:   "20261103",
			},
			want: `{"trade_date":"20261103","start_date":"20260101","end_date":"20261103"}`,
		},
		{
			name:   "no parameter",
			params: KRFundFlowParams{},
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
