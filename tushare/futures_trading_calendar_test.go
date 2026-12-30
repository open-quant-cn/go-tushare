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

// futuresTradingCalendarIsOpen returns a pointer to is_open, the parameter is
// a pointer so that a closed day can be told apart from no filter at all.
func futuresTradingCalendarIsOpen(isOpen FuturesTradingCalendarIsOpen) *FuturesTradingCalendarIsOpen {
	return &isOpen
}

func TestFuturesTradingCalendar(t *testing.T) {
	var body map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["exchange","cal_date","is_open","pretrade_date"],"items":[["SHFE","20250102",1,"20241231"]]}}`))
	})

	items, err := api.FuturesTradingCalendar(context.Background(), &FuturesTradingCalendarParams{
		Exchange:  ExchangeSHFE,
		StartDate: "20250101",
		EndDate:   "20251231",
		IsOpen:    futuresTradingCalendarIsOpen(FuturesTradingCalendarIsOpenTrading),
		Fields: []string{
			FuturesTradingCalendarFieldExchange,
			FuturesTradingCalendarFieldCalDate,
			FuturesTradingCalendarFieldIsOpen,
			FuturesTradingCalendarFieldPretradeDate,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "fut_trade_cal" {
		t.Fatalf("expected api_name %q, got %v", "fut_trade_cal", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "exchange,cal_date,is_open,pretrade_date" {
		t.Fatalf("expected fields %q, got %v", "exchange,cal_date,is_open,pretrade_date", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"exchange":   "SHFE",
		"start_date": "20250101",
		"end_date":   "20251231",
		"is_open":    float64(1),
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &FuturesTradingCalendarItem{
		Exchange:     "SHFE",
		CalDate:      "20250102",
		IsOpen:       FuturesTradingCalendarIsOpenTrading,
		PretradeDate: "20241231",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestFuturesTradingCalendarParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params FuturesTradingCalendarParams
		want   string
	}{
		{
			name: "every parameter",
			params: FuturesTradingCalendarParams{
				Exchange:  ExchangeSHFE,
				StartDate: "20250101",
				EndDate:   "20251231",
				IsOpen:    futuresTradingCalendarIsOpen(FuturesTradingCalendarIsOpenTrading),
			},
			want: `{"exchange":"SHFE","start_date":"20250101","end_date":"20251231","is_open":1}`,
		},
		{
			name:   "no parameter",
			params: FuturesTradingCalendarParams{},
			want:   `{}`,
		},
		{
			name:   "closed days",
			params: FuturesTradingCalendarParams{IsOpen: futuresTradingCalendarIsOpen(FuturesTradingCalendarIsOpenClosed)},
			want:   `{"is_open":0}`,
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

func TestFuturesTradingCalendarInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *FuturesTradingCalendarParams
	}{
		{
			name:   "unknown exchange",
			params: &FuturesTradingCalendarParams{Exchange: "XXXX"},
		},
		{
			name:   "start_date with dashes",
			params: &FuturesTradingCalendarParams{StartDate: "2018-05-02"},
		},
		{
			name:   "start_date out of the calendar",
			params: &FuturesTradingCalendarParams{StartDate: "20180532"},
		},
		{
			name:   "end_date with dashes",
			params: &FuturesTradingCalendarParams{EndDate: "2018-05-02"},
		},
		{
			name:   "end_date out of the calendar",
			params: &FuturesTradingCalendarParams{EndDate: "20180532"},
		},
		{
			name:   "invalid is_open",
			params: &FuturesTradingCalendarParams{IsOpen: futuresTradingCalendarIsOpen(FuturesTradingCalendarIsOpen(2))},
		},
		{
			name:   "unknown field",
			params: &FuturesTradingCalendarParams{Fields: []string{FuturesTradingCalendarFieldCalDate, "unknown_field"}},
		},
		{
			name:   "empty field",
			params: &FuturesTradingCalendarParams{Fields: []string{""}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesTradingCalendar(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesTradingCalendarAPIError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.FuturesTradingCalendar(context.Background(), &FuturesTradingCalendarParams{
		Exchange:  ExchangeSHFE,
		StartDate: "20250101",
		EndDate:   "20251231",
		IsOpen:    futuresTradingCalendarIsOpen(FuturesTradingCalendarIsOpenTrading),
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestFuturesTradingCalendarWithoutData(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesTradingCalendar(context.Background(), &FuturesTradingCalendarParams{
		Exchange:  ExchangeSHFE,
		StartDate: "20250101",
		EndDate:   "20251231",
		IsOpen:    futuresTradingCalendarIsOpen(FuturesTradingCalendarIsOpenTrading),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestFuturesTradingCalendarDecodeError(t *testing.T) {
	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["exchange","cal_date","is_open","pretrade_date"],"items":[["SHFE","20250102","1","20241231"]]}}`))
	})

	items, err := api.FuturesTradingCalendar(context.Background(), &FuturesTradingCalendarParams{
		Exchange:  ExchangeSHFE,
		StartDate: "20250101",
		EndDate:   "20251231",
		IsOpen:    futuresTradingCalendarIsOpen(FuturesTradingCalendarIsOpenTrading),
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestFuturesTradingCalendarDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)

		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = body.Params

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["exchange"],"items":[["SHFE"]],"has_more":true}}`))
	})

	if _, err := api.FuturesTradingCalendar(context.Background(), &FuturesTradingCalendarParams{
		Exchange:  ExchangeSHFE,
		StartDate: "20250101",
		EndDate:   "20251231",
		IsOpen:    futuresTradingCalendarIsOpen(FuturesTradingCalendarIsOpenTrading),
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

func TestFuturesTradingCalendarInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &FuturesTradingCalendarParams{
		Exchange:  ExchangeSHFE,
		StartDate: "20250101",
		EndDate:   "20251231",
		IsOpen:    futuresTradingCalendarIsOpen(FuturesTradingCalendarIsOpenTrading),
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.FuturesTradingCalendar(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestFuturesTradingCalendarNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newFuturesTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.FuturesTradingCalendar(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}

	if got := calls.Load(); got != 1 {
		t.Fatalf("expected 1 request, got %d", got)
	}
}
