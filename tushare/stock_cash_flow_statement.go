package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cashflow response.
const (
	StockCashFlowStatementFieldTSCode                  = "ts_code"
	StockCashFlowStatementFieldAnnDate                 = "ann_date"
	StockCashFlowStatementFieldFAnnDate                = "f_ann_date"
	StockCashFlowStatementFieldEndDate                 = "end_date"
	StockCashFlowStatementFieldCompType                = "comp_type"
	StockCashFlowStatementFieldReportType              = "report_type"
	StockCashFlowStatementFieldEndType                 = "end_type"
	StockCashFlowStatementFieldNetProfit               = "net_profit"
	StockCashFlowStatementFieldFinanExp                = "finan_exp"
	StockCashFlowStatementFieldCFrSaleSg               = "c_fr_sale_sg"
	StockCashFlowStatementFieldRecpTaxRends            = "recp_tax_rends"
	StockCashFlowStatementFieldNDeposIncrFi            = "n_depos_incr_fi"
	StockCashFlowStatementFieldNIncrLoansCb            = "n_incr_loans_cb"
	StockCashFlowStatementFieldNIncBorrOthFi           = "n_inc_borr_oth_fi"
	StockCashFlowStatementFieldPremFrOrigContr         = "prem_fr_orig_contr"
	StockCashFlowStatementFieldNIncrInsuredDep         = "n_incr_insured_dep"
	StockCashFlowStatementFieldNReinsurPrem            = "n_reinsur_prem"
	StockCashFlowStatementFieldNIncrDispTfa            = "n_incr_disp_tfa"
	StockCashFlowStatementFieldIfcCashIncr             = "ifc_cash_incr"
	StockCashFlowStatementFieldNIncrDispFaas           = "n_incr_disp_faas"
	StockCashFlowStatementFieldNIncrLoansOthBank       = "n_incr_loans_oth_bank"
	StockCashFlowStatementFieldNCapIncrRepur           = "n_cap_incr_repur"
	StockCashFlowStatementFieldCFrOthOperateA          = "c_fr_oth_operate_a"
	StockCashFlowStatementFieldCInfFrOperateA          = "c_inf_fr_operate_a"
	StockCashFlowStatementFieldCPaidGoodsS             = "c_paid_goods_s"
	StockCashFlowStatementFieldCPaidToForEmpl          = "c_paid_to_for_empl"
	StockCashFlowStatementFieldCPaidForTaxes           = "c_paid_for_taxes"
	StockCashFlowStatementFieldNIncrCltLoanAdv         = "n_incr_clt_loan_adv"
	StockCashFlowStatementFieldNIncrDepCbob            = "n_incr_dep_cbob"
	StockCashFlowStatementFieldCPayClaimsOrigInco      = "c_pay_claims_orig_inco"
	StockCashFlowStatementFieldPayHandlingChrg         = "pay_handling_chrg"
	StockCashFlowStatementFieldPayCommInsurPlcy        = "pay_comm_insur_plcy"
	StockCashFlowStatementFieldOthCashPayOperAct       = "oth_cash_pay_oper_act"
	StockCashFlowStatementFieldStCashOutAct            = "st_cash_out_act"
	StockCashFlowStatementFieldNCashflowAct            = "n_cashflow_act"
	StockCashFlowStatementFieldOthRecpRalInvAct        = "oth_recp_ral_inv_act"
	StockCashFlowStatementFieldCDispWithdrwlInvest     = "c_disp_withdrwl_invest"
	StockCashFlowStatementFieldCRecpReturnInvest       = "c_recp_return_invest"
	StockCashFlowStatementFieldNRecpDispFiolta         = "n_recp_disp_fiolta"
	StockCashFlowStatementFieldNRecpDispSobu           = "n_recp_disp_sobu"
	StockCashFlowStatementFieldStotInflowsInvAct       = "stot_inflows_inv_act"
	StockCashFlowStatementFieldCPayAcqConstFiolta      = "c_pay_acq_const_fiolta"
	StockCashFlowStatementFieldCPaidInvest             = "c_paid_invest"
	StockCashFlowStatementFieldNDispSubsOthBiz         = "n_disp_subs_oth_biz"
	StockCashFlowStatementFieldOthPayRalInvAct         = "oth_pay_ral_inv_act"
	StockCashFlowStatementFieldNIncrPledgeLoan         = "n_incr_pledge_loan"
	StockCashFlowStatementFieldStotOutInvAct           = "stot_out_inv_act"
	StockCashFlowStatementFieldNCashflowInvAct         = "n_cashflow_inv_act"
	StockCashFlowStatementFieldCRecpBorrow             = "c_recp_borrow"
	StockCashFlowStatementFieldProcIssueBonds          = "proc_issue_bonds"
	StockCashFlowStatementFieldOthCashRecpRalFncAct    = "oth_cash_recp_ral_fnc_act"
	StockCashFlowStatementFieldStotCashInFncAct        = "stot_cash_in_fnc_act"
	StockCashFlowStatementFieldFreeCashflow            = "free_cashflow"
	StockCashFlowStatementFieldCPrepayAmtBorr          = "c_prepay_amt_borr"
	StockCashFlowStatementFieldCPayDistDpcpIntExp      = "c_pay_dist_dpcp_int_exp"
	StockCashFlowStatementFieldInclDvdProfitPaidScMs   = "incl_dvd_profit_paid_sc_ms"
	StockCashFlowStatementFieldOthCashpayRalFncAct     = "oth_cashpay_ral_fnc_act"
	StockCashFlowStatementFieldStotCashoutFncAct       = "stot_cashout_fnc_act"
	StockCashFlowStatementFieldNCashFlowsFncAct        = "n_cash_flows_fnc_act"
	StockCashFlowStatementFieldEffFxFluCash            = "eff_fx_flu_cash"
	StockCashFlowStatementFieldNIncrCashCashEqu        = "n_incr_cash_cash_equ"
	StockCashFlowStatementFieldCCashEquBegPeriod       = "c_cash_equ_beg_period"
	StockCashFlowStatementFieldCCashEquEndPeriod       = "c_cash_equ_end_period"
	StockCashFlowStatementFieldCRecpCapContrib         = "c_recp_cap_contrib"
	StockCashFlowStatementFieldInclCashRecSaims        = "incl_cash_rec_saims"
	StockCashFlowStatementFieldUnconInvestLoss         = "uncon_invest_loss"
	StockCashFlowStatementFieldProvDeprAssets          = "prov_depr_assets"
	StockCashFlowStatementFieldDeprFaCogaDpba          = "depr_fa_coga_dpba"
	StockCashFlowStatementFieldAmortIntangAssets       = "amort_intang_assets"
	StockCashFlowStatementFieldLtAmortDeferredExp      = "lt_amort_deferred_exp"
	StockCashFlowStatementFieldDecrDeferredExp         = "decr_deferred_exp"
	StockCashFlowStatementFieldIncrAccExp              = "incr_acc_exp"
	StockCashFlowStatementFieldLossDispFiolta          = "loss_disp_fiolta"
	StockCashFlowStatementFieldLossScrFa               = "loss_scr_fa"
	StockCashFlowStatementFieldLossFvChg               = "loss_fv_chg"
	StockCashFlowStatementFieldInvestLoss              = "invest_loss"
	StockCashFlowStatementFieldDecrDefIncTaxAssets     = "decr_def_inc_tax_assets"
	StockCashFlowStatementFieldIncrDefIncTaxLiab       = "incr_def_inc_tax_liab"
	StockCashFlowStatementFieldDecrInventories         = "decr_inventories"
	StockCashFlowStatementFieldDecrOperPayable         = "decr_oper_payable"
	StockCashFlowStatementFieldIncrOperPayable         = "incr_oper_payable"
	StockCashFlowStatementFieldOthers                  = "others"
	StockCashFlowStatementFieldImNetCashflowOperAct    = "im_net_cashflow_oper_act"
	StockCashFlowStatementFieldConvDebtIntoCap         = "conv_debt_into_cap"
	StockCashFlowStatementFieldConvCopbondsDueWithin1y = "conv_copbonds_due_within_1y"
	StockCashFlowStatementFieldFaFncLeases             = "fa_fnc_leases"
	StockCashFlowStatementFieldImNIncrCashEqu          = "im_n_incr_cash_equ"
	StockCashFlowStatementFieldNetDismCapitalAdd       = "net_dism_capital_add"
	StockCashFlowStatementFieldNetCashReceSec          = "net_cash_rece_sec"
	StockCashFlowStatementFieldCreditImpaLoss          = "credit_impa_loss"
	StockCashFlowStatementFieldUseRightAssetDep        = "use_right_asset_dep"
	StockCashFlowStatementFieldOthLossAsset            = "oth_loss_asset"
	StockCashFlowStatementFieldEndBalCash              = "end_bal_cash"
	StockCashFlowStatementFieldBegBalCash              = "beg_bal_cash"
	StockCashFlowStatementFieldEndBalCashEqu           = "end_bal_cash_equ"
	StockCashFlowStatementFieldBegBalCashEqu           = "beg_bal_cash_equ"
	StockCashFlowStatementFieldUpdateFlag              = "update_flag"
)

