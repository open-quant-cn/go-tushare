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

func TestUSCashFlowStatement(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","end_date","ind_type","name","ind_name","ind_value","report_type"],"items":[["ts_code","end_date","ind_type","name","ind_name",1.5,"report_type"]]}}`))
	})

	items, err := api.USCashFlowStatement(context.Background(), &USCashFlowStatementParams{
		TSCode:     "AAPL",
		Period:     "20241231",
		IndName:    "新增借款",
		ReportType: USCashFlowStatementReportTypeQ1,
		StartDate:  "20240101",
		EndDate:    "20241231",
		Fields: []string{
			USCashFlowStatementFieldTSCode,
			USCashFlowStatementFieldEndDate,
			USCashFlowStatementFieldIndType,
			USCashFlowStatementFieldName,
			USCashFlowStatementFieldIndName,
			USCashFlowStatementFieldIndValue,
			USCashFlowStatementFieldReportType,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "us_cashflow" {
		t.Fatalf("expected api_name %q, got %v", "us_cashflow", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,end_date,ind_type,name,ind_name,ind_value,report_type" {
		t.Fatalf("expected fields %q, got %v", "ts_code,end_date,ind_type,name,ind_name,ind_value,report_type", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code":     "AAPL",
		"period":      "20241231",
		"ind_name":    "新增借款",
		"report_type": "Q1",
		"start_date":  "20240101",
		"end_date":    "20241231",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &USCashFlowStatementItem{
		TSCode:     "ts_code",
		EndDate:    "end_date",
		IndType:    "ind_type",
		Name:       "name",
		IndName:    "ind_name",
		IndValue:   1.5,
		ReportType: "report_type",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestUSCashFlowStatementParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params USCashFlowStatementParams
		want   string
	}{
		{
			name: "every parameter",
			params: USCashFlowStatementParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				IndName:    "新增借款",
				ReportType: USCashFlowStatementReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
			want: `{"ts_code":"AAPL","period":"20241231","ind_name":"新增借款","report_type":"Q1","start_date":"20240101","end_date":"20241231"}`,
		},
		{
			name:   "no parameter",
			params: USCashFlowStatementParams{},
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

func TestUSCashFlowStatementInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *USCashFlowStatementParams
	}{
		{
			name: "missing ts_code",
			params: &USCashFlowStatementParams{
				TSCode:     "",
				Period:     "20241231",
				IndName:    "新增借款",
				ReportType: USCashFlowStatementReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
		},
		{
			name: "period with dashes",
			params: &USCashFlowStatementParams{
				TSCode:     "AAPL",
				Period:     "2018-05-02",
				IndName:    "新增借款",
				ReportType: USCashFlowStatementReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
		},
		{
			name: "period out of the calendar",
			params: &USCashFlowStatementParams{
				TSCode:     "AAPL",
				Period:     "20180532",
				IndName:    "新增借款",
				ReportType: USCashFlowStatementReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
		},
		{
			name: "invalid report_type",
			params: &USCashFlowStatementParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				IndName:    "新增借款",
				ReportType: "XXXX",
				StartDate:  "20240101",
				EndDate:    "20241231",
			},
		},
		{
			name: "start_date with dashes",
			params: &USCashFlowStatementParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				IndName:    "新增借款",
				ReportType: USCashFlowStatementReportTypeQ1,
				StartDate:  "2018-05-02",
				EndDate:    "20241231",
			},
		},
		{
			name: "start_date out of the calendar",
			params: &USCashFlowStatementParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				IndName:    "新增借款",
				ReportType: USCashFlowStatementReportTypeQ1,
				StartDate:  "20180532",
				EndDate:    "20241231",
			},
		},
		{
			name: "end_date with dashes",
			params: &USCashFlowStatementParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				IndName:    "新增借款",
				ReportType: USCashFlowStatementReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "2018-05-02",
			},
		},
		{
			name: "end_date out of the calendar",
			params: &USCashFlowStatementParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				IndName:    "新增借款",
				ReportType: USCashFlowStatementReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20180532",
			},
		},
		{
			name: "unknown field",
			params: &USCashFlowStatementParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				IndName:    "新增借款",
				ReportType: USCashFlowStatementReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
				Fields: []string{
					USCashFlowStatementFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &USCashFlowStatementParams{
				TSCode:     "AAPL",
				Period:     "20241231",
				IndName:    "新增借款",
				ReportType: USCashFlowStatementReportTypeQ1,
				StartDate:  "20240101",
				EndDate:    "20241231",
				Fields:     []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USCashFlowStatement(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSCashFlowStatementAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.USCashFlowStatement(context.Background(), &USCashFlowStatementParams{
		TSCode:     "AAPL",
		Period:     "20241231",
		IndName:    "新增借款",
		ReportType: USCashFlowStatementReportTypeQ1,
		StartDate:  "20240101",
		EndDate:    "20241231",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestUSCashFlowStatementWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.USCashFlowStatement(context.Background(), &USCashFlowStatementParams{
		TSCode:     "AAPL",
		Period:     "20241231",
		IndName:    "新增借款",
		ReportType: USCashFlowStatementReportTypeQ1,
		StartDate:  "20240101",
		EndDate:    "20241231",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestUSCashFlowStatementDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","end_date","ind_type","name","ind_name","ind_value","report_type"],"items":[["ts_code","end_date","ind_type","name","ind_name","0.5","report_type"]]}}`))
	})

	items, err := api.USCashFlowStatement(context.Background(), &USCashFlowStatementParams{
		TSCode:     "AAPL",
		Period:     "20241231",
		IndName:    "新增借款",
		ReportType: USCashFlowStatementReportTypeQ1,
		StartDate:  "20240101",
		EndDate:    "20241231",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestUSCashFlowStatementDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["ts_code"]],"has_more":true}}`))
	})

	if _, err := api.USCashFlowStatement(context.Background(), &USCashFlowStatementParams{
		TSCode:     "AAPL",
		Period:     "20241231",
		IndName:    "新增借款",
		ReportType: USCashFlowStatementReportTypeQ1,
		StartDate:  "20240101",
		EndDate:    "20241231",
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

func TestUSCashFlowStatementInvalidRequestOption(t *testing.T) {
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

	params := &USCashFlowStatementParams{
		TSCode:     "AAPL",
		Period:     "20241231",
		IndName:    "新增借款",
		ReportType: USCashFlowStatementReportTypeQ1,
		StartDate:  "20240101",
		EndDate:    "20241231",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USCashFlowStatement(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestUSCashFlowStatementNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.USCashFlowStatement(context.Background(), nil); err == nil {
		t.Fatal("expected an error")
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}
