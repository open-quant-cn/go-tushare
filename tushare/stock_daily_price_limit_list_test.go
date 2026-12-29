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

func TestStockDailyPriceLimitList(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","name","close","limit"],"items":[["20220615","000017.SZ","深中华A",3.65,"U"],["20220615","000025.SZ","特 力Ａ",29.54,"U"]]}}`))
	})

	items, err := api.DailyPriceLimitList(context.Background(), &StockDailyPriceLimitListParams{
		TradeDate: "20220615",
		Fields: []string{
			StockDailyPriceLimitListFieldTradeDate,
			StockDailyPriceLimitListFieldTSCode,
			StockDailyPriceLimitListFieldName,
			StockDailyPriceLimitListFieldClose,
			StockDailyPriceLimitListFieldLimit,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "limit_list_d" {
		t.Fatalf("expected api_name %q, got %v", "limit_list_d", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "trade_date,ts_code,name,close,limit" {
		t.Fatalf("expected fields %q, got %v", "trade_date,ts_code,name,close,limit", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["trade_date"]; got != "20220615" {
		t.Fatalf("expected trade_date %q, got %v", "20220615", got)
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TradeDate != "20220615" {
		t.Errorf("expected trade_date %q, got %q", "20220615", first.TradeDate)
	}
	if first.TSCode != "000017.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000017.SZ", first.TSCode)
	}
	if first.Name != "深中华A" {
		t.Errorf("expected name %q, got %q", "深中华A", first.Name)
	}
	if first.Close != 3.65 {
		t.Errorf("expected close %v, got %v", 3.65, first.Close)
	}
	if first.Limit != "U" {
		t.Errorf("expected limit %q, got %q", "U", first.Limit)
	}

	second := items[1]
	if second.TradeDate != "20220615" {
		t.Errorf("expected trade_date %q, got %q", "20220615", second.TradeDate)
	}
	if second.TSCode != "000025.SZ" {
		t.Errorf("expected ts_code %q, got %q", "000025.SZ", second.TSCode)
	}
	if second.Name != "特 力Ａ" {
		t.Errorf("expected name %q, got %q", "特 力Ａ", second.Name)
	}
	if second.Close != 29.54 {
		t.Errorf("expected close %v, got %v", 29.54, second.Close)
	}
	if second.Limit != "U" {
		t.Errorf("expected limit %q, got %q", "U", second.Limit)
	}
}

func TestStockDailyPriceLimitListAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["trade_date","ts_code","industry","name","close","pct_chg","amount","limit_amount","float_mv","total_mv","turnover_ratio","fd_amount","first_time","last_time","open_times","up_stat","limit_times","limit"],"items":[["trade_date","ts_code","industry","name",5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,"first_time","last_time",15,"up_stat",17,"limit"]]}}`))
	})

	items, err := api.DailyPriceLimitList(context.Background(), &StockDailyPriceLimitListParams{
		TradeDate: "20220615",
		Fields:    stockDailyPriceLimitListFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "trade_date,ts_code,industry,name,close,pct_chg,amount,limit_amount,float_mv,total_mv,turnover_ratio,fd_amount,first_time,last_time,open_times,up_stat,limit_times,limit"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockDailyPriceLimitListItem{
		TradeDate:     "trade_date",
		TSCode:        "ts_code",
		Industry:      "industry",
		Name:          "name",
		Close:         5.5,
		PctChg:        6.5,
		Amount:        7.5,
		LimitAmount:   8.5,
		FloatMV:       9.5,
		TotalMV:       10.5,
		TurnoverRatio: 11.5,
		FdAmount:      12.5,
		FirstTime:     "first_time",
		LastTime:      "last_time",
		OpenTimes:     15,
		UpStat:        "up_stat",
		LimitTimes:    17,
		Limit:         "limit",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockDailyPriceLimitListAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.DailyPriceLimitList(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockDailyPriceLimitListWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.DailyPriceLimitList(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockDailyPriceLimitListAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.DailyPriceLimitList(context.Background(), &StockDailyPriceLimitListParams{
		TradeDate: "20220615",
		TSCode:    "600000.SH",
		LimitType: StockDailyPriceLimitListLimitTypeUp,
		Exchange:  StockDailyPriceLimitListExchangeSH,
		StartDate: "20220614",
		EndDate:   "20220615",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"trade_date": "20220615",
		"ts_code":    "600000.SH",
		"limit_type": "U",
		"exchange":   "SH",
		"start_date": "20220614",
		"end_date":   "20220615",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockDailyPriceLimitListInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockDailyPriceLimitListParams
	}{
		{"trade_date with dashes", &StockDailyPriceLimitListParams{TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &StockDailyPriceLimitListParams{TradeDate: "20180532"}},
		{"ts_code without suffix", &StockDailyPriceLimitListParams{TradeDate: "20220615", TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockDailyPriceLimitListParams{TradeDate: "20220615", TSCode: "600000.HK"}},
		{"ts_code with a space", &StockDailyPriceLimitListParams{TradeDate: "20220615", TSCode: "600000.SH, 600036.SH"}},
		{"unknown limit_type", &StockDailyPriceLimitListParams{TradeDate: "20220615", LimitType: "X"}},
		{"unknown exchange", &StockDailyPriceLimitListParams{TradeDate: "20220615", Exchange: "SSE"}},
		{"start_date with dashes", &StockDailyPriceLimitListParams{TradeDate: "20220615", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockDailyPriceLimitListParams{TradeDate: "20220615", StartDate: "20180532"}},
		{"end_date with dashes", &StockDailyPriceLimitListParams{TradeDate: "20220615", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockDailyPriceLimitListParams{TradeDate: "20220615", EndDate: "20180532"}},
		{"unknown field", &StockDailyPriceLimitListParams{TradeDate: "20220615", Fields: []string{StockDailyPriceLimitListFieldTradeDate, "gross_margin"}}},
		{"empty field", &StockDailyPriceLimitListParams{TradeDate: "20220615", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyPriceLimitList(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyPriceLimitListInvalidRequestOption(t *testing.T) {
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

	params := &StockDailyPriceLimitListParams{
		TradeDate: "20220615",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.DailyPriceLimitList(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockDailyPriceLimitListDoesNotPaginate(t *testing.T) {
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

	if _, err := api.DailyPriceLimitList(context.Background(), &StockDailyPriceLimitListParams{
		TradeDate: "20220615",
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

func TestStockDailyPriceLimitListDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","close"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.DailyPriceLimitList(context.Background(), &StockDailyPriceLimitListParams{
		TradeDate: "20220615",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockDailyPriceLimitListParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockDailyPriceLimitListParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockDailyPriceLimitListParams{
				TradeDate: "20220615",
				TSCode:    "600000.SH",
				LimitType: StockDailyPriceLimitListLimitTypeUp,
				Exchange:  StockDailyPriceLimitListExchangeSH,
				StartDate: "20220614",
				EndDate:   "20220615",
			},
			want: `{"trade_date":"20220615","ts_code":"600000.SH","limit_type":"U","exchange":"SH","start_date":"20220614","end_date":"20220615"}`,
		},
		{
			name:   "no parameter",
			params: StockDailyPriceLimitListParams{},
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
