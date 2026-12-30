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

func TestFundRegistrationApplication(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["title","company","fund_name","type","report_date","status","status_date","report_category","has_license"],"items":[["易方达中证A500ETF","易方达","易方达中证A500ETF","ETF","20261113","接收材料","20261113","申请注册","是"],["天弘中证A500ETF","天弘","天弘中证A500ETF","ETF","20261113","接收材料","20261113","申请注册","是"]]}}`))
	})

	items, err := api.RegistrationApplication(context.Background(), &FundRegistrationApplicationParams{
		Company: "易方达",
		Fields: []string{
			FundRegistrationApplicationFieldTitle,
			FundRegistrationApplicationFieldCompany,
			FundRegistrationApplicationFieldFundName,
			FundRegistrationApplicationFieldType,
			FundRegistrationApplicationFieldReportDate,
			FundRegistrationApplicationFieldStatus,
			FundRegistrationApplicationFieldStatusDate,
			FundRegistrationApplicationFieldReportCategory,
			FundRegistrationApplicationFieldHasLicense,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "csrc_fund_new" {
		t.Fatalf("expected api_name %q, got %v", "csrc_fund_new", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "title,company,fund_name,type,report_date,status,status_date,report_category,has_license" {
		t.Fatalf("expected fields %q, got %v", "title,company,fund_name,type,report_date,status,status_date,report_category,has_license", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["company"]; got != "易方达" {
		t.Fatalf("expected company %q, got %v", "易方达", got)
	}

	if _, ok := params["report_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Title != "易方达中证A500ETF" {
		t.Errorf("expected title %q, got %q", "易方达中证A500ETF", first.Title)
	}
	if first.Company != "易方达" {
		t.Errorf("expected company %q, got %q", "易方达", first.Company)
	}
	if first.FundName != "易方达中证A500ETF" {
		t.Errorf("expected fund_name %q, got %q", "易方达中证A500ETF", first.FundName)
	}
	if first.Type != "ETF" {
		t.Errorf("expected type %q, got %q", "ETF", first.Type)
	}
	if first.ReportDate != "20261113" {
		t.Errorf("expected report_date %q, got %q", "20261113", first.ReportDate)
	}
	if first.Status != "接收材料" {
		t.Errorf("expected status %q, got %q", "接收材料", first.Status)
	}
	if first.StatusDate != "20261113" {
		t.Errorf("expected status_date %q, got %q", "20261113", first.StatusDate)
	}
	if first.ReportCategory != "申请注册" {
		t.Errorf("expected report_category %q, got %q", "申请注册", first.ReportCategory)
	}
	if first.HasLicense != "是" {
		t.Errorf("expected has_license %q, got %q", "是", first.HasLicense)
	}

	second := items[1]
	if second.Title != "天弘中证A500ETF" {
		t.Errorf("expected title %q, got %q", "天弘中证A500ETF", second.Title)
	}
	if second.Company != "天弘" {
		t.Errorf("expected company %q, got %q", "天弘", second.Company)
	}
	if second.FundName != "天弘中证A500ETF" {
		t.Errorf("expected fund_name %q, got %q", "天弘中证A500ETF", second.FundName)
	}
	if second.Type != "ETF" {
		t.Errorf("expected type %q, got %q", "ETF", second.Type)
	}
	if second.ReportDate != "20261113" {
		t.Errorf("expected report_date %q, got %q", "20261113", second.ReportDate)
	}
	if second.Status != "接收材料" {
		t.Errorf("expected status %q, got %q", "接收材料", second.Status)
	}
	if second.StatusDate != "20261113" {
		t.Errorf("expected status_date %q, got %q", "20261113", second.StatusDate)
	}
	if second.ReportCategory != "申请注册" {
		t.Errorf("expected report_category %q, got %q", "申请注册", second.ReportCategory)
	}
	if second.HasLicense != "是" {
		t.Errorf("expected has_license %q, got %q", "是", second.HasLicense)
	}
}

func TestFundRegistrationApplicationAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["title","company","fund_name","type","report_date","status","status_date","report_category","has_license"],"items":[["title","company","fund_name","type","report_date","status","status_date","report_category","has_license"]]}}`))
	})

	items, err := api.RegistrationApplication(context.Background(), &FundRegistrationApplicationParams{
		Company: "易方达",
		Fields:  FundRegistrationApplicationFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "title,company,fund_name,type,report_date,status,status_date,report_category,has_license"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundRegistrationApplicationItem{
		Title:          "title",
		Company:        "company",
		FundName:       "fund_name",
		Type:           "type",
		ReportDate:     "report_date",
		Status:         "status",
		StatusDate:     "status_date",
		ReportCategory: "report_category",
		HasLicense:     "has_license",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundRegistrationApplicationAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.RegistrationApplication(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundRegistrationApplicationWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.RegistrationApplication(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundRegistrationApplicationAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.RegistrationApplication(context.Background(), &FundRegistrationApplicationParams{
		Company:    "易方达",
		ReportDate: "20261113",
		StartDate:  "20260101",
		EndDate:    "20261113",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"company":     "易方达",
		"report_date": "20261113",
		"start_date":  "20260101",
		"end_date":    "20261113",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundRegistrationApplicationInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundRegistrationApplicationParams
	}{
		{"report_date with dashes", &FundRegistrationApplicationParams{Company: "易方达", ReportDate: "2018-05-02"}},
		{"report_date out of the calendar", &FundRegistrationApplicationParams{Company: "易方达", ReportDate: "20180532"}},
		{"start_date with dashes", &FundRegistrationApplicationParams{Company: "易方达", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &FundRegistrationApplicationParams{Company: "易方达", StartDate: "20180532"}},
		{"end_date with dashes", &FundRegistrationApplicationParams{Company: "易方达", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &FundRegistrationApplicationParams{Company: "易方达", EndDate: "20180532"}},
		{"unknown field", &FundRegistrationApplicationParams{Company: "易方达", Fields: []string{FundRegistrationApplicationFieldTitle, "gross_margin"}}},
		{"empty field", &FundRegistrationApplicationParams{Company: "易方达", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.RegistrationApplication(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundRegistrationApplicationInvalidRequestOption(t *testing.T) {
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

	params := &FundRegistrationApplicationParams{
		Company: "易方达",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.RegistrationApplication(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundRegistrationApplicationDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.RegistrationApplication(context.Background(), &FundRegistrationApplicationParams{
		Company: "易方达",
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

func TestFundRegistrationApplicationDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","title"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.RegistrationApplication(context.Background(), &FundRegistrationApplicationParams{
		Company: "易方达",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundRegistrationApplicationParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundRegistrationApplicationParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundRegistrationApplicationParams{
				Company:    "易方达",
				ReportDate: "20261113",
				StartDate:  "20260101",
				EndDate:    "20261113",
			},
			want: `{"company":"易方达","report_date":"20261113","start_date":"20260101","end_date":"20261113"}`,
		},
		{
			name:   "no parameter",
			params: FundRegistrationApplicationParams{},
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
