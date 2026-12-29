package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_seasoned response.
const (
	StockShareIssuanceFieldTSCode            = "ts_code"
	StockShareIssuanceFieldAnnDate           = "ann_date"
	StockShareIssuanceFieldFirstAnnDate      = "first_ann_date"
	StockShareIssuanceFieldProjInfoSource    = "proj_info_source"
	StockShareIssuanceFieldBoardApprovalDt   = "board_approval_dt"
	StockShareIssuanceFieldShApprovalDt      = "sh_approval_dt"
	StockShareIssuanceFieldSasacApprovalDt   = "sasac_approval_dt"
	StockShareIssuanceFieldCsrcApprovalDt    = "csrc_approval_dt"
	StockShareIssuanceFieldFoType            = "fo_type"
	StockShareIssuanceFieldFoStockType       = "fo_stock_type"
	StockShareIssuanceFieldCurStage          = "cur_stage"
	StockShareIssuanceFieldValidStDt         = "valid_st_dt"
	StockShareIssuanceFieldValidEndDt        = "valid_end_dt"
	StockShareIssuanceFieldPlanChgType       = "plan_chg_type"
	StockShareIssuanceFieldPlanChgAnnDt      = "plan_chg_ann_dt"
	StockShareIssuanceFieldPricingMethod     = "pricing_method"
	StockShareIssuanceFieldPricingBaseDt     = "pricing_base_dt"
	StockShareIssuanceFieldPriceBasis        = "price_basis"
	StockShareIssuanceFieldFoVolHigh         = "fo_vol_high"
	StockShareIssuanceFieldFoVolLow          = "fo_vol_low"
	StockShareIssuanceFieldFoPriceHigh       = "fo_price_high"
	StockShareIssuanceFieldFoPriceLow        = "fo_price_low"
	StockShareIssuanceFieldFoPriceRatio      = "fo_price_ratio"
	StockShareIssuanceFieldFoRaiseTotal      = "fo_raise_total"
	StockShareIssuanceFieldFoPurpose         = "fo_purpose"
	StockShareIssuanceFieldFoInvestor        = "fo_investor"
	StockShareIssuanceFieldSubMethod         = "sub_method"
	StockShareIssuanceFieldFoPriceAct        = "fo_price_act"
	StockShareIssuanceFieldFoVolAct          = "fo_vol_act"
	StockShareIssuanceFieldFoRaiseTotalAct   = "fo_raise_total_act"
	StockShareIssuanceFieldFoRaiseNetAct     = "fo_raise_net_act"
	StockShareIssuanceFieldFoExpTotal        = "fo_exp_total"
	StockShareIssuanceFieldUwFee             = "uw_fee"
	StockShareIssuanceFieldFoExpAudit        = "fo_exp_audit"
	StockShareIssuanceFieldFoExpLegal        = "fo_exp_legal"
	StockShareIssuanceFieldFoExpInst         = "fo_exp_inst"
	StockShareIssuanceFieldFoExpPub          = "fo_exp_pub"
	StockShareIssuanceFieldFoExpReg          = "fo_exp_reg"
	StockShareIssuanceFieldFoExpOther        = "fo_exp_other"
	StockShareIssuanceFieldFoExpPerShare     = "fo_exp_per_share"
	StockShareIssuanceFieldIssueObjType      = "issue_obj_type"
	StockShareIssuanceFieldPEIssue           = "pe_issue"
	StockShareIssuanceFieldPubPlacQty        = "pub_plac_qty"
	StockShareIssuanceFieldOnlPchVol         = "onl_pch_vol"
	StockShareIssuanceFieldOnlPchNum         = "onl_pch_num"
	StockShareIssuanceFieldOnlPchExcess      = "onl_pch_excess"
	StockShareIssuanceFieldOnlWinningRate    = "onl_winning_rate"
	StockShareIssuanceFieldInstPlacQty       = "inst_plac_qty"
	StockShareIssuanceFieldInstSubEffTotal   = "inst_sub_eff_total"
	StockShareIssuanceFieldInstSubEffCnt     = "inst_sub_eff_cnt"
	StockShareIssuanceFieldInstOversubTimes  = "inst_oversub_times"
	StockShareIssuanceFieldAInvPlacQty       = "a_inv_plac_qty"
	StockShareIssuanceFieldBInvPlacQty       = "b_inv_plac_qty"
	StockShareIssuanceFieldOldShPrePlacQty   = "old_sh_pre_plac_qty"
	StockShareIssuanceFieldOldShPrePlacRatio = "old_sh_pre_plac_ratio"
	StockShareIssuanceFieldClwBetweenInstPub = "clw_between_inst_pub"
	StockShareIssuanceFieldProspectusPubDt   = "prospectus_pub_dt"
	StockShareIssuanceFieldOfferIntentPubDt  = "offer_intent_pub_dt"
	StockShareIssuanceFieldApplyDate         = "apply_date"
	StockShareIssuanceFieldOldShPrePlacDt    = "old_sh_pre_plac_dt"
	StockShareIssuanceFieldOnlIssueDate      = "onl_issue_date"
	StockShareIssuanceFieldUwStartDt         = "uw_start_dt"
	StockShareIssuanceFieldUwEndDt           = "uw_end_dt"
	StockShareIssuanceFieldUwMode            = "uw_mode"
	StockShareIssuanceFieldNewShareListDt    = "new_share_list_dt"
	StockShareIssuanceFieldListCircQty       = "list_circ_qty"
	StockShareIssuanceFieldRightRegDt        = "right_reg_dt"
	StockShareIssuanceFieldExRightDt         = "ex_right_dt"
	StockShareIssuanceFieldUpdateFlag        = "update_flag"
)

