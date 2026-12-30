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

func TestStockSectorDailyBarTDX(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","open","high","low","pct_change"],"items":[["880728.TDX","20250513",1234.56,1230.12,1240.88,1225.4,0.45],["880355.TDX","20250513",2345.67,2340.11,2360.22,2330.33,-0.32]]}}`))
	})

	items, err := api.SectorDailyBarTDX(context.Background(), &StockSectorDailyBarTDXParams{
		TradeDate: "20250513",
		Fields: []string{
			StockSectorDailyBarTDXFieldTSCode,
			StockSectorDailyBarTDXFieldTradeDate,
			StockSectorDailyBarTDXFieldClose,
			StockSectorDailyBarTDXFieldOpen,
			StockSectorDailyBarTDXFieldHigh,
			StockSectorDailyBarTDXFieldLow,
			StockSectorDailyBarTDXFieldPctChange,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "tdx_daily" {
		t.Fatalf("expected api_name %q, got %v", "tdx_daily", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,close,open,high,low,pct_change" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,close,open,high,low,pct_change", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20250513" {
		t.Fatalf("expected trade_date %q, got %v", "20250513", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "880728.TDX" {
		t.Errorf("expected ts_code %q, got %q", "880728.TDX", first.TSCode)
	}
	if first.TradeDate != "20250513" {
		t.Errorf("expected trade_date %q, got %q", "20250513", first.TradeDate)
	}
	if first.Close != 1234.56 {
		t.Errorf("expected close %v, got %v", 1234.56, first.Close)
	}
	if first.Open != 1230.12 {
		t.Errorf("expected open %v, got %v", 1230.12, first.Open)
	}
	if first.High != 1240.88 {
		t.Errorf("expected high %v, got %v", 1240.88, first.High)
	}
	if first.Low != 1225.4 {
		t.Errorf("expected low %v, got %v", 1225.4, first.Low)
	}
	if first.PctChange != 0.45 {
		t.Errorf("expected pct_change %v, got %v", 0.45, first.PctChange)
	}

	second := items[1]
	if second.TSCode != "880355.TDX" {
		t.Errorf("expected ts_code %q, got %q", "880355.TDX", second.TSCode)
	}
	if second.TradeDate != "20250513" {
		t.Errorf("expected trade_date %q, got %q", "20250513", second.TradeDate)
	}
	if second.Close != 2345.67 {
		t.Errorf("expected close %v, got %v", 2345.67, second.Close)
	}
	if second.Open != 2340.11 {
		t.Errorf("expected open %v, got %v", 2340.11, second.Open)
	}
	if second.High != 2360.22 {
		t.Errorf("expected high %v, got %v", 2360.22, second.High)
	}
	if second.Low != 2330.33 {
		t.Errorf("expected low %v, got %v", 2330.33, second.Low)
	}
	if second.PctChange != -0.32 {
		t.Errorf("expected pct_change %v, got %v", -0.32, second.PctChange)
	}
}

func TestStockSectorDailyBarTDXAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","close","open","high","low","pre_close","change","pct_change","vol","amount","rise","vol_ratio","turnover_rate","swing","up_num","down_num","limit_up_num","limit_down_num","lu_days","3day","5day","10day","20day","60day","mtd","ytd","1year","pe","pb","float_mv","ab_total_mv","float_share","total_share","bm_buy_net","bm_buy_ratio","bm_net","bm_ratio"],"items":[["ts_code","trade_date",3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,"rise",13.5,14.5,15.5,16,17,18,19,20,21.5,22.5,23.5,24.5,25.5,26.5,27.5,28.5,"pe","pb",31.5,32.5,33.5,34.5,35.5,36.5,37.5,38.5]]}}`))
	})

	items, err := api.SectorDailyBarTDX(context.Background(), &StockSectorDailyBarTDXParams{
		TradeDate: "20250513",
		Fields:    StockSectorDailyBarTDXFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,close,open,high,low,pre_close,change,pct_change,vol,amount,rise,vol_ratio,turnover_rate,swing,up_num,down_num,limit_up_num,limit_down_num,lu_days,3day,5day,10day,20day,60day,mtd,ytd,1year,pe,pb,float_mv,ab_total_mv,float_share,total_share,bm_buy_net,bm_buy_ratio,bm_net,bm_ratio"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockSectorDailyBarTDXItem{
		TSCode:       "ts_code",
		TradeDate:    "trade_date",
		Close:        3.5,
		Open:         4.5,
		High:         5.5,
		Low:          6.5,
		PreClose:     7.5,
		Change:       8.5,
		PctChange:    9.5,
		Vol:          10.5,
		Amount:       11.5,
		Rise:         "rise",
		VolRatio:     13.5,
		TurnoverRate: 14.5,
		Swing:        15.5,
		UpNum:        16,
		DownNum:      17,
		LimitUpNum:   18,
		LimitDownNum: 19,
		LuDays:       20,
		Day3:         21.5,
		Day5:         22.5,
		Day10:        23.5,
		Day20:        24.5,
		Day60:        25.5,
		Mtd:          26.5,
		Ytd:          27.5,
		Year1:        28.5,
		PE:           "pe",
		PB:           "pb",
		FloatMV:      31.5,
		AbTotalMV:    32.5,
		FloatShare:   33.5,
		TotalShare:   34.5,
		BmBuyNet:     35.5,
		BmBuyRatio:   36.5,
		BmNet:        37.5,
		BmRatio:      38.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockSectorDailyBarTDXAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.SectorDailyBarTDX(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockSectorDailyBarTDXWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.SectorDailyBarTDX(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockSectorDailyBarTDXAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.SectorDailyBarTDX(context.Background(), &StockSectorDailyBarTDXParams{
		TSCode:    "880728.TDX",
		TradeDate: "20250513",
		StartDate: "20250512",
		EndDate:   "20250513",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "880728.TDX",
		"trade_date": "20250513",
		"start_date": "20250512",
		"end_date":   "20250513",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockSectorDailyBarTDXInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockSectorDailyBarTDXParams
	}{
		{"trade_date with dashes", &StockSectorDailyBarTDXParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockSectorDailyBarTDXParams{TradeDate: "20180532"}},
		{"start_date with dashes", &StockSectorDailyBarTDXParams{TradeDate: "20250513", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockSectorDailyBarTDXParams{TradeDate: "20250513", StartDate: "20180532"}},
		{"end_date with dashes", &StockSectorDailyBarTDXParams{TradeDate: "20250513", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockSectorDailyBarTDXParams{TradeDate: "20250513", EndDate: "20180532"}},
		{"unknown field", &StockSectorDailyBarTDXParams{TradeDate: "20250513", Fields: []string{StockSectorDailyBarTDXFieldTSCode, "gross_margin"}}},
		{"empty field", &StockSectorDailyBarTDXParams{TradeDate: "20250513", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorDailyBarTDX(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorDailyBarTDXInvalidRequestOption(t *testing.T) {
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

	params := &StockSectorDailyBarTDXParams{
		TradeDate: "20250513",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.SectorDailyBarTDX(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockSectorDailyBarTDXDoesNotPaginate(t *testing.T) {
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

	if _, err := api.SectorDailyBarTDX(context.Background(), &StockSectorDailyBarTDXParams{
		TradeDate: "20250513",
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

func TestStockSectorDailyBarTDXDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","close"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.SectorDailyBarTDX(context.Background(), &StockSectorDailyBarTDXParams{
		TradeDate: "20250513",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockSectorDailyBarTDXParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockSectorDailyBarTDXParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockSectorDailyBarTDXParams{
				TSCode:    "880728.TDX",
				TradeDate: "20250513",
				StartDate: "20250512",
				EndDate:   "20250513",
			},
			want: `{"ts_code":"880728.TDX","trade_date":"20250513","start_date":"20250512","end_date":"20250513"}`,
		},
		{
			name:   "no parameter",
			params: StockSectorDailyBarTDXParams{},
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
