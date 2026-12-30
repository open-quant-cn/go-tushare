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

func TestIndexGlobalIndexDailyBar(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","open","close","high","low","pre_close","change","pct_chg"],"items":[["XIN9","20200220",13750.45,14009.4,14023.88,13750.45,13750.45,258.95,1.8832],["XIN9","20200219",13712.13,13750.45,13815.63,13674.43,13712.13,38.32,0.2795]]}}`))
	})

	items, err := api.GlobalIndexDailyBar(context.Background(), &IndexGlobalIndexDailyBarParams{
		TSCode: "XIN9",
		Fields: []string{
			IndexGlobalIndexDailyBarFieldTSCode,
			IndexGlobalIndexDailyBarFieldTradeDate,
			IndexGlobalIndexDailyBarFieldOpen,
			IndexGlobalIndexDailyBarFieldClose,
			IndexGlobalIndexDailyBarFieldHigh,
			IndexGlobalIndexDailyBarFieldLow,
			IndexGlobalIndexDailyBarFieldPreClose,
			IndexGlobalIndexDailyBarFieldChange,
			IndexGlobalIndexDailyBarFieldPctChg,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "index_global" {
		t.Fatalf("expected api_name %q, got %v", "index_global", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,open,close,high,low,pre_close,change,pct_chg" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,open,close,high,low,pre_close,change,pct_chg", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "XIN9" {
		t.Fatalf("expected ts_code %q, got %v", "XIN9", got)
	}

	if _, ok := params["trade_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "XIN9" {
		t.Errorf("expected ts_code %q, got %q", "XIN9", first.TSCode)
	}
	if first.TradeDate != "20200220" {
		t.Errorf("expected trade_date %q, got %q", "20200220", first.TradeDate)
	}
	if first.Open != 13750.45 {
		t.Errorf("expected open %v, got %v", 13750.45, first.Open)
	}
	if first.Close != 14009.4 {
		t.Errorf("expected close %v, got %v", 14009.4, first.Close)
	}
	if first.High != 14023.88 {
		t.Errorf("expected high %v, got %v", 14023.88, first.High)
	}
	if first.Low != 13750.45 {
		t.Errorf("expected low %v, got %v", 13750.45, first.Low)
	}
	if first.PreClose != 13750.45 {
		t.Errorf("expected pre_close %v, got %v", 13750.45, first.PreClose)
	}
	if first.Change != 258.95 {
		t.Errorf("expected change %v, got %v", 258.95, first.Change)
	}
	if first.PctChg != 1.8832 {
		t.Errorf("expected pct_chg %v, got %v", 1.8832, first.PctChg)
	}

	second := items[1]
	if second.TSCode != "XIN9" {
		t.Errorf("expected ts_code %q, got %q", "XIN9", second.TSCode)
	}
	if second.TradeDate != "20200219" {
		t.Errorf("expected trade_date %q, got %q", "20200219", second.TradeDate)
	}
	if second.Open != 13712.13 {
		t.Errorf("expected open %v, got %v", 13712.13, second.Open)
	}
	if second.Close != 13750.45 {
		t.Errorf("expected close %v, got %v", 13750.45, second.Close)
	}
	if second.High != 13815.63 {
		t.Errorf("expected high %v, got %v", 13815.63, second.High)
	}
	if second.Low != 13674.43 {
		t.Errorf("expected low %v, got %v", 13674.43, second.Low)
	}
	if second.PreClose != 13712.13 {
		t.Errorf("expected pre_close %v, got %v", 13712.13, second.PreClose)
	}
	if second.Change != 38.32 {
		t.Errorf("expected change %v, got %v", 38.32, second.Change)
	}
	if second.PctChg != 0.2795 {
		t.Errorf("expected pct_chg %v, got %v", 0.2795, second.PctChg)
	}
}

func TestIndexGlobalIndexDailyBarAllFields(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","open","close","high","low","pre_close","change","pct_chg","swing","vol","amount"],"items":[["ts_code","trade_date",3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5]]}}`))
	})

	items, err := api.GlobalIndexDailyBar(context.Background(), &IndexGlobalIndexDailyBarParams{
		TSCode: "XIN9",
		Fields: IndexGlobalIndexDailyBarFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,open,close,high,low,pre_close,change,pct_chg,swing,vol,amount"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &IndexGlobalIndexDailyBarItem{
		TSCode:    "ts_code",
		TradeDate: "trade_date",
		Open:      3.5,
		Close:     4.5,
		High:      5.5,
		Low:       6.5,
		PreClose:  7.5,
		Change:    8.5,
		PctChg:    9.5,
		Swing:     10.5,
		Vol:       11.5,
		Amount:    12.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestIndexGlobalIndexDailyBarAPIError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.GlobalIndexDailyBar(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestIndexGlobalIndexDailyBarWithoutData(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.GlobalIndexDailyBar(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestIndexGlobalIndexDailyBarAllParams(t *testing.T) {
	var body map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.GlobalIndexDailyBar(context.Background(), &IndexGlobalIndexDailyBarParams{
		TSCode:    "XIN9",
		TradeDate: "20200220",
		StartDate: "20200201",
		EndDate:   "20200220",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "XIN9",
		"trade_date": "20200220",
		"start_date": "20200201",
		"end_date":   "20200220",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestIndexGlobalIndexDailyBarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *IndexGlobalIndexDailyBarParams
	}{
		{"trade_date with dashes", &IndexGlobalIndexDailyBarParams{TSCode: "XIN9", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &IndexGlobalIndexDailyBarParams{TSCode: "XIN9", TradeDate: "20180532"}},
		{"start_date with dashes", &IndexGlobalIndexDailyBarParams{TSCode: "XIN9", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &IndexGlobalIndexDailyBarParams{TSCode: "XIN9", StartDate: "20180532"}},
		{"end_date with dashes", &IndexGlobalIndexDailyBarParams{TSCode: "XIN9", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &IndexGlobalIndexDailyBarParams{TSCode: "XIN9", EndDate: "20180532"}},
		{"unknown field", &IndexGlobalIndexDailyBarParams{TSCode: "XIN9", Fields: []string{IndexGlobalIndexDailyBarFieldTSCode, "gross_margin"}}},
		{"empty field", &IndexGlobalIndexDailyBarParams{TSCode: "XIN9", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.GlobalIndexDailyBar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexGlobalIndexDailyBarInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &IndexGlobalIndexDailyBarParams{
		TSCode: "XIN9",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.GlobalIndexDailyBar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestIndexGlobalIndexDailyBarDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newIndexTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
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

	if _, err := api.GlobalIndexDailyBar(context.Background(), &IndexGlobalIndexDailyBarParams{
		TSCode: "XIN9",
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

func TestIndexGlobalIndexDailyBarDecodeError(t *testing.T) {
	api := newIndexTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","open"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.GlobalIndexDailyBar(context.Background(), &IndexGlobalIndexDailyBarParams{
		TSCode: "XIN9",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestIndexGlobalIndexDailyBarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params IndexGlobalIndexDailyBarParams
		want   string
	}{
		{
			name: "every parameter",
			params: IndexGlobalIndexDailyBarParams{
				TSCode:    "XIN9",
				TradeDate: "20200220",
				StartDate: "20200201",
				EndDate:   "20200220",
			},
			want: `{"ts_code":"XIN9","trade_date":"20200220","start_date":"20200201","end_date":"20200220"}`,
		},
		{
			name:   "no parameter",
			params: IndexGlobalIndexDailyBarParams{},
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
