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

func TestFundETFDailyPCFConstituentSZ(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","con_code","con_name","qty","sub_flag","cpr","rdr","sub_cc","red_cc","exchange"],"items":[["20260625","159051.SZ","159900.SZ","申赎现金",0,"必须",0.0,0.0,512407.5,141173.9,"SZ"],["20260625","159051.SZ","000710.SZ","贝瑞基因",400,"允许",34.0,0.0,0.0,0.0,"SZ"]]}}`))
	})

	items, err := api.ETFDailyPCFConstituentSZ(context.Background(), &FundETFDailyPCFConstituentSZParams{
		TSCode: "159051.SZ",
		Fields: []string{
			FundETFDailyPCFConstituentSZFieldTradeDate,
			FundETFDailyPCFConstituentSZFieldTSCode,
			FundETFDailyPCFConstituentSZFieldConCode,
			FundETFDailyPCFConstituentSZFieldConName,
			FundETFDailyPCFConstituentSZFieldQty,
			FundETFDailyPCFConstituentSZFieldSubFlag,
			FundETFDailyPCFConstituentSZFieldCpr,
			FundETFDailyPCFConstituentSZFieldRdr,
			FundETFDailyPCFConstituentSZFieldSubCc,
			FundETFDailyPCFConstituentSZFieldRedCc,
			FundETFDailyPCFConstituentSZFieldExchange,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "etf_sz_cons" {
		t.Fatalf("expected api_name %q, got %v", "etf_sz_cons", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,con_code,con_name,qty,sub_flag,cpr,rdr,sub_cc,red_cc,exchange" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,con_code,con_name,qty,sub_flag,cpr,rdr,sub_cc,red_cc,exchange", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "159051.SZ" {
		t.Fatalf("expected ts_code %q, got %v", "159051.SZ", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20260625" {
		t.Errorf("expected trade_date %q, got %q", "20260625", first.TradeDate)
	}
	if first.TSCode != "159051.SZ" {
		t.Errorf("expected ts_code %q, got %q", "159051.SZ", first.TSCode)
	}
	if first.ConCode != "159900.SZ" {
		t.Errorf("expected con_code %q, got %q", "159900.SZ", first.ConCode)
	}
	if first.ConName != "申赎现金" {
		t.Errorf("expected con_name %q, got %q", "申赎现金", first.ConName)
	}
	if first.Qty != 0 {
		t.Errorf("expected qty %v, got %v", 0, first.Qty)
	}
	if first.SubFlag != "必须" {
		t.Errorf("expected sub_flag %q, got %q", "必须", first.SubFlag)
	}
	if first.Cpr != 0.0 {
		t.Errorf("expected cpr %v, got %v", 0.0, first.Cpr)
	}
	if first.Rdr != 0.0 {
		t.Errorf("expected rdr %v, got %v", 0.0, first.Rdr)
	}
	if first.SubCc != 512407.5 {
		t.Errorf("expected sub_cc %v, got %v", 512407.5, first.SubCc)
	}
	if first.RedCc != 141173.9 {
		t.Errorf("expected red_cc %v, got %v", 141173.9, first.RedCc)
	}
	if first.Exchange != "SZ" {
		t.Errorf("expected exchange %q, got %q", "SZ", first.Exchange)
	}

	second := items[1]
	if second.TradeDate != "20260625" {
		t.Errorf("expected trade_date %q, got %q", "20260625", second.TradeDate)
	}
	if second.TSCode != "159051.SZ" {
		t.Errorf("expected ts_code %q, got %q", "159051.SZ", second.TSCode)
	}
	if second.ConCode != "000710.SZ" {
		t.Errorf("expected con_code %q, got %q", "000710.SZ", second.ConCode)
	}
	if second.ConName != "贝瑞基因" {
		t.Errorf("expected con_name %q, got %q", "贝瑞基因", second.ConName)
	}
	if second.Qty != 400 {
		t.Errorf("expected qty %v, got %v", 400, second.Qty)
	}
	if second.SubFlag != "允许" {
		t.Errorf("expected sub_flag %q, got %q", "允许", second.SubFlag)
	}
	if second.Cpr != 34.0 {
		t.Errorf("expected cpr %v, got %v", 34.0, second.Cpr)
	}
	if second.Rdr != 0.0 {
		t.Errorf("expected rdr %v, got %v", 0.0, second.Rdr)
	}
	if second.SubCc != 0.0 {
		t.Errorf("expected sub_cc %v, got %v", 0.0, second.SubCc)
	}
	if second.RedCc != 0.0 {
		t.Errorf("expected red_cc %v, got %v", 0.0, second.RedCc)
	}
	if second.Exchange != "SZ" {
		t.Errorf("expected exchange %q, got %q", "SZ", second.Exchange)
	}
}

func TestFundETFDailyPCFConstituentSZAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","con_code","con_name","qty","sub_flag","cpr","rdr","sub_cc","red_cc","exchange"],"items":[["trade_date","ts_code","con_code","con_name",5,"sub_flag",7.5,8.5,9.5,10.5,"exchange"]]}}`))
	})

	items, err := api.ETFDailyPCFConstituentSZ(context.Background(), &FundETFDailyPCFConstituentSZParams{
		TSCode: "159051.SZ",
		Fields: FundETFDailyPCFConstituentSZFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,con_code,con_name,qty,sub_flag,cpr,rdr,sub_cc,red_cc,exchange"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundETFDailyPCFConstituentSZItem{
		TradeDate: "trade_date",
		TSCode:    "ts_code",
		ConCode:   "con_code",
		ConName:   "con_name",
		Qty:       5,
		SubFlag:   "sub_flag",
		Cpr:       7.5,
		Rdr:       8.5,
		SubCc:     9.5,
		RedCc:     10.5,
		Exchange:  "exchange",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundETFDailyPCFConstituentSZAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ETFDailyPCFConstituentSZ(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundETFDailyPCFConstituentSZWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ETFDailyPCFConstituentSZ(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundETFDailyPCFConstituentSZAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ETFDailyPCFConstituentSZ(context.Background(), &FundETFDailyPCFConstituentSZParams{
		TSCode:    "159051.SZ",
		TradeDate: "20260625",
		ConCode:   "000710.SZ",
		StartDate: "20260601",
		EndDate:   "20260625",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "159051.SZ",
		"trade_date": "20260625",
		"con_code":   "000710.SZ",
		"start_date": "20260601",
		"end_date":   "20260625",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundETFDailyPCFConstituentSZInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundETFDailyPCFConstituentSZParams
	}{
		{"ts_code without suffix", &FundETFDailyPCFConstituentSZParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &FundETFDailyPCFConstituentSZParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &FundETFDailyPCFConstituentSZParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &FundETFDailyPCFConstituentSZParams{TSCode: "159051.SZ", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &FundETFDailyPCFConstituentSZParams{TSCode: "159051.SZ", TradeDate: "20180532"}},
		{"start_date with dashes", &FundETFDailyPCFConstituentSZParams{TSCode: "159051.SZ", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &FundETFDailyPCFConstituentSZParams{TSCode: "159051.SZ", StartDate: "20180532"}},
		{"end_date with dashes", &FundETFDailyPCFConstituentSZParams{TSCode: "159051.SZ", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &FundETFDailyPCFConstituentSZParams{TSCode: "159051.SZ", EndDate: "20180532"}},
		{"unknown field", &FundETFDailyPCFConstituentSZParams{TSCode: "159051.SZ", Fields: []string{FundETFDailyPCFConstituentSZFieldTradeDate, "gross_margin"}}},
		{"empty field", &FundETFDailyPCFConstituentSZParams{TSCode: "159051.SZ", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFDailyPCFConstituentSZ(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFDailyPCFConstituentSZInvalidRequestOption(t *testing.T) {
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

	params := &FundETFDailyPCFConstituentSZParams{
		TSCode: "159051.SZ",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFDailyPCFConstituentSZ(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFDailyPCFConstituentSZDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ETFDailyPCFConstituentSZ(context.Background(), &FundETFDailyPCFConstituentSZParams{
		TSCode: "159051.SZ",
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

func TestFundETFDailyPCFConstituentSZDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","qty"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ETFDailyPCFConstituentSZ(context.Background(), &FundETFDailyPCFConstituentSZParams{
		TSCode: "159051.SZ",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundETFDailyPCFConstituentSZParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundETFDailyPCFConstituentSZParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundETFDailyPCFConstituentSZParams{
				TSCode:    "159051.SZ",
				TradeDate: "20260625",
				ConCode:   "000710.SZ",
				StartDate: "20260601",
				EndDate:   "20260625",
			},
			want: `{"ts_code":"159051.SZ","trade_date":"20260625","con_code":"000710.SZ","start_date":"20260601","end_date":"20260625"}`,
		},
		{
			name:   "no parameter",
			params: FundETFDailyPCFConstituentSZParams{},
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