// Values accepted by the cashflow API.
var StockCashFlowStatementFields = []string{
	StockCashFlowStatementFieldTSCode,
	StockCashFlowStatementFieldAnnDate,
	StockCashFlowStatementFieldFAnnDate,
	StockCashFlowStatementFieldEndDate,
	StockCashFlowStatementFieldCompType,
	StockCashFlowStatementFieldReportType,
	StockCashFlowStatementFieldEndType,
	StockCashFlowStatementFieldNetProfit,
	StockCashFlowStatementFieldFinanExp,
	StockCashFlowStatementFieldCFrSaleSg,
	StockCashFlowStatementFieldRecpTaxRends,
	StockCashFlowStatementFieldNDeposIncrFi,
	StockCashFlowStatementFieldNIncrLoansCb,
	StockCashFlowStatementFieldNIncBorrOthFi,
	StockCashFlowStatementFieldPremFrOrigContr,
	StockCashFlowStatementFieldNIncrInsuredDep,
	StockCashFlowStatementFieldNReinsurPrem,
	StockCashFlowStatementFieldNIncrDispTfa,
	StockCashFlowStatementFieldIfcCashIncr,
	StockCashFlowStatementFieldNIncrDispFaas,
	StockCashFlowStatementFieldNIncrLoansOthBank,
	StockCashFlowStatementFieldNCapIncrRepur,
	StockCashFlowStatementFieldCFrOthOperateA,
	StockCashFlowStatementFieldCInfFrOperateA,
	StockCashFlowStatementFieldCPaidGoodsS,
	StockCashFlowStatementFieldCPaidToForEmpl,
	StockCashFlowStatementFieldCPaidForTaxes,
	StockCashFlowStatementFieldNIncrCltLoanAdv,
	StockCashFlowStatementFieldNIncrDepCbob,
	StockCashFlowStatementFieldCPayClaimsOrigInco,
	StockCashFlowStatementFieldPayHandlingChrg,
	StockCashFlowStatementFieldPayCommInsurPlcy,
	StockCashFlowStatementFieldOthCashPayOperAct,
	StockCashFlowStatementFieldStCashOutAct,
	StockCashFlowStatementFieldNCashflowAct,
	StockCashFlowStatementFieldOthRecpRalInvAct,
	StockCashFlowStatementFieldCDispWithdrwlInvest,
	StockCashFlowStatementFieldCRecpReturnInvest,
	StockCashFlowStatementFieldNRecpDispFiolta,
	StockCashFlowStatementFieldNRecpDispSobu,
	StockCashFlowStatementFieldStotInflowsInvAct,
	StockCashFlowStatementFieldCPayAcqConstFiolta,
	StockCashFlowStatementFieldCPaidInvest,
	StockCashFlowStatementFieldNDispSubsOthBiz,
	StockCashFlowStatementFieldOthPayRalInvAct,
	StockCashFlowStatementFieldNIncrPledgeLoan,
	StockCashFlowStatementFieldStotOutInvAct,
	StockCashFlowStatementFieldNCashflowInvAct,
	StockCashFlowStatementFieldCRecpBorrow,
	StockCashFlowStatementFieldProcIssueBonds,
	StockCashFlowStatementFieldOthCashRecpRalFncAct,
	StockCashFlowStatementFieldStotCashInFncAct,
	StockCashFlowStatementFieldFreeCashflow,
	StockCashFlowStatementFieldCPrepayAmtBorr,
	StockCashFlowStatementFieldCPayDistDpcpIntExp,
	StockCashFlowStatementFieldInclDvdProfitPaidScMs,
	StockCashFlowStatementFieldOthCashpayRalFncAct,
	StockCashFlowStatementFieldStotCashoutFncAct,
	StockCashFlowStatementFieldNCashFlowsFncAct,
	StockCashFlowStatementFieldEffFxFluCash,
	StockCashFlowStatementFieldNIncrCashCashEqu,
	StockCashFlowStatementFieldCCashEquBegPeriod,
	StockCashFlowStatementFieldCCashEquEndPeriod,
	StockCashFlowStatementFieldCRecpCapContrib,
	StockCashFlowStatementFieldInclCashRecSaims,
	StockCashFlowStatementFieldUnconInvestLoss,
	StockCashFlowStatementFieldProvDeprAssets,
	StockCashFlowStatementFieldDeprFaCogaDpba,
	StockCashFlowStatementFieldAmortIntangAssets,
	StockCashFlowStatementFieldLtAmortDeferredExp,
	StockCashFlowStatementFieldDecrDeferredExp,
	StockCashFlowStatementFieldIncrAccExp,
	StockCashFlowStatementFieldLossDispFiolta,
	StockCashFlowStatementFieldLossScrFa,
	StockCashFlowStatementFieldLossFvChg,
	StockCashFlowStatementFieldInvestLoss,
	StockCashFlowStatementFieldDecrDefIncTaxAssets,
	StockCashFlowStatementFieldIncrDefIncTaxLiab,
	StockCashFlowStatementFieldDecrInventories,
	StockCashFlowStatementFieldDecrOperPayable,
	StockCashFlowStatementFieldIncrOperPayable,
	StockCashFlowStatementFieldOthers,
	StockCashFlowStatementFieldImNetCashflowOperAct,
	StockCashFlowStatementFieldConvDebtIntoCap,
	StockCashFlowStatementFieldConvCopbondsDueWithin1y,
	StockCashFlowStatementFieldFaFncLeases,
	StockCashFlowStatementFieldImNIncrCashEqu,
	StockCashFlowStatementFieldNetDismCapitalAdd,
	StockCashFlowStatementFieldNetCashReceSec,
	StockCashFlowStatementFieldCreditImpaLoss,
	StockCashFlowStatementFieldUseRightAssetDep,
	StockCashFlowStatementFieldOthLossAsset,
	StockCashFlowStatementFieldEndBalCash,
	StockCashFlowStatementFieldBegBalCash,
	StockCashFlowStatementFieldEndBalCashEqu,
	StockCashFlowStatementFieldBegBalCashEqu,
	StockCashFlowStatementFieldUpdateFlag,
}

