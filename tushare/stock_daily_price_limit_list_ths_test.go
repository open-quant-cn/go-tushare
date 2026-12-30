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

func TestStockDailyPriceLimitListTHS(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","lu_desc","tag","status"],"items":[["20241125","603518.SH","服装家纺+电商","首板","换手板"],["20241125","003036.SZ","高端纺织机械设备+近年来收购了2家公司","4天4板","T字板"]]}}`))
	})

	items, err := api.DailyPriceLimitListTHS(context.Background(), &StockDailyPriceLimitListTHSParams{
		TradeDate: "20241125",
		Fields: []string{
			StockDailyPriceLimitListTHSFieldTradeDate,
			StockDailyPriceLimitListTHSFieldTSCode,
			StockDailyPriceLimitListTHSFieldLuDesc,
			StockDailyPriceLimitListTHSFieldTag,
			StockDailyPriceLimitListTHSFieldStatus,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "limit_list_ths" {
		t.Fatalf("expected api_name %q, got %v", "limit_list_ths", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,lu_desc,tag,status" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,lu_desc,tag,status", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20241125" {
		t.Fatalf("expected trade_date %q, got %v", "20241125", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20241125" {
		t.Errorf("expected trade_date %q, got %q", "20241125", first.TradeDate)
	}
	if first.TSCode != "603518.SH" {
		t.Errorf("expected ts_code %q, got %q", "603518.SH", first.TSCode)
	}
	if first.LuDesc != "服装家纺+电商" {
		t.Errorf("expected lu_desc %q, got %q", "服装家纺+电商", first.LuDesc)
	}
	if first.Tag != "首板" {
		t.Errorf("expected tag %q, got %q", "首板", first.Tag)
	}
	if first.Status != "换手板" {
		t.Errorf("expected status %q, got %q", "换手板", first.Status)
	}

	second := items[1]
	if second.TradeDate != "20241125" {
		t.Errorf("expected trade_date %q, got %q", "20241125", second.TradeDate)
	}
	if second.TSCode != "003036.SZ" {
		t.Errorf("expected ts_code %q, got %q", "003036.SZ", second.TSCode)
	}
	if second.LuDesc != "高端纺织机械设备+近年来收购了2家公司" {
		t.Errorf("expected lu_desc %q, got %q", "高端纺织机械设备+近年来收购了2家公司", second.LuDesc)
	}
	if second.Tag != "4天4板" {
		t.Errorf("expected tag %q, got %q", "4天4板", second.Tag)
	}
	if second.Status != "T字板" {
		t.Errorf("expected status %q, got %q", "T字板", second.Status)
	}
}

func TestStockDailyPriceLimitListTHSAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","price","pct_chg","open_num","lu_desc","limit_type","tag","status","first_lu_time","last_lu_time","first_ld_time","last_ld_time","limit_order","limit_amount","turnover_rate","free_float","lu_limit_order","limit_up_suc_rate","turnover","rise_rate","sum_float","market_type"],"items":[["trade_date","ts_code","name",4.5,5.5,6,"lu_desc","limit_type","tag","status","first_lu_time","last_lu_time","first_ld_time","last_ld_time",15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,"market_type"]]}}`))
	})

	items, err := api.DailyPriceLimitListTHS(context.Background(), &StockDailyPriceLimitListTHSParams{
		TradeDate: "20241125",
		Fields:    StockDailyPriceLimitListTHSFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,name,price,pct_chg,open_num,lu_desc,limit_type,tag,status,first_lu_time,last_lu_time,first_ld_time,last_ld_time,limit_order,limit_amount,turnover_rate,free_float,lu_limit_order,limit_up_suc_rate,turnover,rise_rate,sum_float,market_type"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyPriceLimitListTHSItem{
		TradeDate:      "trade_date",
		TSCode:         "ts_code",
		Name:           "name",
		Price:          4.5,
		PctChg:         5.5,
		OpenNum:        6,
		LuDesc:         "lu_desc",
		LimitType:      "limit_type",
		Tag:            "tag",
		Status:         "status",
		FirstLuTime:    "first_lu_time",
		LastLuTime:     "last_lu_time",
		FirstLdTime:    "first_ld_time",
		LastLdTime:     "last_ld_time",
		LimitOrder:     15.5,
		LimitAmount:    16.5,
		TurnoverRate:   17.5,
		FreeFloat:      18.5,
		LuLimitOrder:   19.5,
		LimitUpSucRate: 20.5,
		Turnover:       21.5,
		RiseRate:       22.5,
		SumFloat:       23.5,
		MarketType:     "market_type",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyPriceLimitListTHSAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyPriceLimitListTHS(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyPriceLimitListTHSWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyPriceLimitListTHS(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyPriceLimitListTHSAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyPriceLimitListTHS(context.Background(), &StockDailyPriceLimitListTHSParams{
		TradeDate: "20241125",
		TSCode:    "600000.SH",
		LimitType: StockDailyPriceLimitListTHSLimitTypeLimitUpPool,
		Market:    StockDailyPriceLimitListTHSMarketHS,
		StartDate: "20241124",
		EndDate:   "20241125",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20241125",
		"ts_code":    "600000.SH",
		"limit_type": "涨停池",
		"market":     "HS",
		"start_date": "20241124",
		"end_date":   "20241125",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyPriceLimitListTHSInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyPriceLimitListTHSParams
	}{
		{"trade_date with dashes", &StockDailyPriceLimitListTHSParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyPriceLimitListTHSParams{TradeDate: "20180532"}},
		{"ts_code without suffix", &StockDailyPriceLimitListTHSParams{TradeDate: "20241125", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockDailyPriceLimitListTHSParams{TradeDate: "20241125", TSCode: "600000.HK"}},
		{"ts_code with a space", &StockDailyPriceLimitListTHSParams{TradeDate: "20241125", TSCode: "600000.SH, 600036.SH"}},
		{"unknown limit_type", &StockDailyPriceLimitListTHSParams{TradeDate: "20241125", LimitType: "未知"}},
		{"unknown market", &StockDailyPriceLimitListTHSParams{TradeDate: "20241125", Market: "UNKNOWN"}},
		{"start_date with dashes", &StockDailyPriceLimitListTHSParams{TradeDate: "20241125", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyPriceLimitListTHSParams{TradeDate: "20241125", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyPriceLimitListTHSParams{TradeDate: "20241125", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyPriceLimitListTHSParams{TradeDate: "20241125", EndDate: "20180532"}},
		{"unknown field", &StockDailyPriceLimitListTHSParams{TradeDate: "20241125", Fields: []string{StockDailyPriceLimitListTHSFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockDailyPriceLimitListTHSParams{TradeDate: "20241125", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyPriceLimitListTHS(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyPriceLimitListTHSInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyPriceLimitListTHSParams{
		TradeDate: "20241125",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyPriceLimitListTHS(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyPriceLimitListTHSDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyPriceLimitListTHS(context.Background(), &StockDailyPriceLimitListTHSParams{
		TradeDate: "20241125",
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

func TestStockDailyPriceLimitListTHSDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","price"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyPriceLimitListTHS(context.Background(), &StockDailyPriceLimitListTHSParams{
		TradeDate: "20241125",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyPriceLimitListTHSParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyPriceLimitListTHSParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyPriceLimitListTHSParams{
				TradeDate: "20241125",
				TSCode:    "600000.SH",
				LimitType: StockDailyPriceLimitListTHSLimitTypeLimitUpPool,
				Market:    StockDailyPriceLimitListTHSMarketHS,
				StartDate: "20241124",
				EndDate:   "20241125",
			},
			want: `{"trade_date":"20241125","ts_code":"600000.SH","limit_type":"涨停池","market":"HS","start_date":"20241124","end_date":"20241125"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyPriceLimitListTHSParams{},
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
