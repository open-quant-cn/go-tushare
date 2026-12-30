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

func TestFundManagementCompany(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["name","shortname","province","city","reg_capital","setup_date","employees"],"items":[["工银瑞信基金管理有限公司","工银瑞信基金","北京市","北京市",2.0,"20050621",300.0],["建信基金管理有限责任公司","建信基金","北京市","北京市",2.0,"20050919",250.0]]}}`))
	})

	items, err := api.ManagementCompany(context.Background(), &FundManagementCompanyParams{
		Fields: []string{
			FundManagementCompanyFieldName,
			FundManagementCompanyFieldShortname,
			FundManagementCompanyFieldProvince,
			FundManagementCompanyFieldCity,
			FundManagementCompanyFieldRegCapital,
			FundManagementCompanyFieldSetupDate,
			FundManagementCompanyFieldEmployees,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_company" {
		t.Fatalf("expected api_name %q, got %v", "fund_company", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "name,shortname,province,city,reg_capital,setup_date,employees" {
		t.Fatalf("expected fields %q, got %v", "name,shortname,province,city,reg_capital,setup_date,employees", got)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.Name != "工银瑞信基金管理有限公司" {
		t.Errorf("expected name %q, got %q", "工银瑞信基金管理有限公司", first.Name)
	}
	if first.Shortname != "工银瑞信基金" {
		t.Errorf("expected shortname %q, got %q", "工银瑞信基金", first.Shortname)
	}
	if first.Province != "北京市" {
		t.Errorf("expected province %q, got %q", "北京市", first.Province)
	}
	if first.City != "北京市" {
		t.Errorf("expected city %q, got %q", "北京市", first.City)
	}
	if first.RegCapital != 2.0 {
		t.Errorf("expected reg_capital %v, got %v", 2.0, first.RegCapital)
	}
	if first.SetupDate != "20050621" {
		t.Errorf("expected setup_date %q, got %q", "20050621", first.SetupDate)
	}
	if first.Employees != 300.0 {
		t.Errorf("expected employees %v, got %v", 300.0, first.Employees)
	}

	second := items[1]
	if second.Name != "建信基金管理有限责任公司" {
		t.Errorf("expected name %q, got %q", "建信基金管理有限责任公司", second.Name)
	}
	if second.Shortname != "建信基金" {
		t.Errorf("expected shortname %q, got %q", "建信基金", second.Shortname)
	}
	if second.Province != "北京市" {
		t.Errorf("expected province %q, got %q", "北京市", second.Province)
	}
	if second.City != "北京市" {
		t.Errorf("expected city %q, got %q", "北京市", second.City)
	}
	if second.RegCapital != 2.0 {
		t.Errorf("expected reg_capital %v, got %v", 2.0, second.RegCapital)
	}
	if second.SetupDate != "20050919" {
		t.Errorf("expected setup_date %q, got %q", "20050919", second.SetupDate)
	}
	if second.Employees != 250.0 {
		t.Errorf("expected employees %v, got %v", 250.0, second.Employees)
	}
}

func TestFundManagementCompanyAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["name","shortname","short_enname","province","city","address","phone","office","website","chairman","manager","reg_capital","setup_date","end_date","employees","main_business","org_code","credit_code"],"items":[["name","shortname","short_enname","province","city","address","phone","office","website","chairman","manager",12.5,"setup_date","end_date",15.5,"main_business","org_code","credit_code"]]}}`))
	})

	items, err := api.ManagementCompany(context.Background(), &FundManagementCompanyParams{
		Fields: FundManagementCompanyFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "name,shortname,short_enname,province,city,address,phone,office,website,chairman,manager,reg_capital,setup_date,end_date,employees,main_business,org_code,credit_code"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundManagementCompanyItem{
		Name:         "name",
		Shortname:    "shortname",
		ShortEnname:  "short_enname",
		Province:     "province",
		City:         "city",
		Address:      "address",
		Phone:        "phone",
		Office:       "office",
		Website:      "website",
		Chairman:     "chairman",
		Manager:      "manager",
		RegCapital:   12.5,
		SetupDate:    "setup_date",
		EndDate:      "end_date",
		Employees:    15.5,
		MainBusiness: "main_business",
		OrgCode:      "org_code",
		CreditCode:   "credit_code",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundManagementCompanyAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ManagementCompany(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundManagementCompanyWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ManagementCompany(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundManagementCompanyAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ManagementCompany(context.Background(), &FundManagementCompanyParams{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundManagementCompanyInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundManagementCompanyParams
	}{
		{"unknown field", &FundManagementCompanyParams{Fields: []string{FundManagementCompanyFieldName, "gross_margin"}}},
		{"empty field", &FundManagementCompanyParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ManagementCompany(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundManagementCompanyInvalidRequestOption(t *testing.T) {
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

	params := &FundManagementCompanyParams{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ManagementCompany(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundManagementCompanyDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ManagementCompany(context.Background(), &FundManagementCompanyParams{}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestFundManagementCompanyDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","reg_capital"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ManagementCompany(context.Background(), &FundManagementCompanyParams{})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundManagementCompanyParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundManagementCompanyParams
		want   string
	}{
		{
			name:   "every parameter",
			params: FundManagementCompanyParams{},
			want:   `{}`,
		},
		{
			name:   "no parameter",
			params: FundManagementCompanyParams{},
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
