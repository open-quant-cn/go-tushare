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

func TestStockSectorDailyBarTS(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","open","high","low","close"],"items":[["801417.TS","20261217",953.62213,972.27423,916.1981,919.14557],["801416.TS","20261217",1007.4125,1023.8332,998.8489,1006.44684]]}}`))
	})

	items, err := api.SectorDailyBarTS(context.Background(), &StockSectorDailyBarTSParams{
		TradeDate: "20261217",
		Fields: []string{
			StockSectorDailyBarTSFieldTSCode,
			StockSectorDailyBarTSFieldTradeDate,
			StockSectorDailyBarTSFieldOpen,
			StockSectorDailyBarTSFieldHigh,
			StockSectorDailyBarTSFieldLow,
			StockSectorDailyBarTSFieldClose,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "ts_daily" {
		t.Fatalf("expected api_name %q, got %v", "ts_daily", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,open,high,low,close" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,open,high,low,close", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20261217" {
		t.Fatalf("expected trade_date %q, got %v", "20261217", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "801417.TS" {
		t.Errorf("expected ts_code %q, got %q", "801417.TS", first.TSCode)
	}
	if first.TradeDate != "20261217" {
		t.Errorf("expected trade_date %q, got %q", "20261217", first.TradeDate)
	}
	if first.Open != 953.62213 {
		t.Errorf("expected open %v, got %v", 953.62213, first.Open)
	}
	if first.High != 972.27423 {
		t.Errorf("expected high %v, got %v", 972.27423, first.High)
	}
	if first.Low != 916.1981 {
		t.Errorf("expected low %v, got %v", 916.1981, first.Low)
	}
	if first.Close != 919.14557 {
		t.Errorf("expected close %v, got %v", 919.14557, first.Close)
	}

	second := items[1]
	if second.TSCode != "801416.TS" {
		t.Errorf("expected ts_code %q, got %q", "801416.TS", second.TSCode)
	}
	if second.TradeDate != "20261217" {
		t.Errorf("expected trade_date %q, got %q", "20261217", second.TradeDate)
	}
	if second.Open != 1007.4125 {
		t.Errorf("expected open %v, got %v", 1007.4125, second.Open)
	}
	if second.High != 1023.8332 {
		t.Errorf("expected high %v, got %v", 1023.8332, second.High)
	}
	if second.Low != 998.8489 {
		t.Errorf("expected low %v, got %v", 998.8489, second.Low)
	}
	if second.Close != 1006.44684 {
		t.Errorf("expected close %v, got %v", 1006.44684, second.Close)
	}
}

func TestStockSectorDailyBarTSAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","open","high","low","close","pre_close","pct_change","vol","amount","rise","vol_ratio","turnover_rate","swing","up_num","down_num","limit_up_num","limit_down_num","pe","pb","float_mv","total_mv","lu_days","day3","day5","day10","day20","day60","mtd","ytd","year1","new_high_low20","new_high_low60"],"items":[["ts_code","trade_date",3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15,16,17,18,"pe","pb",21.5,22.5,23,24.5,25.5,26.5,27.5,28.5,29.5,30.5,31.5,"new_high_low20","new_high_low60"]]}}`))
	})

	items, err := api.SectorDailyBarTS(context.Background(), &StockSectorDailyBarTSParams{
		TradeDate: "20261217",
		Fields:    StockSectorDailyBarTSFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,open,high,low,close,pre_close,pct_change,vol,amount,rise,vol_ratio,turnover_rate,swing,up_num,down_num,limit_up_num,limit_down_num,pe,pb,float_mv,total_mv,lu_days,day3,day5,day10,day20,day60,mtd,ytd,year1,new_high_low20,new_high_low60"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSectorDailyBarTSItem{
		TSCode:       "ts_code",
		TradeDate:    "trade_date",
		Open:         3.5,
		High:         4.5,
		Low:          5.5,
		Close:        6.5,
		PreClose:     7.5,
		PctChange:    8.5,
		Vol:          9.5,
		Amount:       10.5,
		Rise:         11.5,
		VolRatio:     12.5,
		TurnoverRate: 13.5,
		Swing:        14.5,
		UpNum:        15,
		DownNum:      16,
		LimitUpNum:   17,
		LimitDownNum: 18,
		PE:           "pe",
		PB:           "pb",
		FloatMV:      21.5,
		TotalMV:      22.5,
		LuDays:       23,
		Day3:         24.5,
		Day5:         25.5,
		Day10:        26.5,
		Day20:        27.5,
		Day60:        28.5,
		Mtd:          29.5,
		Ytd:          30.5,
		Year1:        31.5,
		NewHighLow20: "new_high_low20",
		NewHighLow60: "new_high_low60",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSectorDailyBarTSAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SectorDailyBarTS(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSectorDailyBarTSWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SectorDailyBarTS(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSectorDailyBarTSAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SectorDailyBarTS(context.Background(), &StockSectorDailyBarTSParams{
		TSCode:    "801417.TS",
		TradeDate: "20261217",
		StartDate: "20261216",
		EndDate:   "20261217",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "801417.TS",
		"trade_date": "20261217",
		"start_date": "20261216",
		"end_date":   "20261217",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSectorDailyBarTSInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSectorDailyBarTSParams
	}{
		{"trade_date with dashes", &StockSectorDailyBarTSParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockSectorDailyBarTSParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockSectorDailyBarTSParams{TradeDate: "20261217", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockSectorDailyBarTSParams{TradeDate: "20261217", StartDate: "20180532"}},
		{"end_date with dashes", &StockSectorDailyBarTSParams{TradeDate: "20261217", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockSectorDailyBarTSParams{TradeDate: "20261217", EndDate: "20180532"}},
		{"unknown field", &StockSectorDailyBarTSParams{TradeDate: "20261217", Fields: []string{StockSectorDailyBarTSFieldTSCode, "gross_margin"}}},
		{"empty field", &StockSectorDailyBarTSParams{TradeDate: "20261217", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorDailyBarTS(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorDailyBarTSInvalidRequestOption(t *testing.T) {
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

	params := &StockSectorDailyBarTSParams{
		TradeDate: "20261217",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorDailyBarTS(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorDailyBarTSDoesNotPaginate(t *testing.T) {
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

	if _, err := api.SectorDailyBarTS(context.Background(), &StockSectorDailyBarTSParams{
		TradeDate: "20261217",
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

func TestStockSectorDailyBarTSDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","open"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.SectorDailyBarTS(context.Background(), &StockSectorDailyBarTSParams{
		TradeDate: "20261217",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSectorDailyBarTSParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSectorDailyBarTSParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSectorDailyBarTSParams{
				TSCode:    "801417.TS",
				TradeDate: "20261217",
				StartDate: "20261216",
				EndDate:   "20261217",
			},
			want: `{"ts_code":"801417.TS","trade_date":"20261217","start_date":"20261216","end_date":"20261217"}`,
		},
		{
			name:   "no parameter",
			params: StockSectorDailyBarTSParams{},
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