// Values accepted by the stk_seasoned API.
var stockShareIssuanceFields = []string{
	StockShareIssuanceFieldTSCode,
	StockShareIssuanceFieldAnnDate,
	StockShareIssuanceFieldFirstAnnDate,
	StockShareIssuanceFieldProjInfoSource,
	StockShareIssuanceFieldBoardApprovalDt,
	StockShareIssuanceFieldShApprovalDt,
	StockShareIssuanceFieldSasacApprovalDt,
	StockShareIssuanceFieldCsrcApprovalDt,
	StockShareIssuanceFieldFoType,
	StockShareIssuanceFieldFoStockType,
	StockShareIssuanceFieldCurStage,
	StockShareIssuanceFieldValidStDt,
	StockShareIssuanceFieldValidEndDt,
	StockShareIssuanceFieldPlanChgType,
	StockShareIssuanceFieldPlanChgAnnDt,
	StockShareIssuanceFieldPricingMethod,
	StockShareIssuanceFieldPricingBaseDt,
	StockShareIssuanceFieldPriceBasis,
	StockShareIssuanceFieldFoVolHigh,
	StockShareIssuanceFieldFoVolLow,
	StockShareIssuanceFieldFoPriceHigh,
	StockShareIssuanceFieldFoPriceLow,
	StockShareIssuanceFieldFoPriceRatio,
	StockShareIssuanceFieldFoRaiseTotal,
	StockShareIssuanceFieldFoPurpose,
	StockShareIssuanceFieldFoInvestor,
	StockShareIssuanceFieldSubMethod,
	StockShareIssuanceFieldFoPriceAct,
	StockShareIssuanceFieldFoVolAct,
	StockShareIssuanceFieldFoRaiseTotalAct,
	StockShareIssuanceFieldFoRaiseNetAct,
	StockShareIssuanceFieldFoExpTotal,
	StockShareIssuanceFieldUwFee,
	StockShareIssuanceFieldFoExpAudit,
	StockShareIssuanceFieldFoExpLegal,
	StockShareIssuanceFieldFoExpInst,
	StockShareIssuanceFieldFoExpPub,
	StockShareIssuanceFieldFoExpReg,
	StockShareIssuanceFieldFoExpOther,
	StockShareIssuanceFieldFoExpPerShare,
	StockShareIssuanceFieldIssueObjType,
	StockShareIssuanceFieldPEIssue,
	StockShareIssuanceFieldPubPlacQty,
	StockShareIssuanceFieldOnlPchVol,
	StockShareIssuanceFieldOnlPchNum,
	StockShareIssuanceFieldOnlPchExcess,
	StockShareIssuanceFieldOnlWinningRate,
	StockShareIssuanceFieldInstPlacQty,
	StockShareIssuanceFieldInstSubEffTotal,
	StockShareIssuanceFieldInstSubEffCnt,
	StockShareIssuanceFieldInstOversubTimes,
	StockShareIssuanceFieldAInvPlacQty,
	StockShareIssuanceFieldBInvPlacQty,
	StockShareIssuanceFieldOldShPrePlacQty,
	StockShareIssuanceFieldOldShPrePlacRatio,
	StockShareIssuanceFieldClwBetweenInstPub,
	StockShareIssuanceFieldProspectusPubDt,
	StockShareIssuanceFieldOfferIntentPubDt,
	StockShareIssuanceFieldApplyDate,
	StockShareIssuanceFieldOldShPrePlacDt,
	StockShareIssuanceFieldOnlIssueDate,
	StockShareIssuanceFieldUwStartDt,
	StockShareIssuanceFieldUwEndDt,
	StockShareIssuanceFieldUwMode,
	StockShareIssuanceFieldNewShareListDt,
	StockShareIssuanceFieldListCircQty,
	StockShareIssuanceFieldRightRegDt,
	StockShareIssuanceFieldExRightDt,
	StockShareIssuanceFieldUpdateFlag,
}

