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

func TestFundBasic(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","management","custodian","fund_type","found_date","issue_amount","m_fee","c_fee","status","market"],"items":[["512850.SH","中信建投北京50ETF","中信建投基金","招商银行","股票型","20180927",2.5,0.5,0.1,"L","E"],["168601.SZ","汇安裕阳三年定期开放","汇安基金","中国光大银行","混合型","20180927",2.0,0.6,0.2,"L","E"]]}}`))
	})

	items, err := api.Basic(context.Background(), &FundBasicParams{
		TSCode: "512850.SH",
		Fields: []string{
			FundBasicFieldTSCode,
			FundBasicFieldName,
			FundBasicFieldManagement,
			FundBasicFieldCustodian,
			FundBasicFieldFundType,
			FundBasicFieldFoundDate,
			FundBasicFieldIssueAmount,
			FundBasicFieldMFee,
			FundBasicFieldCFee,
			FundBasicFieldStatus,
			FundBasicFieldMarket,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fund_basic" {
		t.Fatalf("expected api_name %q, got %v", "fund_basic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,management,custodian,fund_type,found_date,issue_amount,m_fee,c_fee,status,market" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,management,custodian,fund_type,found_date,issue_amount,m_fee,c_fee,status,market", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "512850.SH" {
		t.Fatalf("expected ts_code %q, got %v", "512850.SH", got)
	}

	if _, ok := params["market"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "512850.SH" {
		t.Errorf("expected ts_code %q, got %q", "512850.SH", first.TSCode)
	}
	if first.Name != "中信建投北京50ETF" {
		t.Errorf("expected name %q, got %q", "中信建投北京50ETF", first.Name)
	}
	if first.Management != "中信建投基金" {
		t.Errorf("expected management %q, got %q", "中信建投基金", first.Management)
	}
	if first.Custodian != "招商银行" {
		t.Errorf("expected custodian %q, got %q", "招商银行", first.Custodian)
	}
	if first.FundType != "股票型" {
		t.Errorf("expected fund_type %q, got %q", "股票型", first.FundType)
	}
	if first.FoundDate != "20180927" {
		t.Errorf("expected found_date %q, got %q", "20180927", first.FoundDate)
	}
	if first.IssueAmount != 2.5 {
		t.Errorf("expected issue_amount %v, got %v", 2.5, first.IssueAmount)
	}
	if first.MFee != 0.5 {
		t.Errorf("expected m_fee %v, got %v", 0.5, first.MFee)
	}
	if first.CFee != 0.1 {
		t.Errorf("expected c_fee %v, got %v", 0.1, first.CFee)
	}
	if first.Status != "L" {
		t.Errorf("expected status %q, got %q", "L", first.Status)
	}
	if first.Market != "E" {
		t.Errorf("expected market %q, got %q", "E", first.Market)
	}

	second := items[1]
	if second.TSCode != "168601.SZ" {
		t.Errorf("expected ts_code %q, got %q", "168601.SZ", second.TSCode)
	}
	if second.Name != "汇安裕阳三年定期开放" {
		t.Errorf("expected name %q, got %q", "汇安裕阳三年定期开放", second.Name)
	}
	if second.Management != "汇安基金" {
		t.Errorf("expected management %q, got %q", "汇安基金", second.Management)
	}
	if second.Custodian != "中国光大银行" {
		t.Errorf("expected custodian %q, got %q", "中国光大银行", second.Custodian)
	}
	if second.FundType != "混合型" {
		t.Errorf("expected fund_type %q, got %q", "混合型", second.FundType)
	}
	if second.FoundDate != "20180927" {
		t.Errorf("expected found_date %q, got %q", "20180927", second.FoundDate)
	}
	if second.IssueAmount != 2.0 {
		t.Errorf("expected issue_amount %v, got %v", 2.0, second.IssueAmount)
	}
	if second.MFee != 0.6 {
		t.Errorf("expected m_fee %v, got %v", 0.6, second.MFee)
	}
	if second.CFee != 0.2 {
		t.Errorf("expected c_fee %v, got %v", 0.2, second.CFee)
	}
	if second.Status != "L" {
		t.Errorf("expected status %q, got %q", "L", second.Status)
	}
	if second.Market != "E" {
		t.Errorf("expected market %q, got %q", "E", second.Market)
	}
}

func TestFundBasicAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","management","custodian","fund_type","found_date","due_date","list_date","issue_date","delist_date","issue_amount","m_fee","c_fee","duration_year","p_value","min_amount","exp_return","benchmark","status","invest_type","type","trustee","purc_startdate","redm_startdate","market"],"items":[["ts_code","name","management","custodian","fund_type","found_date","due_date","list_date","issue_date","delist_date",11.5,12.5,13.5,14.5,15.5,16.5,17.5,"benchmark","status","invest_type","type","trustee","purc_startdate","redm_startdate","market"]]}}`))
	})

	items, err := api.Basic(context.Background(), &FundBasicParams{
		TSCode: "512850.SH",
		Fields: fundBasicFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,management,custodian,fund_type,found_date,due_date,list_date,issue_date,delist_date,issue_amount,m_fee,c_fee,duration_year,p_value,min_amount,exp_return,benchmark,status,invest_type,type,trustee,purc_startdate,redm_startdate,market"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundBasicItem{
		TSCode:        "ts_code",
		Name:          "name",
		Management:    "management",
		Custodian:     "custodian",
		FundType:      "fund_type",
		FoundDate:     "found_date",
		DueDate:       "due_date",
		ListDate:      "list_date",
		IssueDate:     "issue_date",
		DelistDate:    "delist_date",
		IssueAmount:   11.5,
		MFee:          12.5,
		CFee:          13.5,
		DurationYear:  14.5,
		PValue:        15.5,
		MinAmount:     16.5,
		ExpReturn:     17.5,
		Benchmark:     "benchmark",
		Status:        "status",
		InvestType:    "invest_type",
		Type:          "type",
		Trustee:       "trustee",
		PurcStartdate: "purc_startdate",
		RedmStartdate: "redm_startdate",
		Market:        "market",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundBasicAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.Basic(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundBasicWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.Basic(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundBasicAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.Basic(context.Background(), &FundBasicParams{
		TSCode: "512850.SH",
		Market: FundBasicMarketExchange,
		Status: FundBasicStatusListed,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code": "512850.SH",
		"market":  "E",
		"status":  "L",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundBasicInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundBasicParams
	}{
		{"unknown market", &FundBasicParams{TSCode: "512850.SH", Market: "X"}},
		{"unknown status", &FundBasicParams{TSCode: "512850.SH", Status: "X"}},
		{"unknown field", &FundBasicParams{TSCode: "512850.SH", Fields: []string{FundBasicFieldTSCode, "gross_margin"}}},
		{"empty field", &FundBasicParams{TSCode: "512850.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.Basic(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundBasicInvalidRequestOption(t *testing.T) {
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

	params := &FundBasicParams{
		TSCode: "512850.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.Basic(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundBasicDoesNotPaginate(t *testing.T) {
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

	if _, err := api.Basic(context.Background(), &FundBasicParams{
		TSCode: "512850.SH",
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

func TestFundBasicDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","issue_amount"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.Basic(context.Background(), &FundBasicParams{
		TSCode: "512850.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundBasicParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundBasicParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundBasicParams{
				TSCode: "512850.SH",
				Market: FundBasicMarketExchange,
				Status: FundBasicStatusListed,
			},
			want: `{"ts_code":"512850.SH","market":"E","status":"L"}`,
		},
		{
			name:   "no parameter",
			params: FundBasicParams{},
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
