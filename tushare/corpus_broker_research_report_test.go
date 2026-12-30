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

func TestBrokerResearchReport(t *testing.T) {
	var body map[string]any

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","abstr","title","report_type","author","name","ts_code","inst_csname","ind_name","url"],"items":[["trade_date","abstr","title","report_type","author","name","ts_code","inst_csname","ind_name","url"]]}}`))
	})

	items, err := api.BrokerResearchReport(context.Background(), &BrokerResearchReportParams{
		TradeDate:  "20250102",
		StartDate:  "20250102",
		EndDate:    "20250131",
		ReportType: BrokerResearchReportTypeStock,
		TSCode:     "600000.SH",
		InstCsname: "中信证券",
		IndName:    "银行",
		Fields: []string{
			BrokerResearchReportFieldTradeDate,
			BrokerResearchReportFieldAbstr,
			BrokerResearchReportFieldTitle,
			BrokerResearchReportFieldReportType,
			BrokerResearchReportFieldAuthor,
			BrokerResearchReportFieldName,
			BrokerResearchReportFieldTSCode,
			BrokerResearchReportFieldInstCsname,
			BrokerResearchReportFieldIndName,
			BrokerResearchReportFieldUrl,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "research_report" {
		t.Fatalf("expected api_name %q, got %v", "research_report", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,abstr,title,report_type,author,name,ts_code,inst_csname,ind_name,url" {
		t.Fatalf("expected fields %q, got %v", "trade_date,abstr,title,report_type,author,name,ts_code,inst_csname,ind_name,url", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"trade_date":  "20250102",
		"start_date":  "20250102",
		"end_date":    "20250131",
		"report_type": "个股研报",
		"ts_code":     "600000.SH",
		"inst_csname": "中信证券",
		"ind_name":    "银行",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &BrokerResearchReportItem{
		TradeDate:  "trade_date",
		Abstr:      "abstr",
		Title:      "title",
		ReportType: "report_type",
		Author:     "author",
		Name:       "name",
		TSCode:     "ts_code",
		InstCsname: "inst_csname",
		IndName:    "ind_name",
		Url:        "url",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestBrokerResearchReportParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params BrokerResearchReportParams
		want   string
	}{
		{
			name: "every parameter",
			params: BrokerResearchReportParams{
				TradeDate:  "20250102",
				StartDate:  "20250102",
				EndDate:    "20250131",
				ReportType: BrokerResearchReportTypeStock,
				TSCode:     "600000.SH",
				InstCsname: "中信证券",
				IndName:    "银行",
			},
			want: `{"trade_date":"20250102","start_date":"20250102","end_date":"20250131","report_type":"个股研报","ts_code":"600000.SH","inst_csname":"中信证券","ind_name":"银行"}`,
		},
		{
			name:   "no parameter",
			params: BrokerResearchReportParams{},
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

func TestBrokerResearchReportInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *BrokerResearchReportParams
	}{
		{
			name: "trade_date with dashes",
			params: &BrokerResearchReportParams{
				TradeDate:  "2018-05-02",
				StartDate:  "20250102",
				EndDate:    "20250131",
				ReportType: BrokerResearchReportTypeStock,
				TSCode:     "600000.SH",
				InstCsname: "中信证券",
				IndName:    "银行",
			},
		},
		{
			name: "trade_date out of the calendar",
			params: &BrokerResearchReportParams{
				TradeDate:  "20180532",
				StartDate:  "20250102",
				EndDate:    "20250131",
				ReportType: BrokerResearchReportTypeStock,
				TSCode:     "600000.SH",
				InstCsname: "中信证券",
				IndName:    "银行",
			},
		},
		{
			name: "start_date with dashes",
			params: &BrokerResearchReportParams{
				TradeDate:  "20250102",
				StartDate:  "2018-05-02",
				EndDate:    "20250131",
				ReportType: BrokerResearchReportTypeStock,
				TSCode:     "600000.SH",
				InstCsname: "中信证券",
				IndName:    "银行",
			},
		},
		{
			name: "start_date out of the calendar",
			params: &BrokerResearchReportParams{
				TradeDate:  "20250102",
				StartDate:  "20180532",
				EndDate:    "20250131",
				ReportType: BrokerResearchReportTypeStock,
				TSCode:     "600000.SH",
				InstCsname: "中信证券",
				IndName:    "银行",
			},
		},
		{
			name: "end_date with dashes",
			params: &BrokerResearchReportParams{
				TradeDate:  "20250102",
				StartDate:  "20250102",
				EndDate:    "2018-05-02",
				ReportType: BrokerResearchReportTypeStock,
				TSCode:     "600000.SH",
				InstCsname: "中信证券",
				IndName:    "银行",
			},
		},
		{
			name: "end_date out of the calendar",
			params: &BrokerResearchReportParams{
				TradeDate:  "20250102",
				StartDate:  "20250102",
				EndDate:    "20180532",
				ReportType: BrokerResearchReportTypeStock,
				TSCode:     "600000.SH",
				InstCsname: "中信证券",
				IndName:    "银行",
			},
		},
		{
			name: "invalid report_type",
			params: &BrokerResearchReportParams{
				TradeDate:  "20250102",
				StartDate:  "20250102",
				EndDate:    "20250131",
				ReportType: "XXXX",
				TSCode:     "600000.SH",
				InstCsname: "中信证券",
				IndName:    "银行",
			},
		},
		{
			name: "unknown field",
			params: &BrokerResearchReportParams{
				TradeDate:  "20250102",
				StartDate:  "20250102",
				EndDate:    "20250131",
				ReportType: BrokerResearchReportTypeStock,
				TSCode:     "600000.SH",
				InstCsname: "中信证券",
				IndName:    "银行",
				Fields: []string{
					BrokerResearchReportFieldTradeDate,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &BrokerResearchReportParams{
				TradeDate:  "20250102",
				StartDate:  "20250102",
				EndDate:    "20250131",
				ReportType: BrokerResearchReportTypeStock,
				TSCode:     "600000.SH",
				InstCsname: "中信证券",
				IndName:    "银行",
				Fields:     []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.BrokerResearchReport(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestBrokerResearchReportAPIError(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.BrokerResearchReport(context.Background(), &BrokerResearchReportParams{
		TradeDate:  "20250102",
		StartDate:  "20250102",
		EndDate:    "20250131",
		ReportType: BrokerResearchReportTypeStock,
		TSCode:     "600000.SH",
		InstCsname: "中信证券",
		IndName:    "银行",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestBrokerResearchReportWithoutData(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.BrokerResearchReport(context.Background(), &BrokerResearchReportParams{
		TradeDate:  "20250102",
		StartDate:  "20250102",
		EndDate:    "20250131",
		ReportType: BrokerResearchReportTypeStock,
		TSCode:     "600000.SH",
		InstCsname: "中信证券",
		IndName:    "银行",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestBrokerResearchReportDecodeError(t *testing.T) {
	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","abstr","title","report_type","author","name","ts_code","inst_csname","ind_name","url"],"items":[[1,"abstr","title","report_type","author","name","ts_code","inst_csname","ind_name","url"]]}}`))
	})

	items, err := api.BrokerResearchReport(context.Background(), &BrokerResearchReportParams{
		TradeDate:  "20250102",
		StartDate:  "20250102",
		EndDate:    "20250131",
		ReportType: BrokerResearchReportTypeStock,
		TSCode:     "600000.SH",
		InstCsname: "中信证券",
		IndName:    "银行",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestBrokerResearchReportDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)

		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = body.Params

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date"],"items":[["trade_date"]],"has_more":true}}`))
	})

	if _, err := api.BrokerResearchReport(context.Background(), &BrokerResearchReportParams{
		TradeDate:  "20250102",
		StartDate:  "20250102",
		EndDate:    "20250131",
		ReportType: BrokerResearchReportTypeStock,
		TSCode:     "600000.SH",
		InstCsname: "中信证券",
		IndName:    "银行",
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

func TestBrokerResearchReportInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &BrokerResearchReportParams{
		TradeDate:  "20250102",
		StartDate:  "20250102",
		EndDate:    "20250131",
		ReportType: BrokerResearchReportTypeStock,
		TSCode:     "600000.SH",
		InstCsname: "中信证券",
		IndName:    "银行",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.BrokerResearchReport(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestBrokerResearchReportNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newCorpusTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.BrokerResearchReport(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
}
