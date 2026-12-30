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

func TestStockAnalystEarningsForecast(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","report_date","org_name","eps"],"items":[["600000.SH","浦发银行","20220429","安信证券",6.78],["000858.SZ","五粮液","20220429","华西证券",6.98]]}}`))
	})

	items, err := api.AnalystEarningsForecast(context.Background(), &StockAnalystEarningsForecastParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockAnalystEarningsForecastFieldTSCode,
			StockAnalystEarningsForecastFieldName,
			StockAnalystEarningsForecastFieldReportDate,
			StockAnalystEarningsForecastFieldOrgName,
			StockAnalystEarningsForecastFieldEPS,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "report_rc" {
		t.Fatalf("expected api_name %q, got %v", "report_rc", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,report_date,org_name,eps" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,report_date,org_name,eps", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "600000.SH" {
		t.Fatalf("expected ts_code %q, got %v", "600000.SH", got)
	}

	if _, ok := params["report_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.Name != "浦发银行" {
		t.Errorf("expected name %q, got %q", "浦发银行", first.Name)
	}
	if first.ReportDate != "20220429" {
		t.Errorf("expected report_date %q, got %q", "20220429", first.ReportDate)
	}
	if first.OrgName != "安信证券" {
		t.Errorf("expected org_name %q, got %q", "安信证券", first.OrgName)
	}
	if first.EPS != 6.78 {
		t.Errorf("expected eps %v, got %v", 6.78, first.EPS)
	}

	second := items[1]
	if second.TSCode != "000858.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000858.SZ", second.TSCode)
	}
	if second.Name != "五粮液" {
		t.Errorf("expected name %q, got %q", "五粮液", second.Name)
	}
	if second.ReportDate != "20220429" {
		t.Errorf("expected report_date %q, got %q", "20220429", second.ReportDate)
	}
	if second.OrgName != "华西证券" {
		t.Errorf("expected org_name %q, got %q", "华西证券", second.OrgName)
	}
	if second.EPS != 6.98 {
		t.Errorf("expected eps %v, got %v", 6.98, second.EPS)
	}
}

func TestStockAnalystEarningsForecastAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","report_date","report_title","report_type","classify","org_name","author_name","quarter","op_rt","op_pr","tp","np","eps","pe","rd","roe","ev_ebitda","rating","max_price","min_price","imp_dg","create_time"],"items":[["ts_code","name","report_date","report_title","report_type","classify","org_name","author_name","quarter",10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,"rating",20.5,21.5,"imp_dg","create_time"]]}}`))
	})

	items, err := api.AnalystEarningsForecast(context.Background(), &StockAnalystEarningsForecastParams{
		TSCode: "600000.SH",
		Fields: StockAnalystEarningsForecastFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,report_date,report_title,report_type,classify,org_name,author_name,quarter,op_rt,op_pr,tp,np,eps,pe,rd,roe,ev_ebitda,rating,max_price,min_price,imp_dg,create_time"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockAnalystEarningsForecastItem{
		TSCode:      "ts_code",
		Name:        "name",
		ReportDate:  "report_date",
		ReportTitle: "report_title",
		ReportType:  "report_type",
		Classify:    "classify",
		OrgName:     "org_name",
		AuthorName:  "author_name",
		Quarter:     "quarter",
		OpRt:        10.5,
		OpPr:        11.5,
		Tp:          12.5,
		Np:          13.5,
		EPS:         14.5,
		PE:          15.5,
		Rd:          16.5,
		ROE:         17.5,
		EVEBITDA:    18.5,
		Rating:      "rating",
		MaxPrice:    20.5,
		MinPrice:    21.5,
		ImpDg:       "imp_dg",
		CreateTime:  "create_time",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockAnalystEarningsForecastAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.AnalystEarningsForecast(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockAnalystEarningsForecastWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.AnalystEarningsForecast(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockAnalystEarningsForecastAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.AnalystEarningsForecast(context.Background(), &StockAnalystEarningsForecastParams{
		TSCode:     "600000.SH",
		ReportDate: "20220429",
		StartDate:  "20220401",
		EndDate:    "20220429",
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
		"ts_code":     "600000.SH",
		"report_date": "20220429",
		"start_date":  "20220401",
		"end_date":    "20220429",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockAnalystEarningsForecastInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockAnalystEarningsForecastParams
	}{
		{"ts_code without suffix", &StockAnalystEarningsForecastParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockAnalystEarningsForecastParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockAnalystEarningsForecastParams{TSCode: "600000.SH, 600036.SH"}},
		{"report_date with dashes", &StockAnalystEarningsForecastParams{TSCode: "600000.SH", ReportDate: "2018-05-02"}},
		{"report_date out of the calendar", &StockAnalystEarningsForecastParams{TSCode: "600000.SH", ReportDate: "20180532"}},
		{"start_date with dashes", &StockAnalystEarningsForecastParams{TSCode: "600000.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockAnalystEarningsForecastParams{TSCode: "600000.SH", StartDate: "20180532"}},
		{"end_date with dashes", &StockAnalystEarningsForecastParams{TSCode: "600000.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockAnalystEarningsForecastParams{TSCode: "600000.SH", EndDate: "20180532"}},
		{"unknown field", &StockAnalystEarningsForecastParams{TSCode: "600000.SH", Fields: []string{StockAnalystEarningsForecastFieldTSCode, "gross_margin"}}},
		{"empty field", &StockAnalystEarningsForecastParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.AnalystEarningsForecast(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockAnalystEarningsForecastInvalidRequestOption(t *testing.T) {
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

	params := &StockAnalystEarningsForecastParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.AnalystEarningsForecast(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockAnalystEarningsForecastPaginates(t *testing.T) {
	var calls atomic.Int32
	var params []map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = append(params, body.Params)

		writeTestPage(t, w, stockAnalystEarningsForecastPageSize, calls.Add(1) == 1)
	})

	items, err := api.AnalystEarningsForecast(context.Background(), &StockAnalystEarningsForecastParams{
		TSCode: "600000.SH",
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}

	if len(items) != 2*stockAnalystEarningsForecastPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockAnalystEarningsForecastPageSize, len(items))
	}

	if got := params[0]["limit"]; got != float64(stockAnalystEarningsForecastPageSize) {
		t.Errorf("expected limit %d on the first page, got %v", stockAnalystEarningsForecastPageSize, got)
	}
	if _, ok := params[0]["offset"]; ok {
		t.Errorf("expected no offset on the first page, got %v", params[0]["offset"])
	}
	if got := params[1]["offset"]; got != float64(stockAnalystEarningsForecastPageSize) {
		t.Errorf("expected offset %d on the second page, got %v", stockAnalystEarningsForecastPageSize, got)
	}
}

func TestStockAnalystEarningsForecastStopsOnShortPage(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockAnalystEarningsForecastPageSize-1, true)
	})

	items, err := api.AnalystEarningsForecast(context.Background(), &StockAnalystEarningsForecastParams{
		TSCode: "600000.SH",
	}, &RequestOption{RateLimit: &RateLimitConfig{}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}

	if len(items) != stockAnalystEarningsForecastPageSize-1 {
		t.Fatalf("expected %d items, got %d", stockAnalystEarningsForecastPageSize-1, len(items))
	}
}

func TestStockAnalystEarningsForecastMaxPages(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeTestPage(t, w, stockAnalystEarningsForecastPageSize, true)
	})

	items, err := api.AnalystEarningsForecast(context.Background(), &StockAnalystEarningsForecastParams{
		TSCode: "600000.SH",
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

	if len(items) != 2*stockAnalystEarningsForecastPageSize {
		t.Fatalf("expected %d items, got %d", 2*stockAnalystEarningsForecastPageSize, len(items))
	}
}

func TestStockAnalystEarningsForecastDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","op_rt"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.AnalystEarningsForecast(context.Background(), &StockAnalystEarningsForecastParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockAnalystEarningsForecastParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockAnalystEarningsForecastParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockAnalystEarningsForecastParams{
				TSCode:     "600000.SH",
				ReportDate: "20220429",
				StartDate:  "20220401",
				EndDate:    "20220429",
			},
			want: `{"ts_code":"600000.SH","report_date":"20220429","start_date":"20220401","end_date":"20220429"}`,
		},
		{
			name:   "no parameter",
			params: StockAnalystEarningsForecastParams{},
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