// stockShareIssuanceAPIName is the name of the stk_seasoned API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockShareIssuanceAPIName = "stk_seasoned"

// StockShareIssuanceParams holds the input parameters of the stk_seasoned API.
// Every parameter is optional.
type StockShareIssuanceParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the announcement date, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// StartDate is the first date of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last date of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockShareIssuanceParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stk_seasoned: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockShareIssuanceAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(stockShareIssuanceAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockShareIssuanceAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockShareIssuanceFields, field) {
			return fmt.Errorf("stk_seasoned: unknown field %q", field)
		}
	}

	return nil
}

// StockShareIssuanceItem is one row of the stk_seasoned response.
type StockShareIssuanceItem struct {
	TSCode            string  `json:"ts_code"`
	AnnDate           string  `json:"ann_date"`
	FirstAnnDate      string  `json:"first_ann_date"`
	ProjInfoSource    string  `json:"proj_info_source"`
	BoardApprovalDt   string  `json:"board_approval_dt"`
	ShApprovalDt      string  `json:"sh_approval_dt"`
	SasacApprovalDt   string  `json:"sasac_approval_dt"`
	CsrcApprovalDt    string  `json:"csrc_approval_dt"`
	FoType            string  `json:"fo_type"`
	FoStockType       string  `json:"fo_stock_type"`
	CurStage          string  `json:"cur_stage"`
	ValidStDt         string  `json:"valid_st_dt"`
	ValidEndDt        string  `json:"valid_end_dt"`
	PlanChgType       string  `json:"plan_chg_type"`
	PlanChgAnnDt      string  `json:"plan_chg_ann_dt"`
	PricingMethod     string  `json:"pricing_method"`
	PricingBaseDt     string  `json:"pricing_base_dt"`
	PriceBasis        string  `json:"price_basis"`
	FoVolHigh         string  `json:"fo_vol_high"`
	FoVolLow          string  `json:"fo_vol_low"`
	FoPriceHigh       float64 `json:"fo_price_high"`
	FoPriceLow        float64 `json:"fo_price_low"`
	FoPriceRatio      float64 `json:"fo_price_ratio"`
	FoRaiseTotal      float64 `json:"fo_raise_total"`
	FoPurpose         string  `json:"fo_purpose"`
	FoInvestor        string  `json:"fo_investor"`
	SubMethod         string  `json:"sub_method"`
	FoPriceAct        float64 `json:"fo_price_act"`
	FoVolAct          string  `json:"fo_vol_act"`
	FoRaiseTotalAct   float64 `json:"fo_raise_total_act"`
	FoRaiseNetAct     float64 `json:"fo_raise_net_act"`
	FoExpTotal        float64 `json:"fo_exp_total"`
	UwFee             float64 `json:"uw_fee"`
	FoExpAudit        float64 `json:"fo_exp_audit"`
	FoExpLegal        float64 `json:"fo_exp_legal"`
	FoExpInst         float64 `json:"fo_exp_inst"`
	FoExpPub          float64 `json:"fo_exp_pub"`
	FoExpReg          float64 `json:"fo_exp_reg"`
	FoExpOther        float64 `json:"fo_exp_other"`
	FoExpPerShare     float64 `json:"fo_exp_per_share"`
	IssueObjType      string  `json:"issue_obj_type"`
	PEIssue           float64 `json:"pe_issue"`
	PubPlacQty        string  `json:"pub_plac_qty"`
	OnlPchVol         string  `json:"onl_pch_vol"`
	OnlPchNum         string  `json:"onl_pch_num"`
	OnlPchExcess      float64 `json:"onl_pch_excess"`
	OnlWinningRate    float64 `json:"onl_winning_rate"`
	InstPlacQty       string  `json:"inst_plac_qty"`
	InstSubEffTotal   string  `json:"inst_sub_eff_total"`
	InstSubEffCnt     string  `json:"inst_sub_eff_cnt"`
	InstOversubTimes  float64 `json:"inst_oversub_times"`
	AInvPlacQty       string  `json:"a_inv_plac_qty"`
	BInvPlacQty       string  `json:"b_inv_plac_qty"`
	OldShPrePlacQty   string  `json:"old_sh_pre_plac_qty"`
	OldShPrePlacRatio float64 `json:"old_sh_pre_plac_ratio"`
	ClwBetweenInstPub string  `json:"clw_between_inst_pub"`
	ProspectusPubDt   string  `json:"prospectus_pub_dt"`
	OfferIntentPubDt  string  `json:"offer_intent_pub_dt"`
	ApplyDate         string  `json:"apply_date"`
	OldShPrePlacDt    string  `json:"old_sh_pre_plac_dt"`
	OnlIssueDate      string  `json:"onl_issue_date"`
	UwStartDt         string  `json:"uw_start_dt"`
	UwEndDt           string  `json:"uw_end_dt"`
	UwMode            string  `json:"uw_mode"`
	NewShareListDt    string  `json:"new_share_list_dt"`
	ListCircQty       string  `json:"list_circ_qty"`
	RightRegDt        string  `json:"right_reg_dt"`
	ExRightDt         string  `json:"ex_right_dt"`
	UpdateFlag        string  `json:"update_flag"`
}

// StockShareIssuanceList is a list of stk_seasoned rows.
type StockShareIssuanceList []*StockShareIssuanceItem

// ShareIssuance returns the seasoned share issuance of the listed companies. The
// parameters select the stocks and the announcement dates to fetch, every
// parameter is optional.
//
// API: stk_seasoned, see https://tushare.pro/document/2?doc_id=494.
// The API requires 2000 points, its data starts in 1991 and it returns at most
// 3000 rows per request. It documents no limit and offset, so the request is not
// paginated, and no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) ShareIssuance(ctx context.Context, params *StockShareIssuanceParams, opts ...*RequestOption) (StockShareIssuanceList, error) {
	if params == nil {
		params = &StockShareIssuanceParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockShareIssuanceAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockShareIssuanceList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
