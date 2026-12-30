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

func TestFundManager(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","name","gender","birth_year","edu","nationality","begin_date","end_date"],"items":[["150018.SZ","20100508","张三","M","1969","硕士","中国","20100507",""],["150018.SZ","20190831","李四","M","","硕士","中国","20190829",""]]}}`))
	})

	items, err := api.Manager(context.Background(), &FundManagerParams{
		TSCode: "150018.SZ",
		Fields: []string{
			FundManagerFieldTSCode,
			FundManagerFieldAnnDate,
			FundManagerFieldName,
			FundManagerFieldGender,
			FundManagerFieldBirthYear,
			FundManagerFieldEdu,
			FundManagerFieldNationality,
			FundManagerFieldBeginDate,
			FundManagerFieldEndDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_manager" {
		t.Fatalf("expected api_name %q, got %v", "fund_manager", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,name,gender,birth_year,edu,nationality,begin_date,end_date" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,name,gender,birth_year,edu,nationality,begin_date,end_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "150018.SZ" {
		t.Fatalf("expected ts_code %q, got %v", "150018.SZ", got)
	}

	if _, ok := params["ann_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "150018.SZ" {
		t.Errorf("expected ts_code %q, got %q", "150018.SZ", first.TSCode)
	}
	if first.AnnDate != "20100508" {
		t.Errorf("expected ann_date %q, got %q", "20100508", first.AnnDate)
	}
	if first.Name != "张三" {
		t.Errorf("expected name %q, got %q", "张三", first.Name)
	}
	if first.Gender != "M" {
		t.Errorf("expected gender %q, got %q", "M", first.Gender)
	}
	if first.BirthYear != "1969" {
		t.Errorf("expected birth_year %q, got %q", "1969", first.BirthYear)
	}
	if first.Edu != "硕士" {
		t.Errorf("expected edu %q, got %q", "硕士", first.Edu)
	}
	if first.Nationality != "中国" {
		t.Errorf("expected nationality %q, got %q", "中国", first.Nationality)
	}
	if first.BeginDate != "20100507" {
		t.Errorf("expected begin_date %q, got %q", "20100507", first.BeginDate)
	}
	if first.EndDate != "" {
		t.Errorf("expected end_date %q, got %q", "", first.EndDate)
	}

	second := items[1]
	if second.TSCode != "150018.SZ" {
		t.Errorf("expected ts_code %q, got %q", "150018.SZ", second.TSCode)
	}
	if second.AnnDate != "20190831" {
		t.Errorf("expected ann_date %q, got %q", "20190831", second.AnnDate)
	}
	if second.Name != "李四" {
		t.Errorf("expected name %q, got %q", "李四", second.Name)
	}
	if second.Gender != "M" {
		t.Errorf("expected gender %q, got %q", "M", second.Gender)
	}
	if second.BirthYear != "" {
		t.Errorf("expected birth_year %q, got %q", "", second.BirthYear)
	}
	if second.Edu != "硕士" {
		t.Errorf("expected edu %q, got %q", "硕士", second.Edu)
	}
	if second.Nationality != "中国" {
		t.Errorf("expected nationality %q, got %q", "中国", second.Nationality)
	}
	if second.BeginDate != "20190829" {
		t.Errorf("expected begin_date %q, got %q", "20190829", second.BeginDate)
	}
	if second.EndDate != "" {
		t.Errorf("expected end_date %q, got %q", "", second.EndDate)
	}
}

func TestFundManagerAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","name","gender","birth_year","edu","nationality","begin_date","end_date","resume"],"items":[["ts_code","ann_date","name","gender","birth_year","edu","nationality","begin_date","end_date","resume"]]}}`))
	})

	items, err := api.Manager(context.Background(), &FundManagerParams{
		TSCode: "150018.SZ",
		Fields: FundManagerFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,name,gender,birth_year,edu,nationality,begin_date,end_date,resume"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundManagerItem{
		TSCode:      "ts_code",
		AnnDate:     "ann_date",
		Name:        "name",
		Gender:      "gender",
		BirthYear:   "birth_year",
		Edu:         "edu",
		Nationality: "nationality",
		BeginDate:   "begin_date",
		EndDate:     "end_date",
		Resume:      "resume",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundManagerAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.Manager(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundManagerWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.Manager(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundManagerAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.Manager(context.Background(), &FundManagerParams{
		TSCode:  "150018.SZ",
		AnnDate: "20100508",
		Name:    "张三",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	delete(params, "limit")
	delete(params, "offset")

	want := map[string]any{
		"ts_code":  "150018.SZ",
		"ann_date": "20100508",
		"name":     "张三",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundManagerInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundManagerParams
	}{
		{"ann_date with dashes", &FundManagerParams{TSCode: "150018.SZ", AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &FundManagerParams{TSCode: "150018.SZ", AnnDate: "20180532"}},
		{"unknown field", &FundManagerParams{TSCode: "150018.SZ", Fields: []string{FundManagerFieldTSCode, "gross_margin"}}},
		{"empty field", &FundManagerParams{TSCode: "150018.SZ", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.Manager(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundManagerInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &FundManagerParams{
		TSCode: "150018.SZ",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.Manager(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundManagerPaginates(t *testing.T) {
	var calls atomic.Int32
	var params []map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = append(params, body.Params)

		writeTestPage(t, w, fundManagerPageSize, calls.Add(1) == 1)
	})

	items, err := api.Manager(context.Background(), &FundManagerParams{
		TSCode: "150018.SZ",
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*fundManagerPageSize {
		t.Fatalf("expected %d items, got %d", 2*fundManagerPageSize, len(items))
	}

	if got := params[0]["limit"]; got != float64(fundManagerPageSize) {
		t.Errorf("expected limit %d on the first page, got %v", fundManagerPageSize, got)
	}
	if _, ok := params[0]["offset"]; ok {
		t.Errorf("expected no offset on the first page, got %v", params[0]["offset"])
	}
	if got := params[1]["offset"]; got != float64(fundManagerPageSize) {
		t.Errorf("expected offset %d on the second page, got %v", fundManagerPageSize, got)
	}
}

func TestFundManagerStopsOnShortPage(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, fundManagerPageSize-1, true)
	})

	items, err := api.Manager(context.Background(), &FundManagerParams{
		TSCode: "150018.SZ",
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	if len(items) != fundManagerPageSize-1 {
		t.Fatalf("expected %d items, got %d", fundManagerPageSize-1, len(items))
	}
}

func TestFundManagerMaxPages(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, fundManagerPageSize, true)
	})

	items, err := api.Manager(context.Background(), &FundManagerParams{
		TSCode: "150018.SZ",
	}, &RequestOption{
		RateLimit: &RateLimitConfig{},
		MaxPages:  2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*fundManagerPageSize {
		t.Fatalf("expected %d items, got %d", 2*fundManagerPageSize, len(items))
	}
}

func TestFundManagerDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.Manager(context.Background(), &FundManagerParams{
		TSCode: "150018.SZ",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundManagerParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundManagerParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundManagerParams{
				TSCode:  "150018.SZ",
				AnnDate: "20100508",
				Name:    "张三",
			},
			want: `{"ts_code":"150018.SZ","ann_date":"20100508","name":"张三"}`,
		},
		{
			name:   "no parameter",
			params: FundManagerParams{},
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
