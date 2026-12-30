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

func TestIndexDailyWeightCI(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","con_code","trade_date","index_type","weight"],"items":[["CI005001.CI","000059.SZ","20261109","l1",0.006038],["CI005001.CI","000096.SZ","20261109","l1",0.002926]]}}`))
	})

	items, err := api.DailyWeightCI(context.Background(), &IndexDailyWeightCIParams{
		TSCode: "CI005001.CI",
		Fields: []string{
			IndexDailyWeightCIFieldTSCode,
			IndexDailyWeightCIFieldConCode,
			IndexDailyWeightCIFieldTradeDate,
			IndexDailyWeightCIFieldIndexType,
			IndexDailyWeightCIFieldWeight,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "ci_index_weight_d" {
		t.Fatalf("expected api_name %q, got %v", "ci_index_weight_d", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,con_code,trade_date,index_type,weight" {
		t.Fatalf("expected fields %q, got %v", "ts_code,con_code,trade_date,index_type,weight", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "CI005001.CI" {
		t.Fatalf("expected ts_code %q, got %v", "CI005001.CI", got)
	}

	if _, ok := params["con_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "CI005001.CI" {
		t.Errorf("expected ts_code %q, got %q", "CI005001.CI", first.TSCode)
	}
	if first.ConCode != "000059.SZ" {
		t.Errorf("expected con_code %q, got %q", "000059.SZ", first.ConCode)
	}
	if first.TradeDate != "20261109" {
		t.Errorf("expected trade_date %q, got %q", "20261109", first.TradeDate)
	}
	if first.IndexType != "l1" {
		t.Errorf("expected index_type %q, got %q", "l1", first.IndexType)
	}
	if first.Weight != 0.006038 {
		t.Errorf("expected weight %v, got %v", 0.006038, first.Weight)
	}

	second := items[1]
	if second.TSCode != "CI005001.CI" {
		t.Errorf("expected ts_code %q, got %q", "CI005001.CI", second.TSCode)
	}
	if second.ConCode != "000096.SZ" {
		t.Errorf("expected con_code %q, got %q", "000096.SZ", second.ConCode)
	}
	if second.TradeDate != "20261109" {
		t.Errorf("expected trade_date %q, got %q", "20261109", second.TradeDate)
	}
	if second.IndexType != "l1" {
		t.Errorf("expected index_type %q, got %q", "l1", second.IndexType)
	}
	if second.Weight != 0.002926 {
		t.Errorf("expected weight %v, got %v", 0.002926, second.Weight)
	}
}

func TestIndexDailyWeightCIAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","con_code","trade_date","index_type","weight"],"items":[["ts_code","con_code","trade_date","index_type",5.5]]}}`))
	})

	items, err := api.DailyWeightCI(context.Background(), &IndexDailyWeightCIParams{
		TSCode: "CI005001.CI",
		Fields: IndexDailyWeightCIFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,con_code,trade_date,index_type,weight"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &IndexDailyWeightCIItem{
		TSCode:    "ts_code",
		ConCode:   "con_code",
		TradeDate: "trade_date",
		IndexType: "index_type",
		Weight:    5.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestIndexDailyWeightCIAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyWeightCI(context.Background(), &IndexDailyWeightCIParams{
		TSCode: "CI005001.CI",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexDailyWeightCIWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyWeightCI(context.Background(), &IndexDailyWeightCIParams{
		TSCode: "CI005001.CI",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexDailyWeightCIAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyWeightCI(context.Background(), &IndexDailyWeightCIParams{
		TSCode:    "CI005001.CI",
		ConCode:   "000059.SZ",
		IndexType: IndexDailyWeightCIIndexTypeL1,
		TradeDate: "20261109",
		StartDate: "20261105",
		EndDate:   "20261109",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "CI005001.CI",
		"con_code":   "000059.SZ",
		"index_type": "l1",
		"trade_date": "20261109",
		"start_date": "20261105",
		"end_date":   "20261109",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexDailyWeightCIInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexDailyWeightCIParams
	}{
		{"no parameter", nil},
		{"con_code without suffix", &IndexDailyWeightCIParams{TSCode: "CI005001.CI", ConCode: "600000"}},
		{"con_code with an unknown suffix", &IndexDailyWeightCIParams{TSCode: "CI005001.CI", ConCode: "600000.HK"}},
		{"con_code with a space", &IndexDailyWeightCIParams{TSCode: "CI005001.CI", ConCode: "600000.SH, 600036.SH"}},
		{"unknown index_type", &IndexDailyWeightCIParams{TSCode: "CI005001.CI", IndexType: "l4"}},
		{"trade_date with dashes", &IndexDailyWeightCIParams{TSCode: "CI005001.CI", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &IndexDailyWeightCIParams{TSCode: "CI005001.CI", TradeDate: "20180532"}},
		{"start_date with dashes", &IndexDailyWeightCIParams{TSCode: "CI005001.CI", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &IndexDailyWeightCIParams{TSCode: "CI005001.CI", StartDate: "20180532"}},
		{"end_date with dashes", &IndexDailyWeightCIParams{TSCode: "CI005001.CI", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &IndexDailyWeightCIParams{TSCode: "CI005001.CI", EndDate: "20180532"}},
		{"unknown field", &IndexDailyWeightCIParams{TSCode: "CI005001.CI", Fields: []string{IndexDailyWeightCIFieldTSCode, "gross_margin"}}},
		{"empty field", &IndexDailyWeightCIParams{TSCode: "CI005001.CI", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyWeightCI(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexDailyWeightCIInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &IndexDailyWeightCIParams{
		TSCode: "CI005001.CI",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyWeightCI(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexDailyWeightCIDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.DailyWeightCI(context.Background(), &IndexDailyWeightCIParams{
		TSCode: "CI005001.CI",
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

func TestIndexDailyWeightCIDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","weight"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyWeightCI(context.Background(), &IndexDailyWeightCIParams{
		TSCode: "CI005001.CI",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexDailyWeightCIParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexDailyWeightCIParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexDailyWeightCIParams{
				TSCode:    "CI005001.CI",
				ConCode:   "000059.SZ",
				IndexType: IndexDailyWeightCIIndexTypeL1,
				TradeDate: "20261109",
				StartDate: "20261105",
				EndDate:   "20261109",
			},
			want: `{"ts_code":"CI005001.CI","con_code":"000059.SZ","index_type":"l1","trade_date":"20261109","start_date":"20261105","end_date":"20261109"}`,
		},
		{
			name:   "no parameter",
			params: IndexDailyWeightCIParams{},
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
