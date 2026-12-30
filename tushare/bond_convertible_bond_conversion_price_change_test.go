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

func TestConvertibleBondConversionPriceChange(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","bond_short_name","publish_date","change_date","convert_price_initial","convertprice_bef","convertprice_aft"],"items":[["ts_code","bond_short_name","publish_date","change_date",1.5,2.5,3.5]]}}`))
	})

	items, err := api.ConvertibleBondConversionPriceChange(context.Background(), &ConvertibleBondConversionPriceChangeParams{
		TSCode: "113688.SH",
		Fields: []string{
			ConvertibleBondConversionPriceChangeFieldTSCode,
			ConvertibleBondConversionPriceChangeFieldBondShortName,
			ConvertibleBondConversionPriceChangeFieldPublishDate,
			ConvertibleBondConversionPriceChangeFieldChangeDate,
			ConvertibleBondConversionPriceChangeFieldConvertPriceInitial,
			ConvertibleBondConversionPriceChangeFieldConvertPriceBef,
			ConvertibleBondConversionPriceChangeFieldConvertPriceAft,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cb_price_chg" {
		t.Fatalf("expected api_name %q, got %v", "cb_price_chg", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,bond_short_name,publish_date,change_date,convert_price_initial,convertprice_bef,convertprice_aft" {
		t.Fatalf("expected fields %q, got %v", "ts_code,bond_short_name,publish_date,change_date,convert_price_initial,convertprice_bef,convertprice_aft", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	wantParams := map[string]any{
		"ts_code": "113688.SH",
	}
	if !reflect.DeepEqual(params, wantParams) {
		t.Fatalf("expected params %v, got %v", wantParams, params)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &ConvertibleBondConversionPriceChangeItem{
		TSCode:              "ts_code",
		BondShortName:       "bond_short_name",
		PublishDate:         "publish_date",
		ChangeDate:          "change_date",
		ConvertPriceInitial: 1.5,
		ConvertPriceBef:     2.5,
		ConvertPriceAft:     3.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestConvertibleBondConversionPriceChangeParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params ConvertibleBondConversionPriceChangeParams
		want   string
	}{
		{
			name: "every parameter",
			params: ConvertibleBondConversionPriceChangeParams{
				TSCode: "113688.SH",
			},
			want: `{"ts_code":"113688.SH"}`,
		},
		{
			name:   "no parameter",
			params: ConvertibleBondConversionPriceChangeParams{},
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

func TestConvertibleBondConversionPriceChangeInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *ConvertibleBondConversionPriceChangeParams
	}{
		{
			name: "missing ts_code",
			params: &ConvertibleBondConversionPriceChangeParams{
				TSCode: "",
			},
		},
		{
			name: "unknown field",
			params: &ConvertibleBondConversionPriceChangeParams{
				TSCode: "113688.SH",
				Fields: []string{
					ConvertibleBondConversionPriceChangeFieldTSCode,
					"unknown_field",
				},
			},
		},
		{
			name: "empty field",
			params: &ConvertibleBondConversionPriceChangeParams{
				TSCode: "113688.SH",
				Fields: []string{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondConversionPriceChange(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondConversionPriceChangeAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ConvertibleBondConversionPriceChange(context.Background(), &ConvertibleBondConversionPriceChangeParams{
		TSCode: "113688.SH",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestConvertibleBondConversionPriceChangeWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ConvertibleBondConversionPriceChange(context.Background(), &ConvertibleBondConversionPriceChangeParams{
		TSCode: "113688.SH",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestConvertibleBondConversionPriceChangeDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","bond_short_name","publish_date","change_date","convert_price_initial","convertprice_bef","convertprice_aft"],"items":[["ts_code","bond_short_name","publish_date","change_date","0.5",2.5,3.5]]}}`))
	})

	items, err := api.ConvertibleBondConversionPriceChange(context.Background(), &ConvertibleBondConversionPriceChangeParams{
		TSCode: "113688.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestConvertibleBondConversionPriceChangeDoesNotPaginate(t *testing.T) {
	var calls atomic.Int32
	var params map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)

		var body struct {
			Params map[string]any `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		params = body.Params

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["ts_code"]],"has_more":true}}`))
	})

	if _, err := api.ConvertibleBondConversionPriceChange(context.Background(), &ConvertibleBondConversionPriceChangeParams{
		TSCode: "113688.SH",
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

func TestConvertibleBondConversionPriceChangeInvalidRequestOption(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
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

	params := &ConvertibleBondConversionPriceChangeParams{
		TSCode: "113688.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondConversionPriceChange(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondConversionPriceChangeNilParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ConvertibleBondConversionPriceChange(context.Background(), nil); err == nil {
		t.Fatal("expected an error")
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}
