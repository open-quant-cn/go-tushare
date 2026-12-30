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

func TestConvertibleBondDailyTechnicalFactors(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","open","close","pct_change","vol","amount","asi_bfq","macd_bfq"],"items":[["113632.SH","20250724",129.05,129.4,0.27,1234.0,5678.0,125.93711,1.2345],["113632.SH","20250723",129.323,129.05,-0.21,2345.0,6789.0,125.15884,1.1234]]}}`))
	})

	items, err := api.ConvertibleBondDailyTechnicalFactors(context.Background(), &ConvertibleBondDailyTechnicalFactorsParams{
		TSCode: "113632.SH",
		Fields: []string{
			ConvertibleBondDailyTechnicalFactorsFieldTSCode,
			ConvertibleBondDailyTechnicalFactorsFieldTradeDate,
			ConvertibleBondDailyTechnicalFactorsFieldOpen,
			ConvertibleBondDailyTechnicalFactorsFieldClose,
			ConvertibleBondDailyTechnicalFactorsFieldPctChange,
			ConvertibleBondDailyTechnicalFactorsFieldVol,
			ConvertibleBondDailyTechnicalFactorsFieldAmount,
			ConvertibleBondDailyTechnicalFactorsFieldAsiBfq,
			ConvertibleBondDailyTechnicalFactorsFieldMacdBfq,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "cb_factor_pro" {
		t.Fatalf("expected api_name %q, got %v", "cb_factor_pro", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,trade_date,open,close,pct_change,vol,amount,asi_bfq,macd_bfq" {
		t.Fatalf("expected fields %q, got %v", "ts_code,trade_date,open,close,pct_change,vol,amount,asi_bfq,macd_bfq", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if got := params["ts_code"]; got != "113632.SH" {
		t.Fatalf("expected ts_code %q, got %v", "113632.SH", got)
	}

	if _, ok := params["start_date"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "113632.SH" {
		t.Errorf("expected ts_code %q, got %q", "113632.SH", first.TSCode)
	}
	if first.TradeDate != "20250724" {
		t.Errorf("expected trade_date %q, got %q", "20250724", first.TradeDate)
	}
	if first.Open != 129.05 {
		t.Errorf("expected open %v, got %v", 129.05, first.Open)
	}
	if first.Close != 129.4 {
		t.Errorf("expected close %v, got %v", 129.4, first.Close)
	}
	if first.PctChange != 0.27 {
		t.Errorf("expected pct_change %v, got %v", 0.27, first.PctChange)
	}
	if first.Vol != 1234.0 {
		t.Errorf("expected vol %v, got %v", 1234.0, first.Vol)
	}
	if first.Amount != 5678.0 {
		t.Errorf("expected amount %v, got %v", 5678.0, first.Amount)
	}
	if first.AsiBfq != 125.93711 {
		t.Errorf("expected asi_bfq %v, got %v", 125.93711, first.AsiBfq)
	}
	if first.MacdBfq != 1.2345 {
		t.Errorf("expected macd_bfq %v, got %v", 1.2345, first.MacdBfq)
	}

	second := items[1]
	if second.TSCode != "113632.SH" {
		t.Errorf("expected ts_code %q, got %q", "113632.SH", second.TSCode)
	}
	if second.TradeDate != "20250723" {
		t.Errorf("expected trade_date %q, got %q", "20250723", second.TradeDate)
	}
	if second.Open != 129.323 {
		t.Errorf("expected open %v, got %v", 129.323, second.Open)
	}
	if second.Close != 129.05 {
		t.Errorf("expected close %v, got %v", 129.05, second.Close)
	}
	if second.PctChange != -0.21 {
		t.Errorf("expected pct_change %v, got %v", -0.21, second.PctChange)
	}
	if second.Vol != 2345.0 {
		t.Errorf("expected vol %v, got %v", 2345.0, second.Vol)
	}
	if second.Amount != 6789.0 {
		t.Errorf("expected amount %v, got %v", 6789.0, second.Amount)
	}
	if second.AsiBfq != 125.15884 {
		t.Errorf("expected asi_bfq %v, got %v", 125.15884, second.AsiBfq)
	}
	if second.MacdBfq != 1.1234 {
		t.Errorf("expected macd_bfq %v, got %v", 1.1234, second.MacdBfq)
	}
}

func TestConvertibleBondDailyTechnicalFactorsAllFields(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","trade_date","open","high","low","close","pre_close","change","pct_change","vol","amount","asi_bfq","asit_bfq","atr_bfq","bbi_bfq","bias1_bfq","bias2_bfq","bias3_bfq","boll_lower_bfq","boll_mid_bfq","boll_upper_bfq","brar_ar_bfq","brar_br_bfq","cci_bfq","cr_bfq","dfma_dif_bfq","dfma_difma_bfq","dmi_adx_bfq","dmi_adxr_bfq","dmi_mdi_bfq","dmi_pdi_bfq","downdays","updays","dpo_bfq","madpo_bfq","ema_bfq_10","ema_bfq_20","ema_bfq_250","ema_bfq_30","ema_bfq_5","ema_bfq_60","ema_bfq_90","emv_bfq","maemv_bfq","expma_12_bfq","expma_50_bfq","kdj_bfq","kdj_d_bfq","kdj_k_bfq","ktn_down_bfq","ktn_mid_bfq","ktn_upper_bfq","lowdays","topdays","ma_bfq_10","ma_bfq_20","ma_bfq_250","ma_bfq_30","ma_bfq_5","ma_bfq_60","ma_bfq_90","macd_bfq","macd_dea_bfq","macd_dif_bfq","mass_bfq","ma_mass_bfq","mfi_bfq","mtm_bfq","mtmma_bfq","obv_bfq","psy_bfq","psyma_bfq","roc_bfq","maroc_bfq","rsi_bfq_12","rsi_bfq_24","rsi_bfq_6","taq_down_bfq","taq_mid_bfq","taq_up_bfq","trix_bfq","trma_bfq","vr_bfq","wr_bfq","wr1_bfq","xsii_td1_bfq","xsii_td2_bfq","xsii_td3_bfq","xsii_td4_bfq"],"items":[["ts_code","trade_date",3.5,4.5,5.5,6.5,7.5,8.5,9.5,10.5,11.5,12.5,13.5,14.5,15.5,16.5,17.5,18.5,19.5,20.5,21.5,22.5,23.5,24.5,25.5,26.5,27.5,28.5,29.5,30.5,31.5,32.5,33.5,34.5,35.5,36.5,37.5,38.5,39.5,40.5,41.5,42.5,43.5,44.5,45.5,46.5,47.5,48.5,49.5,50.5,51.5,52.5,53.5,54.5,55.5,56.5,57.5,58.5,59.5,60.5,61.5,62.5,63.5,64.5,65.5,66.5,67.5,68.5,69.5,70.5,71.5,72.5,73.5,74.5,75.5,76.5,77.5,78.5,79.5,80.5,81.5,82.5,83.5,84.5,85.5,86.5,87.5,88.5,89.5]]}}`))
	})

	items, err := api.ConvertibleBondDailyTechnicalFactors(context.Background(), &ConvertibleBondDailyTechnicalFactorsParams{
		TSCode: "113632.SH",
		Fields: ConvertibleBondDailyTechnicalFactorsFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,trade_date,open,high,low,close,pre_close,change,pct_change,vol,amount,asi_bfq,asit_bfq,atr_bfq,bbi_bfq,bias1_bfq,bias2_bfq,bias3_bfq,boll_lower_bfq,boll_mid_bfq,boll_upper_bfq,brar_ar_bfq,brar_br_bfq,cci_bfq,cr_bfq,dfma_dif_bfq,dfma_difma_bfq,dmi_adx_bfq,dmi_adxr_bfq,dmi_mdi_bfq,dmi_pdi_bfq,downdays,updays,dpo_bfq,madpo_bfq,ema_bfq_10,ema_bfq_20,ema_bfq_250,ema_bfq_30,ema_bfq_5,ema_bfq_60,ema_bfq_90,emv_bfq,maemv_bfq,expma_12_bfq,expma_50_bfq,kdj_bfq,kdj_d_bfq,kdj_k_bfq,ktn_down_bfq,ktn_mid_bfq,ktn_upper_bfq,lowdays,topdays,ma_bfq_10,ma_bfq_20,ma_bfq_250,ma_bfq_30,ma_bfq_5,ma_bfq_60,ma_bfq_90,macd_bfq,macd_dea_bfq,macd_dif_bfq,mass_bfq,ma_mass_bfq,mfi_bfq,mtm_bfq,mtmma_bfq,obv_bfq,psy_bfq,psyma_bfq,roc_bfq,maroc_bfq,rsi_bfq_12,rsi_bfq_24,rsi_bfq_6,taq_down_bfq,taq_mid_bfq,taq_up_bfq,trix_bfq,trma_bfq,vr_bfq,wr_bfq,wr1_bfq,xsii_td1_bfq,xsii_td2_bfq,xsii_td3_bfq,xsii_td4_bfq"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &ConvertibleBondDailyTechnicalFactorsItem{
		TSCode:       "ts_code",
		TradeDate:    "trade_date",
		Open:         3.5,
		High:         4.5,
		Low:          5.5,
		Close:        6.5,
		PreClose:     7.5,
		Change:       8.5,
		PctChange:    9.5,
		Vol:          10.5,
		Amount:       11.5,
		AsiBfq:       12.5,
		AsitBfq:      13.5,
		AtrBfq:       14.5,
		BbiBfq:       15.5,
		Bias1Bfq:     16.5,
		Bias2Bfq:     17.5,
		Bias3Bfq:     18.5,
		BollLowerBfq: 19.5,
		BollMidBfq:   20.5,
		BollUpperBfq: 21.5,
		BrarArBfq:    22.5,
		BrarBrBfq:    23.5,
		CciBfq:       24.5,
		CrBfq:        25.5,
		DfmaDifBfq:   26.5,
		DfmaDifmaBfq: 27.5,
		DmiAdxBfq:    28.5,
		DmiAdxrBfq:   29.5,
		DmiMdiBfq:    30.5,
		DmiPdiBfq:    31.5,
		Downdays:     32.5,
		Updays:       33.5,
		DpoBfq:       34.5,
		MadpoBfq:     35.5,
		EmaBfq10:     36.5,
		EmaBfq20:     37.5,
		EmaBfq250:    38.5,
		EmaBfq30:     39.5,
		EmaBfq5:      40.5,
		EmaBfq60:     41.5,
		EmaBfq90:     42.5,
		EmvBfq:       43.5,
		MaemvBfq:     44.5,
		Expma12Bfq:   45.5,
		Expma50Bfq:   46.5,
		KdjBfq:       47.5,
		KdjDBfq:      48.5,
		KdjKBfq:      49.5,
		KtnDownBfq:   50.5,
		KtnMidBfq:    51.5,
		KtnUpperBfq:  52.5,
		Lowdays:      53.5,
		Topdays:      54.5,
		MaBfq10:      55.5,
		MaBfq20:      56.5,
		MaBfq250:     57.5,
		MaBfq30:      58.5,
		MaBfq5:       59.5,
		MaBfq60:      60.5,
		MaBfq90:      61.5,
		MacdBfq:      62.5,
		MacdDeaBfq:   63.5,
		MacdDifBfq:   64.5,
		MassBfq:      65.5,
		MaMassBfq:    66.5,
		MfiBfq:       67.5,
		MtmBfq:       68.5,
		MtmmaBfq:     69.5,
		ObvBfq:       70.5,
		PsyBfq:       71.5,
		PsymaBfq:     72.5,
		RocBfq:       73.5,
		MarocBfq:     74.5,
		RsiBfq12:     75.5,
		RsiBfq24:     76.5,
		RsiBfq6:      77.5,
		TaqDownBfq:   78.5,
		TaqMidBfq:    79.5,
		TaqUpBfq:     80.5,
		TrixBfq:      81.5,
		TrmaBfq:      82.5,
		VrBfq:        83.5,
		WrBfq:        84.5,
		Wr1Bfq:       85.5,
		XsiiTd1Bfq:   86.5,
		XsiiTd2Bfq:   87.5,
		XsiiTd3Bfq:   88.5,
		XsiiTd4Bfq:   89.5,
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestConvertibleBondDailyTechnicalFactorsAPIError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ConvertibleBondDailyTechnicalFactors(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestConvertibleBondDailyTechnicalFactorsWithoutData(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ConvertibleBondDailyTechnicalFactors(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestConvertibleBondDailyTechnicalFactorsAllParams(t *testing.T) {
	var body map[string]any

	api := newBondTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ConvertibleBondDailyTechnicalFactors(context.Background(), &ConvertibleBondDailyTechnicalFactorsParams{
		TSCode:    "113632.SH",
		StartDate: "20210101",
		EndDate:   "20250724",
		TradeDate: "20250724",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "113632.SH",
		"start_date": "20210101",
		"end_date":   "20250724",
		"trade_date": "20250724",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestConvertibleBondDailyTechnicalFactorsInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *ConvertibleBondDailyTechnicalFactorsParams
	}{
		{"ts_code without suffix", &ConvertibleBondDailyTechnicalFactorsParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &ConvertibleBondDailyTechnicalFactorsParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &ConvertibleBondDailyTechnicalFactorsParams{TSCode: "600000.SH, 600036.SH"}},
		{"start_date with dashes", &ConvertibleBondDailyTechnicalFactorsParams{TSCode: "113632.SH", StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &ConvertibleBondDailyTechnicalFactorsParams{TSCode: "113632.SH", StartDate: "20180532"}},
		{"end_date with dashes", &ConvertibleBondDailyTechnicalFactorsParams{TSCode: "113632.SH", EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &ConvertibleBondDailyTechnicalFactorsParams{TSCode: "113632.SH", EndDate: "20180532"}},
		{"trade_date with dashes", &ConvertibleBondDailyTechnicalFactorsParams{TSCode: "113632.SH", TradeDate: "2018-05-02"}},
		{"trade_date out of the calendar", &ConvertibleBondDailyTechnicalFactorsParams{TSCode: "113632.SH", TradeDate: "20180532"}},
		{"unknown field", &ConvertibleBondDailyTechnicalFactorsParams{TSCode: "113632.SH", Fields: []string{ConvertibleBondDailyTechnicalFactorsFieldTSCode, "gross_margin"}}},
		{"empty field", &ConvertibleBondDailyTechnicalFactorsParams{TSCode: "113632.SH", Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondDailyTechnicalFactors(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondDailyTechnicalFactorsInvalidRequestOption(t *testing.T) {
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

	params := &ConvertibleBondDailyTechnicalFactorsParams{
		TSCode: "113632.SH",
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ConvertibleBondDailyTechnicalFactors(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestConvertibleBondDailyTechnicalFactorsDoesNotPaginate(t *testing.T) {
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
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code"],"items":[["600000.SH"]],"has_more":true}}`))
	})

	if _, err := api.ConvertibleBondDailyTechnicalFactors(context.Background(), &ConvertibleBondDailyTechnicalFactorsParams{
		TSCode: "113632.SH",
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

func TestConvertibleBondDailyTechnicalFactorsDecodeError(t *testing.T) {
	api := newBondTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","open"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ConvertibleBondDailyTechnicalFactors(context.Background(), &ConvertibleBondDailyTechnicalFactorsParams{
		TSCode: "113632.SH",
	})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestConvertibleBondDailyTechnicalFactorsParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params ConvertibleBondDailyTechnicalFactorsParams
		want   string
	}{
		{
			name: "every parameter",
			params: ConvertibleBondDailyTechnicalFactorsParams{
				TSCode:    "113632.SH",
				StartDate: "20210101",
				EndDate:   "20250724",
				TradeDate: "20250724",
			},
			want: `{"ts_code":"113632.SH","start_date":"20210101","end_date":"20250724","trade_date":"20250724"}`,
		},
		{
			name:   "no parameter",
			params: ConvertibleBondDailyTechnicalFactorsParams{},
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
