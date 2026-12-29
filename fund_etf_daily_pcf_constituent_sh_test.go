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

func TestFundETFDailyPCFConstituentSH(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","con_code","con_name","qty","sub_flag","cpr","rdr","sca","exchange"],"items":[["20260615","517030.SH","000001.SZ","平安银行",1100,"允许","15","60","12364.000","SZ"],["20260615","517030.SH","00001.HK","长和",0,"必须","-","-","0.000","HK"]]}}`))
	})

	items, err := api.ETFDailyPCFConstituentSH(context.Background(), &FundETFDailyPCFConstituentSHParams{
		TSCode: "517030.SH",
		Fields: []string{
			FundETFDailyPCFConstituentSHFieldTradeDate,
			FundETFDailyPCFConstituentSHFieldTSCode,
			FundETFDailyPCFConstituentSHFieldConCode,
			FundETFDailyPCFConstituentSHFieldConName,
			FundETFDailyPCFConstituentSHFieldQty,
			FundETFDailyPCFConstituentSHFieldSubFlag,
			FundETFDailyPCFConstituentSHFieldCpr,
			FundETFDailyPCFConstituentSHFieldRdr,
			FundETFDailyPCFConstituentSHFieldSca,
			FundETFDailyPCFConstituentSHFieldExchange,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "etf_sh_cons" {
		t.Fatalf("expected api_name %q, got %v", "etf_sh_cons", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,con_code,con_name,qty,sub_flag,cpr,rdr,sca,exchange" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,con_code,con_name,qty,sub_flag,cpr,rdr,sca,exchange", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "517030.SH" {
		t.Fatalf("expected ts_code %q, got %v", "517030.SH", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20260615" {
		t.Errorf("expected trade_date %q, got %q", "20260615", first.TradeDate)
	}
	if first.TSCode != "517030.SH" {
		t.Errorf("expected ts_code %q, got %q", "517030.SH", first.TSCode)
	}
	if first.ConCode != "000001.SZ" {
		t.Errorf("expected con_code %q, got %q", "000001.SZ", first.ConCode)
	}
	if first.ConName != "平安银行" {
		t.Errorf("expected con_name %q, got %q", "平安银行", first.ConName)
	}
	if first.Qty != 1100 {
		t.Errorf("expected qty %v, got %v", 1100, first.Qty)
	}
	if first.SubFlag != "允许" {
		t.Errorf("expected sub_flag %q, got %q", "允许", first.SubFlag)
	}
	if first.Cpr != "15" {
		t.Errorf("expected cpr %q, got %q", "15", first.Cpr)
	}
	if first.Rdr != "60" {
		t.Errorf("expected rdr %q, got %q", "60", first.Rdr)
	}
	if first.Sca != "12364.000" {
		t.Errorf("expected sca %q, got %q", "12364.000", first.Sca)
	}
	if first.Exchange != "SZ" {
		t.Errorf("expected exchange %q, got %q", "SZ", first.Exchange)
	}

	second := items[1]
	if second.TradeDate != "20260615" {
		t.Errorf("expected trade_date %q, got %q", "20260615", second.TradeDate)
	}
	if second.TSCode != "517030.SH" {
		t.Errorf("expected ts_code %q, got %q", "517030.SH", second.TSCode)
	}
	if second.ConCode != "00001.HK" {
		t.Errorf("expected con_code %q, got %q", "00001.HK", second.ConCode)
	}
	if second.ConName != "长和" {
		t.Errorf("expected con_name %q, got %q", "长和", second.ConName)
	}
	if second.Qty != 0 {
		t.Errorf("expected qty %v, got %v", 0, second.Qty)
	}
	if second.SubFlag != "必须" {
		t.Errorf("expected sub_flag %q, got %q", "必须", second.SubFlag)
	}
	if second.Cpr != "-" {
		t.Errorf("expected cpr %q, got %q", "-", second.Cpr)
	}
	if second.Rdr != "-" {
		t.Errorf("expected rdr %q, got %q", "-", second.Rdr)
	}
	if second.Sca != "0.000" {
		t.Errorf("expected sca %q, got %q", "0.000", second.Sca)
	}
	if second.Exchange != "HK" {
		t.Errorf("expected exchange %q, got %q", "HK", second.Exchange)
	}
}

func TestFundETFDailyPCFConstituentSHAllFields(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","con_code","con_name","qty","sub_flag","cpr","rdr","sca","exchange"],"items":[["trade_date","ts_code","con_code","con_name",5,"sub_flag","cpr","rdr","sca","exchange"]]}}`))
	})

	items, err := api.ETFDailyPCFConstituentSH(context.Background(), &FundETFDailyPCFConstituentSHParams{
		TSCode: "517030.SH",
		Fields: fundETFDailyPCFConstituentSHFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,con_code,con_name,qty,sub_flag,cpr,rdr,sca,exchange"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FundETFDailyPCFConstituentSHItem{
		TradeDate: "trade_date",
		TSCode:    "ts_code",
		ConCode:   "con_code",
		ConName:   "con_name",
		Qty:       5,
		SubFlag:   "sub_flag",
		Cpr:       "cpr",
		Rdr:       "rdr",
		Sca:       "sca",
		Exchange:  "exchange",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFundETFDailyPCFConstituentSHAPIError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ETFDailyPCFConstituentSH(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFundETFDailyPCFConstituentSHWithoutData(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ETFDailyPCFConstituentSH(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFundETFDailyPCFConstituentSHAllParams(t *testing.T) {
	var body map[string]any

	api := newFundTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ETFDailyPCFConstituentSH(context.Background(), &FundETFDailyPCFConstituentSHParams{
		TSCode:    "517030.SH",
		TradeDate: "20260615",
		ConCode:   "000001.SZ",
		StartDate: "20260601",
		EndDate:   "20260615",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "517030.SH",
		"trade_date": "20260615",
		"con_code":   "000001.SZ",
		"start_date": "20260601",
		"end_date":   "20260615",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestFundETFDailyPCFConstituentSHInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FundETFDailyPCFConstituentSHParams
	}{
		{"ts_code without suffix", &FundETFDailyPCFConstituentSHParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &FundETFDailyPCFConstituentSHParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &FundETFDailyPCFConstituentSHParams{TSCode: "600000.SH, 600036.SH"}},
		{"trade_date with dashes", &FundETFDailyPCFConstituentSHParams{TSCode: "517030.SH", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &FundETFDailyPCFConstituentSHParams{TSCode: "517030.SH", TradeDate: "20180532"}},
		{"start_date with dashes", &FundETFDailyPCFConstituentSHParams{TSCode: "517030.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &FundETFDailyPCFConstituentSHParams{TSCode: "517030.SH", StartDate: "20180532"}},
		{"end_date with dashes", &FundETFDailyPCFConstituentSHParams{TSCode: "517030.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &FundETFDailyPCFConstituentSHParams{TSCode: "517030.SH", EndDate: "20180532"}},
		{"unknown field", &FundETFDailyPCFConstituentSHParams{TSCode: "517030.SH", Fields: []string{FundETFDailyPCFConstituentSHFieldTradeDate, "gross_margin"}}},
		{"empty field", &FundETFDailyPCFConstituentSHParams{TSCode: "517030.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFDailyPCFConstituentSH(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFDailyPCFConstituentSHInvalidRequestOption(t *testing.T) {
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

	params := &FundETFDailyPCFConstituentSHParams{
		TSCode: "517030.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ETFDailyPCFConstituentSH(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFundETFDailyPCFConstituentSHDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ETFDailyPCFConstituentSH(context.Background(), &FundETFDailyPCFConstituentSHParams{
		TSCode: "517030.SH",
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

func TestFundETFDailyPCFConstituentSHDecodeError(t *testing.T) {
	api := newFundTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","qty"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ETFDailyPCFConstituentSH(context.Background(), &FundETFDailyPCFConstituentSHParams{
		TSCode: "517030.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFundETFDailyPCFConstituentSHParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FundETFDailyPCFConstituentSHParams
		want   string
	}{
		{
			name: "every parameter",
			params: FundETFDailyPCFConstituentSHParams{
				TSCode:    "517030.SH",
				TradeDate: "20260615",
				ConCode:   "000001.SZ",
				StartDate: "20260601",
				EndDate:   "20260615",
			},
			want: `{"ts_code":"517030.SH","trade_date":"20260615","con_code":"000001.SZ","start_date":"20260601","end_date":"20260615"}`,
		},
		{
			name:   "no parameter",
			params: FundETFDailyPCFConstituentSHParams{},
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
