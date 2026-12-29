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

func TestStockShareIssuance(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","fo_type","fo_price_high","update_flag"],"items":[["600000.SH","20180502","定向增发",12.75,"1"],["600000.SH","20180830","公开增发",13.25,"0"]]}}`))
	})

	items, err := api.ShareIssuance(context.Background(), &StockShareIssuanceParams{
		Fields: []string{
			StockShareIssuanceFieldTSCode,
			StockShareIssuanceFieldAnnDate,
			StockShareIssuanceFieldFoType,
			StockShareIssuanceFieldFoPriceHigh,
			StockShareIssuanceFieldUpdateFlag,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := body["api_name"]; got != "stk_seasoned" {
		t.Fatalf("expected api_name %q, got %v", "stk_seasoned", got)
	}

	if got := body["token"]; got != "token" {
		t.Fatalf("expected token %q, got %v", "token", got)
	}

	if got := body["fields"]; got != "ts_code,ann_date,fo_type,fo_price_high,update_flag" {
		t.Fatalf("expected fields %q, got %v", "ts_code,ann_date,fo_type,fo_price_high,update_flag", got)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	if _, ok := params["ts_code"]; ok {
		t.Fatal("expected empty parameters to be omitted")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	first := items[0]
	if first.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", first.TSCode)
	}
	if first.AnnDate != "20180502" {
		t.Errorf("expected ann_date %q, got %q", "20180502", first.AnnDate)
	}
	if first.FoType != "定向增发" {
		t.Errorf("expected fo_type %q, got %q", "定向增发", first.FoType)
	}
	if first.FoPriceHigh != 12.75 {
		t.Errorf("expected fo_price_high %v, got %v", 12.75, first.FoPriceHigh)
	}
	if first.UpdateFlag != "1" {
		t.Errorf("expected update_flag %q, got %q", "1", first.UpdateFlag)
	}

	second := items[1]
	if second.TSCode != "600000.SH" {
		t.Errorf("expected ts_code %q, got %q", "600000.SH", second.TSCode)
	}
	if second.AnnDate != "20180830" {
		t.Errorf("expected ann_date %q, got %q", "20180830", second.AnnDate)
	}
	if second.FoType != "公开增发" {
		t.Errorf("expected fo_type %q, got %q", "公开增发", second.FoType)
	}
	if second.FoPriceHigh != 13.25 {
		t.Errorf("expected fo_price_high %v, got %v", 13.25, second.FoPriceHigh)
	}
	if second.UpdateFlag != "0" {
		t.Errorf("expected update_flag %q, got %q", "0", second.UpdateFlag)
	}
}

func TestStockShareIssuanceAllFields(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","ann_date","first_ann_date","proj_info_source","board_approval_dt","sh_approval_dt","sasac_approval_dt","csrc_approval_dt","fo_type","fo_stock_type","cur_stage","valid_st_dt","valid_end_dt","plan_chg_type","plan_chg_ann_dt","pricing_method","pricing_base_dt","price_basis","fo_vol_high","fo_vol_low","fo_price_high","fo_price_low","fo_price_ratio","fo_raise_total","fo_purpose","fo_investor","sub_method","fo_price_act","fo_vol_act","fo_raise_total_act","fo_raise_net_act","fo_exp_total","uw_fee","fo_exp_audit","fo_exp_legal","fo_exp_inst","fo_exp_pub","fo_exp_reg","fo_exp_other","fo_exp_per_share","issue_obj_type","pe_issue","pub_plac_qty","onl_pch_vol","onl_pch_num","onl_pch_excess","onl_winning_rate","inst_plac_qty","inst_sub_eff_total","inst_sub_eff_cnt","inst_oversub_times","a_inv_plac_qty","b_inv_plac_qty","old_sh_pre_plac_qty","old_sh_pre_plac_ratio","clw_between_inst_pub","prospectus_pub_dt","offer_intent_pub_dt","apply_date","old_sh_pre_plac_dt","onl_issue_date","uw_start_dt","uw_end_dt","uw_mode","new_share_list_dt","list_circ_qty","right_reg_dt","ex_right_dt","update_flag"],"items":[["ts_code","ann_date","first_ann_date","proj_info_source","board_approval_dt","sh_approval_dt","sasac_approval_dt","csrc_approval_dt","fo_type","fo_stock_type","cur_stage","valid_st_dt","valid_end_dt","plan_chg_type","plan_chg_ann_dt","pricing_method","pricing_base_dt","price_basis","fo_vol_high","fo_vol_low",21.5,22.5,23.5,24.5,"fo_purpose","fo_investor","sub_method",28.5,"fo_vol_act",30.5,31.5,32.5,33.5,34.5,35.5,36.5,37.5,38.5,39.5,40.5,"issue_obj_type",42.5,"pub_plac_qty","onl_pch_vol","onl_pch_num",46.5,47.5,"inst_plac_qty","inst_sub_eff_total","inst_sub_eff_cnt",51.5,"a_inv_plac_qty","b_inv_plac_qty","old_sh_pre_plac_qty",55.5,"clw_between_inst_pub","prospectus_pub_dt","offer_intent_pub_dt","apply_date","old_sh_pre_plac_dt","onl_issue_date","uw_start_dt","uw_end_dt","uw_mode","new_share_list_dt","list_circ_qty","right_reg_dt","ex_right_dt","update_flag"]]}}`))
	})

	items, err := api.ShareIssuance(context.Background(), &StockShareIssuanceParams{
		Fields: stockShareIssuanceFields,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantFields := "ts_code,ann_date,first_ann_date,proj_info_source,board_approval_dt,sh_approval_dt,sasac_approval_dt,csrc_approval_dt,fo_type,fo_stock_type,cur_stage,valid_st_dt,valid_end_dt,plan_chg_type,plan_chg_ann_dt,pricing_method,pricing_base_dt,price_basis,fo_vol_high,fo_vol_low,fo_price_high,fo_price_low,fo_price_ratio,fo_raise_total,fo_purpose,fo_investor,sub_method,fo_price_act,fo_vol_act,fo_raise_total_act,fo_raise_net_act,fo_exp_total,uw_fee,fo_exp_audit,fo_exp_legal,fo_exp_inst,fo_exp_pub,fo_exp_reg,fo_exp_other,fo_exp_per_share,issue_obj_type,pe_issue,pub_plac_qty,onl_pch_vol,onl_pch_num,onl_pch_excess,onl_winning_rate,inst_plac_qty,inst_sub_eff_total,inst_sub_eff_cnt,inst_oversub_times,a_inv_plac_qty,b_inv_plac_qty,old_sh_pre_plac_qty,old_sh_pre_plac_ratio,clw_between_inst_pub,prospectus_pub_dt,offer_intent_pub_dt,apply_date,old_sh_pre_plac_dt,onl_issue_date,uw_start_dt,uw_end_dt,uw_mode,new_share_list_dt,list_circ_qty,right_reg_dt,ex_right_dt,update_flag"
	if got := body["fields"]; got != wantFields {
		t.Fatalf("expected fields %q, got %v", wantFields, got)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	want := &StockShareIssuanceItem{
		TSCode:            "ts_code",
		AnnDate:           "ann_date",
		FirstAnnDate:      "first_ann_date",
		ProjInfoSource:    "proj_info_source",
		BoardApprovalDt:   "board_approval_dt",
		ShApprovalDt:      "sh_approval_dt",
		SasacApprovalDt:   "sasac_approval_dt",
		CsrcApprovalDt:    "csrc_approval_dt",
		FoType:            "fo_type",
		FoStockType:       "fo_stock_type",
		CurStage:          "cur_stage",
		ValidStDt:         "valid_st_dt",
		ValidEndDt:        "valid_end_dt",
		PlanChgType:       "plan_chg_type",
		PlanChgAnnDt:      "plan_chg_ann_dt",
		PricingMethod:     "pricing_method",
		PricingBaseDt:     "pricing_base_dt",
		PriceBasis:        "price_basis",
		FoVolHigh:         "fo_vol_high",
		FoVolLow:          "fo_vol_low",
		FoPriceHigh:       21.5,
		FoPriceLow:        22.5,
		FoPriceRatio:      23.5,
		FoRaiseTotal:      24.5,
		FoPurpose:         "fo_purpose",
		FoInvestor:        "fo_investor",
		SubMethod:         "sub_method",
		FoPriceAct:        28.5,
		FoVolAct:          "fo_vol_act",
		FoRaiseTotalAct:   30.5,
		FoRaiseNetAct:     31.5,
		FoExpTotal:        32.5,
		UwFee:             33.5,
		FoExpAudit:        34.5,
		FoExpLegal:        35.5,
		FoExpInst:         36.5,
		FoExpPub:          37.5,
		FoExpReg:          38.5,
		FoExpOther:        39.5,
		FoExpPerShare:     40.5,
		IssueObjType:      "issue_obj_type",
		PEIssue:           42.5,
		PubPlacQty:        "pub_plac_qty",
		OnlPchVol:         "onl_pch_vol",
		OnlPchNum:         "onl_pch_num",
		OnlPchExcess:      46.5,
		OnlWinningRate:    47.5,
		InstPlacQty:       "inst_plac_qty",
		InstSubEffTotal:   "inst_sub_eff_total",
		InstSubEffCnt:     "inst_sub_eff_cnt",
		InstOversubTimes:  51.5,
		AInvPlacQty:       "a_inv_plac_qty",
		BInvPlacQty:       "b_inv_plac_qty",
		OldShPrePlacQty:   "old_sh_pre_plac_qty",
		OldShPrePlacRatio: 55.5,
		ClwBetweenInstPub: "clw_between_inst_pub",
		ProspectusPubDt:   "prospectus_pub_dt",
		OfferIntentPubDt:  "offer_intent_pub_dt",
		ApplyDate:         "apply_date",
		OldShPrePlacDt:    "old_sh_pre_plac_dt",
		OnlIssueDate:      "onl_issue_date",
		UwStartDt:         "uw_start_dt",
		UwEndDt:           "uw_end_dt",
		UwMode:            "uw_mode",
		NewShareListDt:    "new_share_list_dt",
		ListCircQty:       "list_circ_qty",
		RightRegDt:        "right_reg_dt",
		ExRightDt:         "ex_right_dt",
		UpdateFlag:        "update_flag",
	}
	if !reflect.DeepEqual(items[0], want) {
		t.Fatalf("expected item %+v, got %+v", want, items[0])
	}
}

func TestStockShareIssuanceAPIError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":40001,"msg":"bad token","data":null}`))
	})

	_, err := api.ShareIssuance(context.Background(), nil)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	if apiErr.Code != 40001 || apiErr.Msg != "bad token" {
		t.Fatalf("expected code 40001 with msg %q, got code %d with msg %q", "bad token", apiErr.Code, apiErr.Msg)
	}
}

func TestStockShareIssuanceWithoutData(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	items, err := api.ShareIssuance(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(items) != 0 {
		t.Fatalf("expected no items, got %d", len(items))
	}
}

func TestStockShareIssuanceAllParams(t *testing.T) {
	var body map[string]any

	api := newStockTestAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	if _, err := api.ShareIssuance(context.Background(), &StockShareIssuanceParams{
		TSCode:    "600000.SH",
		AnnDate:   "20180502",
		StartDate: "20180101",
		EndDate:   "20180730",
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	params, ok := body["params"].(map[string]any)
	if !ok {
		t.Fatalf("expected a params object, got %v", body["params"])
	}

	want := map[string]any{
		"ts_code":    "600000.SH",
		"ann_date":   "20180502",
		"start_date": "20180101",
		"end_date":   "20180730",
	}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("expected params %v, got %v", want, params)
	}
}

func TestStockShareIssuanceInvalidParams(t *testing.T) {
	var calls atomic.Int32

	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":null}`))
	})

	tests := []struct {
		name   string
		params *StockShareIssuanceParams
	}{
		{"ts_code without suffix", &StockShareIssuanceParams{TSCode: "600000"}},
		{"ts_code with an unknown suffix", &StockShareIssuanceParams{TSCode: "600000.HK"}},
		{"ts_code with a space", &StockShareIssuanceParams{TSCode: "600000.SH, 600036.SH"}},
		{"ann_date with dashes", &StockShareIssuanceParams{AnnDate: "2018-05-02"}},
		{"ann_date out of the calendar", &StockShareIssuanceParams{AnnDate: "20180532"}},
		{"start_date with dashes", &StockShareIssuanceParams{StartDate: "2018-05-02"}},
		{"start_date out of the calendar", &StockShareIssuanceParams{StartDate: "20180532"}},
		{"end_date with dashes", &StockShareIssuanceParams{EndDate: "2018-05-02"}},
		{"end_date out of the calendar", &StockShareIssuanceParams{EndDate: "20180532"}},
		{"unknown field", &StockShareIssuanceParams{Fields: []string{StockShareIssuanceFieldTSCode, "gross_margin"}}},
		{"empty field", &StockShareIssuanceParams{Fields: []string{""}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ShareIssuance(context.Background(), tt.params); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockShareIssuanceInvalidRequestOption(t *testing.T) {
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

	params := &StockShareIssuanceParams{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := api.ShareIssuance(context.Background(), params, tt.options); err == nil {
				t.Fatal("expected an error")
			}
		})
	}

	if got := calls.Load(); got != 0 {
		t.Fatalf("expected no request to be sent, got %d", got)
	}
}

func TestStockShareIssuanceDoesNotPaginate(t *testing.T) {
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

	if _, err := api.ShareIssuance(context.Background(), &StockShareIssuanceParams{}, &RequestOption{RateLimit: &RateLimitConfig{}}); err != nil {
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

func TestStockShareIssuanceDecodeError(t *testing.T) {
	api := newStockTestAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":null,"data":{"fields":["ts_code","fo_price_high"],"items":[["600000.SH","0.5"]]}}`))
	})

	items, err := api.ShareIssuance(context.Background(), &StockShareIssuanceParams{})
	if err == nil {
		t.Fatal("expected an error")
	}

	if items != nil {
		t.Fatalf("expected no items, got %v", items)
	}
}

func TestStockShareIssuanceParamsJSON(t *testing.T) {
	tests := []struct {
		name   string
		params StockShareIssuanceParams
		want   string
	}{
		{
			name: "every parameter",
			params: StockShareIssuanceParams{
				TSCode:    "600000.SH",
				AnnDate:   "20180502",
				StartDate: "20180101",
				EndDate:   "20180730",
			},
			want: `{"ts_code":"600000.SH","ann_date":"20180502","start_date":"20180101","end_date":"20180730"}`,
		},
		{
			name:   "no parameter",
			params: StockShareIssuanceParams{},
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
