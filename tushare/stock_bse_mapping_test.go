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

func TestStockBSEMapping(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["name","n_code"],"items":[["样例股份","920001.BJ"],["样例科技","920002.BJ"]]}}`))
	})

	items, err := api.BSEMapping(context.Background(), &StockBSEMappingParams{
		OCode:  "830001.BJ",
		Fields: []string{StockBSEMappingFieldName, StockBSEMappingFieldNCode},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "bse_mapping" {
		t.Fatalf("expected api_name %q, got %v", "bse_mapping", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "name,n_code" {
		t.Fatalf("expected fields %q, got %v", "name,n_code", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["o_code"]; got != "830001.BJ" {
		t.Fatalf("expected o_code %q, got %v", "830001.BJ", got)
	}

	if _, ok := params["n_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Name != "样例股份" {
		t.Errorf("expected name %q, got %q", "样例股份", first.Name)
	}
	if first.NCode != "920001.BJ" {
		t.Errorf("expected n_code %q, got %q", "920001.BJ", first.NCode)
	}

	second := items[1]
	if second.Name != "样例科技" {
		t.Errorf("expected name %q, got %q", "样例科技", second.Name)
	}
	if second.NCode != "920002.BJ" {
		t.Errorf("expected n_code %q, got %q", "920002.BJ", second.NCode)
	}
}

func TestStockBSEMappingAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["name","o_code","n_code","list_date"],"items":[["样例股份","830001.BJ","920001.BJ","20200727"],["样例科技","830002.BJ","920002.BJ","20210601"]]}}`))
	})

	items, err := api.BSEMapping(context.Background(), &StockBSEMappingParams{
		Fields: StockBSEMappingFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "name,o_code,n_code,list_date"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	want := &StockBSEMappingItem{
		Name:     "样例股份",
		OCode:    "830001.BJ",
		NCode:    "920001.BJ",
		ListDate: "20200727",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}

	if items[1].ListDate != "20210601" {
		t.Errorf("expected list_date %q, got %q", "20210601", items[1].ListDate)
	}
}

func TestStockBSEMappingAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.BSEMapping(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockBSEMappingWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.BSEMapping(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockBSEMappingAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.BSEMapping(context.Background(), &StockBSEMappingParams{
		OCode: "830001.BJ",
		NCode: "920001.BJ",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"o_code": "830001.BJ",
		"n_code": "920001.BJ",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockBSEMappingInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockBSEMappingParams
	}{
		{"o_code without suffix", &StockBSEMappingParams{OCode: "830001"}},
		{"o_code with another exchange suffix", &StockBSEMappingParams{OCode: "830001.SH"}},
		{"o_code with a space", &StockBSEMappingParams{OCode: "830001.BJ, 830002.BJ"}},
		{"n_code without suffix", &StockBSEMappingParams{NCode: "920001"}},
		{"n_code with another exchange suffix", &StockBSEMappingParams{NCode: "920001.SZ"}},
		{"n_code with a space", &StockBSEMappingParams{NCode: "920001.BJ, 920002.BJ"}},
		{"unknown field", &StockBSEMappingParams{Fields: []string{StockBSEMappingFieldName, "ts_code"}}},
		{"empty field", &StockBSEMappingParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.BSEMapping(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockBSEMappingInvalidRequestOption(t *testing.T) {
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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.BSEMapping(context.Background(), nil, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockBSEMappingDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["n_code"],"items":[["920001.BJ"]],"has_more":true}}`))
	})

	if _, err := api.BSEMapping(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockBSEMappingDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["name","list_date"],"items":[["样例股份",20200727]]}}`))
	})

	items, err := api.BSEMapping(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockBSEMappingParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockBSEMappingParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockBSEMappingParams{
				OCode:  "830001.BJ",
				NCode:  "920001.BJ",
				Fields: []string{StockBSEMappingFieldName, StockBSEMappingFieldListDate},
			},
			want: `{"o_code":"830001.BJ","n_code":"920001.BJ"}`,
		},
		{
			name:   "no parameter",
			params: StockBSEMappingParams{},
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

func TestStockBSEMappingAllCodes(t *testing.T) {
	tests := []struct {
		name   string
		params *StockBSEMappingParams
	}{
		{"nil params", nil},
		{"empty params", &StockBSEMappingParams{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body map[string]any

			api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("unexpected error: %v", err)
				}

				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["name","o_code","n_code","list_date"],"items":[["样例股份","830001.BJ","920001.BJ","20200727"],["样例科技","830002.BJ","920002.BJ","20210601"]]}}`))
			})

			items, err := api.BSEMapping(context.Background(), tt.params)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if _, ok := body["fields"]; ok {
				t.Fatalf("expected no fields parameter, got %v", body["fields"])
			}

			params, ok := body["params"].(map[string]any)
			if !ok {
				t.Fatalf("expected a params object, got %v", body["params"])
			}
			if len(params) != 0 {
				t.Fatalf("expected an empty params object, got %v", params)
			}

			want := StockBSEMappingList{
				{Name: "样例股份", OCode: "830001.BJ", NCode: "920001.BJ", ListDate: "20200727"},
				{Name: "样例科技", OCode: "830002.BJ", NCode: "920002.BJ", ListDate: "20210601"},
			}
			if !reflect.DeepEqual(items, want) {
				t.Fatalf("expected items %+v, got %+v", want, items)
			}
		})
	}
}