// StockCashFlowStatementAPIName is the name of the cashflow API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockCashFlowStatementAPIName = "cashflow"

// StockCashFlowStatementParams holds the input parameters of the cashflow API.
// TSCode is required.
type StockCashFlowStatementParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the announcement date, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// FAnnDate is the actual announcement date, formatted as YYYYMMDD.
	FAnnDate string `json:"f_ann_date,omitempty"`
	// StartDate is the first announcement date of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last announcement date of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Period is the report period, the last day of a quarter, formatted as YYYYMMDD.
	Period string `json:"period,omitempty"`
	// ReportType selects the report type, the API defaults to StockFinancialReportTypeMerged.
	ReportType StockFinancialReportType `json:"report_type,omitempty"`
	// CompType selects the type of the company.
	CompType StockFinancialCompanyType `json:"comp_type,omitempty"`
	// IsCalc asks the API to calculate the statement, a zero value is not sent.
	IsCalc int `json:"is_calc,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockCashFlowStatementParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("cashflow: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("cashflow: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockCashFlowStatementAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(StockCashFlowStatementAPIName, "f_ann_date", p.FAnnDate); err != nil {
		return err
	}
	if err := validateDate(StockCashFlowStatementAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockCashFlowStatementAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if err := validateDate(StockCashFlowStatementAPIName, "period", p.Period); err != nil {
		return err
	}
	if p.ReportType != "" && !slices.Contains(StockFinancialReportTypes, p.ReportType) {
		return fmt.Errorf("cashflow: invalid report_type %q", p.ReportType)
	}
	if p.CompType != "" && !slices.Contains(StockFinancialCompanyTypes, p.CompType) {
		return fmt.Errorf("cashflow: invalid comp_type %q", p.CompType)
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockCashFlowStatementFields, field) {
			return fmt.Errorf("cashflow: unknown field %q", field)
		}
	}

	return nil
}

// StockCashFlowStatementItem is one row of the cashflow response.
type StockCashFlowStatementItem struct {
	TSCode                  string                    `json:"ts_code"`
	AnnDate                 string                    `json:"ann_date"`
	FAnnDate                string                    `json:"f_ann_date"`
	EndDate                 string                    `json:"end_date"`
	CompType                StockFinancialCompanyType `json:"comp_type"`
	ReportType              StockFinancialReportType  `json:"report_type"`
	EndType                 string                    `json:"end_type"`
	NetProfit               float64                   `json:"net_profit"`
	FinanExp                float64                   `json:"finan_exp"`
	CFrSaleSg               float64                   `json:"c_fr_sale_sg"`
	RecpTaxRends            float64                   `json:"recp_tax_rends"`
	NDeposIncrFi            float64                   `json:"n_depos_incr_fi"`
	NIncrLoansCb            float64                   `json:"n_incr_loans_cb"`
	NIncBorrOthFi           float64                   `json:"n_inc_borr_oth_fi"`
	PremFrOrigContr         float64                   `json:"prem_fr_orig_contr"`
	NIncrInsuredDep         float64                   `json:"n_incr_insured_dep"`
	NReinsurPrem            float64                   `json:"n_reinsur_prem"`
	NIncrDispTfa            float64                   `json:"n_incr_disp_tfa"`
	IfcCashIncr             float64                   `json:"ifc_cash_incr"`
	NIncrDispFaas           float64                   `json:"n_incr_disp_faas"`
	NIncrLoansOthBank       float64                   `json:"n_incr_loans_oth_bank"`
	NCapIncrRepur           float64                   `json:"n_cap_incr_repur"`
	CFrOthOperateA          float64                   `json:"c_fr_oth_operate_a"`
	CInfFrOperateA          float64                   `json:"c_inf_fr_operate_a"`
	CPaidGoodsS             float64                   `json:"c_paid_goods_s"`
	CPaidToForEmpl          float64                   `json:"c_paid_to_for_empl"`
	CPaidForTaxes           float64                   `json:"c_paid_for_taxes"`
	NIncrCltLoanAdv         float64                   `json:"n_incr_clt_loan_adv"`
	NIncrDepCbob            float64                   `json:"n_incr_dep_cbob"`
	CPayClaimsOrigInco      float64                   `json:"c_pay_claims_orig_inco"`
	PayHandlingChrg         float64                   `json:"pay_handling_chrg"`
	PayCommInsurPlcy        float64                   `json:"pay_comm_insur_plcy"`
	OthCashPayOperAct       float64                   `json:"oth_cash_pay_oper_act"`
	StCashOutAct            float64                   `json:"st_cash_out_act"`
	NCashflowAct            float64                   `json:"n_cashflow_act"`
	OthRecpRalInvAct        float64                   `json:"oth_recp_ral_inv_act"`
	CDispWithdrwlInvest     float64                   `json:"c_disp_withdrwl_invest"`
	CRecpReturnInvest       float64                   `json:"c_recp_return_invest"`
	NRecpDispFiolta         float64                   `json:"n_recp_disp_fiolta"`
	NRecpDispSobu           float64                   `json:"n_recp_disp_sobu"`
	StotInflowsInvAct       float64                   `json:"stot_inflows_inv_act"`
	CPayAcqConstFiolta      float64                   `json:"c_pay_acq_const_fiolta"`
	CPaidInvest             float64                   `json:"c_paid_invest"`
	NDispSubsOthBiz         float64                   `json:"n_disp_subs_oth_biz"`
	OthPayRalInvAct         float64                   `json:"oth_pay_ral_inv_act"`
	NIncrPledgeLoan         float64                   `json:"n_incr_pledge_loan"`
	StotOutInvAct           float64                   `json:"stot_out_inv_act"`
	NCashflowInvAct         float64                   `json:"n_cashflow_inv_act"`
	CRecpBorrow             float64                   `json:"c_recp_borrow"`
	ProcIssueBonds          float64                   `json:"proc_issue_bonds"`
	OthCashRecpRalFncAct    float64                   `json:"oth_cash_recp_ral_fnc_act"`
	StotCashInFncAct        float64                   `json:"stot_cash_in_fnc_act"`
	FreeCashflow            float64                   `json:"free_cashflow"`
	CPrepayAmtBorr          float64                   `json:"c_prepay_amt_borr"`
	CPayDistDpcpIntExp      float64                   `json:"c_pay_dist_dpcp_int_exp"`
	InclDvdProfitPaidScMs   float64                   `json:"incl_dvd_profit_paid_sc_ms"`
	OthCashpayRalFncAct     float64                   `json:"oth_cashpay_ral_fnc_act"`
	StotCashoutFncAct       float64                   `json:"stot_cashout_fnc_act"`
	NCashFlowsFncAct        float64                   `json:"n_cash_flows_fnc_act"`
	EffFxFluCash            float64                   `json:"eff_fx_flu_cash"`
	NIncrCashCashEqu        float64                   `json:"n_incr_cash_cash_equ"`
	CCashEquBegPeriod       float64                   `json:"c_cash_equ_beg_period"`
	CCashEquEndPeriod       float64                   `json:"c_cash_equ_end_period"`
	CRecpCapContrib         float64                   `json:"c_recp_cap_contrib"`
	InclCashRecSaims        float64                   `json:"incl_cash_rec_saims"`
	UnconInvestLoss         float64                   `json:"uncon_invest_loss"`
	ProvDeprAssets          float64                   `json:"prov_depr_assets"`
	DeprFaCogaDpba          float64                   `json:"depr_fa_coga_dpba"`
	AmortIntangAssets       float64                   `json:"amort_intang_assets"`
	LtAmortDeferredExp      float64                   `json:"lt_amort_deferred_exp"`
	DecrDeferredExp         float64                   `json:"decr_deferred_exp"`
	IncrAccExp              float64                   `json:"incr_acc_exp"`
	LossDispFiolta          float64                   `json:"loss_disp_fiolta"`
	LossScrFa               float64                   `json:"loss_scr_fa"`
	LossFvChg               float64                   `json:"loss_fv_chg"`
	InvestLoss              float64                   `json:"invest_loss"`
	DecrDefIncTaxAssets     float64                   `json:"decr_def_inc_tax_assets"`
	IncrDefIncTaxLiab       float64                   `json:"incr_def_inc_tax_liab"`
	DecrInventories         float64                   `json:"decr_inventories"`
	DecrOperPayable         float64                   `json:"decr_oper_payable"`
	IncrOperPayable         float64                   `json:"incr_oper_payable"`
	Others                  float64                   `json:"others"`
	ImNetCashflowOperAct    float64                   `json:"im_net_cashflow_oper_act"`
	ConvDebtIntoCap         float64                   `json:"conv_debt_into_cap"`
	ConvCopbondsDueWithin1y float64                   `json:"conv_copbonds_due_within_1y"`
	FaFncLeases             float64                   `json:"fa_fnc_leases"`
	ImNIncrCashEqu          float64                   `json:"im_n_incr_cash_equ"`
	NetDismCapitalAdd       float64                   `json:"net_dism_capital_add"`
	NetCashReceSec          float64                   `json:"net_cash_rece_sec"`
	CreditImpaLoss          float64                   `json:"credit_impa_loss"`
	UseRightAssetDep        float64                   `json:"use_right_asset_dep"`
	OthLossAsset            float64                   `json:"oth_loss_asset"`
	EndBalCash              float64                   `json:"end_bal_cash"`
	BegBalCash              float64                   `json:"beg_bal_cash"`
	EndBalCashEqu           float64                   `json:"end_bal_cash_equ"`
	BegBalCashEqu           float64                   `json:"beg_bal_cash_equ"`
	UpdateFlag              string                    `json:"update_flag"`
}

// StockCashFlowStatementList is a list of cashflow rows.
type StockCashFlowStatementList []*StockCashFlowStatementItem

// CashFlowStatement returns the cash flow statements of a listed company. The
// parameters select the stock, the announcement dates and the report periods
// to fetch, ts_code is required.
//
// API: cashflow, see https://tushare.pro/document/2?doc_id=44.
// The API requires 2000 points and only returns the history of a single stock,
// the statements of a whole quarter are fetched with the cashflow_vip API. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) CashFlowStatement(ctx context.Context, params *StockCashFlowStatementParams, opts ...*RequestOption) (StockCashFlowStatementList, error) {
	if params == nil {
		params = &StockCashFlowStatementParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockCashFlowStatementAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockCashFlowStatementList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
