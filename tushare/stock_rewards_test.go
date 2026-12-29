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

func TestStockRewards(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","name","title"],"items":[["600000.SH","20190808","20190630","张三","董事长"],["600000.SH","20190808","20190630","李四","董事,行长"]]}}`))
	})

	items, err := api.Rewards(context.Background(), &StockRewardsParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockRewardsFieldTSCode,
			StockRewardsFieldAnnDate,
			StockRewardsFieldEndDate,
			StockRewardsFieldName,
			StockRewardsFieldTitle,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stk_rewards" {
		t.Fatalf("expected api_name %q, got %v", "stk_rewards", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,end_date,name,title" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,end_date,name,title", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "600000.SH" {
		t.Fatalf("expected ts_code %q, got %v", "600000.SH", got)
	}

	if _, ok := params["end_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.AnnDate != "20190808" {
		t.Errorf("expected ann_date %q, got %q", "20190808", first.AnnDate)
	}
	if first.EndDate != "20190630" {
		t.Errorf("expected end_date %q, got %q", "20190630", first.EndDate)
	}
	if first.Name != "张三" {
		t.Errorf("expected name %q, got %q", "张三", first.Name)
	}
	if first.Title != "董事长" {
		t.Errorf("expected title %q, got %q", "董事长", first.Title)
	}

	second := items[1]
	if second.Name != "李四" {
		t.Errorf("expected name %q, got %q", "李四", second.Name)
	}
	if second.Title != "董事,行长" {
		t.Errorf("expected title %q, got %q", "董事,行长", second.Title)
	}
}

func TestStockRewardsAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","name","title","reward","hold_vol"],"items":[["600000.SH","20190808","20190630","张三","董事长",1200000.5,0.0],["600000.SH","20190808","20190630","李四","董事,行长",null,4104.0]]}}`))
	})

	items, err := api.Rewards(context.Background(), &StockRewardsParams{
		TSCode: "600000.SH",
		Fields: stockRewardsFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,end_date,name,title,reward,hold_vol"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Name != "张三" {
		t.Errorf("expected name %q, got %q", "张三", first.Name)
	}
	if first.Reward != 1200000.5 {
		t.Errorf("expected reward %v, got %v", 1200000.5, first.Reward)
	}
	if first.HoldVol != 0 {
		t.Errorf("expected hold_vol %v, got %v", 0.0, first.HoldVol)
	}

	second := items[1]
	if second.Title != "董事,行长" {
		t.Errorf("expected title %q, got %q", "董事,行长", second.Title)
	}
	if second.Reward != 0 {
		t.Errorf("expected an empty reward, got %v", second.Reward)
	}
	if second.HoldVol != 4104 {
		t.Errorf("expected hold_vol %v, got %v", 4104.0, second.HoldVol)
	}
}

func TestStockRewardsAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.Rewards(context.Background(), &StockRewardsParams{TSCode: "600000.SH"})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockRewardsWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.Rewards(context.Background(), &StockRewardsParams{TSCode: "600000.SH"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockRewardsAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.Rewards(context.Background(), &StockRewardsParams{
		TSCode:  "600000.SH,000002.SZ",
		EndDate: "20190630",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":  "600000.SH,000002.SZ",
		"end_date": "20190630",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockRewardsInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockRewardsParams
	}{
		{"missing ts_code", nil},
		{"empty ts_code", &StockRewardsParams{}},
		{"ts_code without suffix", &StockRewardsParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockRewardsParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockRewardsParams{TSCode: "600000.SH, 000002.SZ"}},
		{"end_date with dashes", &StockRewardsParams{TSCode: "600000.SH", EndDate: "2019-06-30"}},
		{"end_date out of the calendar", &StockRewardsParams{TSCode: "600000.SH", EndDate: "20190631"}},
		{"unknown field", &StockRewardsParams{TSCode: "600000.SH", Fields: []string{StockRewardsFieldName, "salary"}}},
		{"empty field", &StockRewardsParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.Rewards(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockRewardsInvalidRequestOption(t *testing.T) {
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
			if _, err := api.Rewards(context.Background(), &StockRewardsParams{TSCode: "600000.SH"}, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockRewardsDoesNotPaginate(t *testing.T) {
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

	if _, err := api.Rewards(context.Background(), &StockRewardsParams{TSCode: "600000.SH"}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockRewardsDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","reward"],"items":[["600000.SH","many"]]}}`))
	})

	items, err := api.Rewards(context.Background(), &StockRewardsParams{TSCode: "600000.SH"})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockRewardsParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockRewardsParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockRewardsParams{
				TSCode:  "600000.SH",
				EndDate: "20190630",
				Fields:  []string{StockRewardsFieldName, StockRewardsFieldReward},
			},
			want: `{"ts_code":"600000.SH","end_date":"20190630"}`,
		},
		{
			name:   "no parameter",
			params: StockRewardsParams{},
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
