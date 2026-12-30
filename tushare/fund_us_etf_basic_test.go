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

func TestFundUSETFBasic(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","exchange","list_status","type"],"items":[["VOX","Vanguard Communication Services ETF","NYSEARCA","L","ETF"],["ODDS","Pacer BlueStar Digital Entertainment ETF","NASDAQ","L","ETF"]]}}`))
	})

	items, err := api.USETFBasic(context.Background(), &FundUSETFBasicParams{
		TSCode: "VOX",
		Fields: []string{
			FundUSETFBasicFieldTSCode,
			FundUSETFBasicFieldName,
			FundUSETFBasicFieldExchange,
			FundUSETFBasicFieldListStatus,
			FundUSETFBasicFieldType,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "us_etf_basic" {
		t.Fatalf("expected api_name %q, got %v", "us_etf_basic", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,name,exchange,list_status,type" {
		t.Fatalf("expected fields %q, got %v", "ts_code,name,exchange,list_status,type", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "VOX" {
		t.Fatalf("expected ts_code %q, got %v", "VOX", got)
	}

	if _, ok := params["list_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "VOX" {
		t.Errorf("expected ts_code %q, got %q", "VOX", first.TSCode)
	}
	if first.Name != "Vanguard Communication Services ETF" {
		t.Errorf("expected name %q, got %q", "Vanguard Communication Services ETF", first.Name)
	}
	if first.Exchange != "NYSEARCA" {
		t.Errorf("expected exchange %q, got %q", "NYSEARCA", first.Exchange)
	}
	if first.ListStatus != "L" {
		t.Errorf("expected list_status %q, got %q", "L", first.ListStatus)
	}
	if first.Type != "ETF" {
		t.Errorf("expected type %q, got %q", "ETF", first.Type)
	}

	second := items[1]
	if second.TSCode != "ODDS" {
		t.Errorf("expected ts_code %q, got %q", "ODDS", second.TSCode)
	}
	if second.Name != "Pacer BlueStar Digital Entertainment ETF" {
		t.Errorf("expected name %q, got %q", "Pacer BlueStar Digital Entertainment ETF", second.Name)
	}
	if second.Exchange != "NASDAQ" {
		t.Errorf("expected exchange %q, got %q", "NASDAQ", second.Exchange)
	}
	if second.ListStatus != "L" {
		t.Errorf("expected list_status %q, got %q", "L", second.ListStatus)
	}
	if second.Type != "ETF" {
		t.Errorf("expected type %q, got %q", "ETF", second.Type)
	}
}

func TestFundUSETFBasicAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name","enname","exchange","list_date","delist_date","list_status","type","setup_country","mgr_name","custod_name","invest_goal","fund_class_oper","fund_type","invest_field","invest_strat","divi_type","divi_freq","index_code","index_name","curr_type","is_lever","lever_mult","lever_adjust_freq","min_pur_redem_unit","min_pur_redem_cost","fund_desc"],"items":[["ts_code","name","enname","exchange","list_date","delist_date","list_status","type","setup_country","mgr_name","custod_name","invest_goal","fund_class_oper","fund_type","invest_field","invest_strat","divi_type","divi_freq","index_code","index_name","curr_type","is_lever","lever_mult","lever_adjust_freq","min_pur_redem_unit","min_pur_redem_cost","fund_desc"]]}}`))
	})

	items, err := api.USETFBasic(context.Background(), &FundUSETFBasicParams{
		TSCode: "VOX",
		Fields: FundUSETFBasicFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,name,enname,exchange,list_date,delist_date,list_status,type,setup_country,mgr_name,custod_name,invest_goal,fund_class_oper,fund_type,invest_field,invest_strat,divi_type,divi_freq,index_code,index_name,curr_type,is_lever,lever_mult,lever_adjust_freq,min_pur_redem_unit,min_pur_redem_cost,fund_desc"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundUSETFBasicItem{
		TSCode:          "ts_code",
		Name:            "name",
		Enname:          "enname",
		Exchange:        "exchange",
		ListDate:        "list_date",
		DelistDate:      "delist_date",
		ListStatus:      "list_status",
		Type:            "type",
		SetupCountry:    "setup_country",
		MgrName:         "mgr_name",
		CustodName:      "custod_name",
		InvestGoal:      "invest_goal",
		FundClassOper:   "fund_class_oper",
		FundType:        "fund_type",
		InvestField:     "invest_field",
		InvestStrat:     "invest_strat",
		DiviType:        "divi_type",
		DiviFreq:        "divi_freq",
		IndexCode:       "index_code",
		IndexName:       "index_name",
		CurrType:        "curr_type",
		IsLever:         "is_lever",
		LeverMult:       "lever_mult",
		LeverAdjustFreq: "lever_adjust_freq",
		MinPurRedemUnit: "min_pur_redem_unit",
		MinPurRedemCost: "min_pur_redem_cost",
		FundDesc:        "fund_desc",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundUSETFBasicAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.USETFBasic(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundUSETFBasicWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.USETFBasic(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundUSETFBasicAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.USETFBasic(context.Background(), &FundUSETFBasicParams{
		TSCode:     "VOX",
		ListDate:   "20150901",
		ListStatus: FundUSETFBasicListStatusListed,
		Exchange:   FundUSETFBasicExchangeNASDAQ,
		MgrName:    "Vanguard",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":     "VOX",
		"list_date":   "20150901",
		"list_status": "L",
		"exchange":    "NASDAQ",
		"mgr_name":    "Vanguard",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundUSETFBasicInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundUSETFBasicParams
	}{
		{"list_date with dashes", &FundUSETFBasicParams{TSCode: "VOX", ListDate: "2018-05-02"}},
		{"list_date out of the calendar", &FundUSETFBasicParams{TSCode: "VOX", ListDate: "20180532"}},
		{"unknown list_status", &FundUSETFBasicParams{TSCode: "VOX", ListStatus: "X"}},
		{"unknown exchange", &FundUSETFBasicParams{TSCode: "VOX", Exchange: "SSE"}},
		{"unknown field", &FundUSETFBasicParams{TSCode: "VOX", Fields: []string{FundUSETFBasicFieldTSCode, "gross_margin"}}},
		{"empty field", &FundUSETFBasicParams{TSCode: "VOX", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USETFBasic(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundUSETFBasicInvalidRequestOption(t *testing.T) {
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

	params := &FundUSETFBasicParams{
		TSCode: "VOX",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.USETFBasic(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundUSETFBasicDoesNotPaginate(t *testing.T) {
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

	if _, err := api.USETFBasic(context.Background(), &FundUSETFBasicParams{
		TSCode: "VOX",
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

func TestFundUSETFBasicDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","name"],"items":[["600000.SH",123]]}}`))
	})

	items, err := api.USETFBasic(context.Background(), &FundUSETFBasicParams{
		TSCode: "VOX",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundUSETFBasicParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundUSETFBasicParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundUSETFBasicParams{
				TSCode:     "VOX",
				ListDate:   "20150901",
				ListStatus: FundUSETFBasicListStatusListed,
				Exchange:   FundUSETFBasicExchangeNASDAQ,
				MgrName:    "Vanguard",
			},
			want: `{"ts_code":"VOX","list_date":"20150901","list_status":"L","exchange":"NASDAQ","mgr_name":"Vanguard"}`,
		},
		{
			name:   "no parameter",
			params: FundUSETFBasicParams{},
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
