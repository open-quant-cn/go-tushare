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

func TestStockManagers(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","name","title"],"items":[["600000.SH","20190604","张三","董事长"],["600000.SH","20190309","李四","总经理"]]}}`))
	})

	items, err := api.Managers(context.Background(), &StockManagersParams{
		TSCode: "600000.SH",
		Fields: []string{StockManagersFieldTSCode, StockManagersFieldAnnDate, StockManagersFieldName, StockManagersFieldTitle},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stk_managers" {
		t.Fatalf("expected api_name %q, got %v", "stk_managers", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,name,title" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,name,title", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "600000.SH" {
		t.Fatalf("expected ts_code %q, got %v", "600000.SH", got)
	}

	if _, ok := params["ann_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.AnnDate != "20190604" {
		t.Errorf("expected ann_date %q, got %q", "20190604", first.AnnDate)
	}
	if first.Name != "张三" {
		t.Errorf("expected name %q, got %q", "张三", first.Name)
	}
	if first.Title != "董事长" {
		t.Errorf("expected title %q, got %q", "董事长", first.Title)
	}

	second := items[1]
	if second.AnnDate != "20190309" {
		t.Errorf("expected ann_date %q, got %q", "20190309", second.AnnDate)
	}
	if second.Title != "总经理" {
		t.Errorf("expected title %q, got %q", "总经理", second.Title)
	}
}

func TestStockManagersAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","name","gender","lev","title","edu","national","birthday","begin_date","end_date","resume"],"items":[["600000.SH","20190604","张三","M","1","董事长","硕士","中国","1961","20180815","20190604","曾任本公司总经理"],["000002.SZ","20190307","李四","F","2","董事","本科","新加坡","196802","20181025",null,null]]}}`))
	})

	items, err := api.Managers(context.Background(), &StockManagersParams{
		Fields: StockManagersFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,name,gender,lev,title,edu,national,birthday,begin_date,end_date,resume"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.AnnDate != "20190604" {
		t.Errorf("expected ann_date %q, got %q", "20190604", first.AnnDate)
	}
	if first.Name != "张三" {
		t.Errorf("expected name %q, got %q", "张三", first.Name)
	}
	if first.Gender != "M" {
		t.Errorf("expected gender %q, got %q", "M", first.Gender)
	}
	if first.Lev != "1" {
		t.Errorf("expected lev %q, got %q", "1", first.Lev)
	}
	if first.Title != "董事长" {
		t.Errorf("expected title %q, got %q", "董事长", first.Title)
	}
	if first.Edu != "硕士" {
		t.Errorf("expected edu %q, got %q", "硕士", first.Edu)
	}
	if first.National != "中国" {
		t.Errorf("expected national %q, got %q", "中国", first.National)
	}
	if first.Birthday != "1961" {
		t.Errorf("expected birthday %q, got %q", "1961", first.Birthday)
	}
	if first.BeginDate != "20180815" {
		t.Errorf("expected begin_date %q, got %q", "20180815", first.BeginDate)
	}
	if first.EndDate != "20190604" {
		t.Errorf("expected end_date %q, got %q", "20190604", first.EndDate)
	}
	if first.Resume != "曾任本公司总经理" {
		t.Errorf("expected resume %q, got %q", "曾任本公司总经理", first.Resume)
	}

	second := items[1]
	if second.National != "新加坡" {
		t.Errorf("expected national %q, got %q", "新加坡", second.National)
	}
	if second.Birthday != "196802" {
		t.Errorf("expected birthday %q, got %q", "196802", second.Birthday)
	}
	if second.EndDate != "" {
		t.Errorf("expected an empty end_date, got %q", second.EndDate)
	}
	if second.Resume != "" {
		t.Errorf("expected an empty resume, got %q", second.Resume)
	}
}

func TestStockManagersAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.Managers(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockManagersWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.Managers(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockManagersAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.Managers(context.Background(), &StockManagersParams{
		TSCode:    "600000.SH,000002.SZ",
		AnnDate:   "20190604",
		StartDate: "20180101",
		EndDate:   "20181231",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH,000002.SZ",
		"ann_date":   "20190604",
		"start_date": "20180101",
		"end_date":   "20181231",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockManagersInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockManagersParams
	}{
		{"ts_code without suffix", &StockManagersParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockManagersParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockManagersParams{TSCode: "600000.SH, 000002.SZ"}},
		{"ann_date with dashes", &StockManagersParams{AnnDate: "2019-06-04"}},
		{"ann_date out of the calendar", &StockManagersParams{AnnDate: "20190631"}},
		{"start_date with seven digits", &StockManagersParams{StartDate: "2018011"}},
		{"end_date with a time", &StockManagersParams{EndDate: "20181231 00:00:00"}},
		{"end_date out of the calendar", &StockManagersParams{EndDate: "20181301"}},
		{"unknown field", &StockManagersParams{Fields: []string{StockManagersFieldName, "salary"}}},
		{"empty field", &StockManagersParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.Managers(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockManagersInvalidRequestOption(t *testing.T) {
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
			if _, err := api.Managers(context.Background(), nil, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockManagersDoesNotPaginate(t *testing.T) {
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

	if _, err := api.Managers(context.Background(), nil, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockManagersDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date"],"items":[["600000.SH",20190604]]}}`))
	})

	items, err := api.Managers(context.Background(), nil)
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockManagersParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockManagersParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockManagersParams{
				TSCode:    "600000.SH",
				AnnDate:   "20190604",
				StartDate: "20180101",
				EndDate:   "20181231",
				Fields:    []string{StockManagersFieldName, StockManagersFieldTitle},
			},
			want: `{"ts_code":"600000.SH","ann_date":"20190604","start_date":"20180101","end_date":"20181231"}`,
		},
		{
			name:   "no parameter",
			params: StockManagersParams{},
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
