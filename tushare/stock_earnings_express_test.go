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

func TestStockEarningsExpress(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","revenue","is_audit"],"items":[["600000.SH","20180502","20180331",1218.75,1],["600000.SH","20180830","20180630",1234.56,0]]}}`))
	})

	items, err := api.EarningsExpress(context.Background(), &StockEarningsExpressParams{
		TSCode: "600000.SH",
		Fields: []string{
			StockEarningsExpressFieldTSCode,
			StockEarningsExpressFieldAnnDate,
			StockEarningsExpressFieldEndDate,
			StockEarningsExpressFieldRevenue,
			StockEarningsExpressFieldIsAudit,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "express" {
		t.Fatalf("expected api_name %q, got %v", "express", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,end_date,revenue,is_audit" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,end_date,revenue,is_audit", got)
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
	if first.AnnDate != "20180502" {
		t.Errorf("expected ann_date %q, got %q", "20180502", first.AnnDate)
	}
	if first.EndDate != "20180331" {
		t.Errorf("expected end_date %q, got %q", "20180331", first.EndDate)
	}
	if first.Revenue != 1218.75 {
		t.Errorf("expected revenue %v, got %v", 1218.75, first.Revenue)
	}
	if first.IsAudit != 1 {
		t.Errorf("expected is_audit %v, got %v", 1, first.IsAudit)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.AnnDate != "20180830" {
		t.Errorf("expected ann_date %q, got %q", "20180830", second.AnnDate)
	}
	if second.EndDate != "20180630" {
		t.Errorf("expected end_date %q, got %q", "20180630", second.EndDate)
	}
	if second.Revenue != 1234.56 {
		t.Errorf("expected revenue %v, got %v", 1234.56, second.Revenue)
	}
	if second.IsAudit != 0 {
		t.Errorf("expected is_audit %v, got %v", 0, second.IsAudit)
	}
}

func TestStockEarningsExpressAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","end_date","revenue","operate_profit","total_profit","n_income","total_assets","total_hldr_eqy_exc_min_int","diluted_eps","diluted_roe","yoy_net_profit","bps","yoy_sales","yoy_op","yoy_tp","yoy_dedu_np","yoy_eps","yoy_roe","growth_assets","yoy_equity","growth_bps","or_last_year","op_last_year","tp_last_year","np_last_year","eps_last_year","open_net_assets","open_bps","perf_summary","is_audit","remark"],"items":[["ts_code","ann_date","end_date",4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,24.5,25.5,26.5,27.5,28.5,29.5,"perf_summary",31,"remark"]]}}`))
	})

	items, err := api.EarningsExpress(context.Background(), &StockEarningsExpressParams{
		TSCode: "600000.SH",
		Fields: stockEarningsExpressFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,end_date,revenue,operate_profit,total_profit,n_income,total_assets,total_hldr_eqy_exc_min_int,diluted_eps,diluted_roe,yoy_net_profit,bps,yoy_sales,yoy_op,yoy_tp,yoy_dedu_np,yoy_eps,yoy_roe,growth_assets,yoy_equity,growth_bps,or_last_year,op_last_year,tp_last_year,np_last_year,eps_last_year,open_net_assets,open_bps,perf_summary,is_audit,remark"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockEarningsExpressItem{
		TSCode:                "ts_code",
		AnnDate:               "ann_date",
		EndDate:               "end_date",
		Revenue:               4.5,
		OperateProfit:         5.5,
		TotalProfit:           6.5,
		NIncome:               7.5,
		TotalAssets:           8.5,
		TotalHldrEqyExcMinInt: 9.5,
		DilutedEPS:            10.5,
		DilutedROE:            11.5,
		YoyNetProfit:          12.5,
		BPS:                   13.5,
		YoySales:              14.5,
		YoyOp:                 15.5,
		YoyTp:                 16.5,
		YoyDeduNp:             17.5,
		YoyEPS:                18.5,
		YoyROE:                19.5,
		GrowthAssets:          20.5,
		YoyEquity:             21.5,
		GrowthBPS:             22.5,
		OrLastYear:            23.5,
		OpLastYear:            24.5,
		TpLastYear:            25.5,
		NpLastYear:            26.5,
		EPSLastYear:           27.5,
		OpenNetAssets:         28.5,
		OpenBPS:               29.5,
		PerfSummary:           "perf_summary",
		IsAudit:               31,
		Remark:                "remark",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockEarningsExpressAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.EarningsExpress(context.Background(), &StockEarningsExpressParams{
		TSCode: "600000.SH",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockEarningsExpressWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.EarningsExpress(context.Background(), &StockEarningsExpressParams{
		TSCode: "600000.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockEarningsExpressAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.EarningsExpress(context.Background(), &StockEarningsExpressParams{
		TSCode:    "600000.SH",
		AnnDate:   "20180502",
		StartDate: "20180101",
		EndDate:   "20180730",
		Period:    "20180331",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"ann_date":   "20180502",
		"start_date": "20180101",
		"end_date":   "20180730",
		"period":     "20180331",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockEarningsExpressInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockEarningsExpressParams
	}{
		{"no parameter", nil},
		{"missing ts_code", &StockEarningsExpressParams{}},
		{"ts_code without suffix", &StockEarningsExpressParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockEarningsExpressParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockEarningsExpressParams{TSCode: "600000.SH, 600036.SH"}},
		{"ann_date with dashes", &StockEarningsExpressParams{TSCode: "600000.SH", AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &StockEarningsExpressParams{TSCode: "600000.SH", AnnDate: "20180532"}},
		{"start_date with dashes", &StockEarningsExpressParams{TSCode: "600000.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockEarningsExpressParams{TSCode: "600000.SH", StartDate: "20180532"}},
		{"end_date with dashes", &StockEarningsExpressParams{TSCode: "600000.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockEarningsExpressParams{TSCode: "600000.SH", EndDate: "20180532"}},
		{"period with dashes", &StockEarningsExpressParams{TSCode: "600000.SH", Period: "2018-05-02"}},
		{"period out of the calendar", &StockEarningsExpressParams{TSCode: "600000.SH", Period: "20180532"}},
		{"unknown field", &StockEarningsExpressParams{TSCode: "600000.SH", Fields: []string{StockEarningsExpressFieldTSCode, "gross_margin"}}},
		{"empty field", &StockEarningsExpressParams{TSCode: "600000.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.EarningsExpress(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockEarningsExpressInvalidRequestOption(t *testing.T) {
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

	params := &StockEarningsExpressParams{
		TSCode: "600000.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.EarningsExpress(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockEarningsExpressDoesNotPaginate(t *testing.T) {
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

	if _, err := api.EarningsExpress(context.Background(), &StockEarningsExpressParams{
		TSCode: "600000.SH",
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

func TestStockEarningsExpressDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","revenue"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.EarningsExpress(context.Background(), &StockEarningsExpressParams{
		TSCode: "600000.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockEarningsExpressParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockEarningsExpressParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockEarningsExpressParams{
				TSCode:    "600000.SH",
				AnnDate:   "20180502",
				StartDate: "20180101",
				EndDate:   "20180730",
				Period:    "20180331",
			},
			want: `{"ts_code":"600000.SH","ann_date":"20180502","start_date":"20180101","end_date":"20180730","period":"20180331"}`,
		},
		{
			name:   "no parameter",
			params: StockEarningsExpressParams{},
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
