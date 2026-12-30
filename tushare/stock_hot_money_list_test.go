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

func TestStockHotMoneyList(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["name","desc","orgs"],"items":[["章盟主","江浙地区元老级顶级游资之一","海通证券股份有限公司杭州解放路证券营业部"],["炒股养家","目前资金量极大，对市场和个股都有独到的理解力","浙商证券股份有限公司绍兴解放北路证券营业部"]]}}`))
	})

	items, err := api.HotMoneyList(context.Background(), &StockHotMoneyListParams{
		Name: "章盟主",
		Fields: []string{
			StockHotMoneyListFieldName,
			StockHotMoneyListFieldDesc,
			StockHotMoneyListFieldOrgs,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "hm_list" {
		t.Fatalf("expected api_name %q, got %v", "hm_list", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "name,desc,orgs" {
		t.Fatalf("expected fields %q, got %v", "name,desc,orgs", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["name"]; got != "章盟主" {
		t.Fatalf("expected name %q, got %v", "章盟主", got)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Name != "章盟主" {
		t.Errorf("expected name %q, got %q", "章盟主", first.Name)
	}
	if first.Desc != "江浙地区元老级顶级游资之一" {
		t.Errorf("expected desc %q, got %q", "江浙地区元老级顶级游资之一", first.Desc)
	}
	if first.Orgs != "海通证券股份有限公司杭州解放路证券营业部" {
		t.Errorf("expected orgs %q, got %q", "海通证券股份有限公司杭州解放路证券营业部", first.Orgs)
	}

	second := items[1]
	if second.Name != "炒股养家" {
		t.Errorf("expected name %q, got %q", "炒股养家", second.Name)
	}
	if second.Desc != "目前资金量极大，对市场和个股都有独到的理解力" {
		t.Errorf("expected desc %q, got %q", "目前资金量极大，对市场和个股都有独到的理解力", second.Desc)
	}
	if second.Orgs != "浙商证券股份有限公司绍兴解放北路证券营业部" {
		t.Errorf("expected orgs %q, got %q", "浙商证券股份有限公司绍兴解放北路证券营业部", second.Orgs)
	}
}

func TestStockHotMoneyListAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["name","desc","orgs"],"items":[["name","desc","orgs"]]}}`))
	})

	items, err := api.HotMoneyList(context.Background(), &StockHotMoneyListParams{
		Name:   "章盟主",
		Fields: StockHotMoneyListFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "name,desc,orgs"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockHotMoneyListItem{
		Name: "name",
		Desc: "desc",
		Orgs: "orgs",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockHotMoneyListAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.HotMoneyList(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockHotMoneyListWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.HotMoneyList(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockHotMoneyListAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.HotMoneyList(context.Background(), &StockHotMoneyListParams{
		Name: "章盟主",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"name": "章盟主",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockHotMoneyListInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockHotMoneyListParams
	}{
		{"unknown field", &StockHotMoneyListParams{Name: "章盟主", Fields: []string{StockHotMoneyListFieldName, "gross_margin"}}},
		{"empty field", &StockHotMoneyListParams{Name: "章盟主", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HotMoneyList(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockHotMoneyListInvalidRequestOption(t *testing.T) {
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

	params := &StockHotMoneyListParams{
		Name: "章盟主",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.HotMoneyList(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockHotMoneyListDoesNotPaginate(t *testing.T) {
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

	if _, err := api.HotMoneyList(context.Background(), &StockHotMoneyListParams{
		Name: "章盟主",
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

func TestStockHotMoneyListDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.HotMoneyList(context.Background(), &StockHotMoneyListParams{
		Name: "章盟主",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockHotMoneyListParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockHotMoneyListParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockHotMoneyListParams{
				Name: "章盟主",
			},
			want: `{"name":"章盟主"}`,
		},
		{
			name:   "no parameter",
			params: StockHotMoneyListParams{},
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
