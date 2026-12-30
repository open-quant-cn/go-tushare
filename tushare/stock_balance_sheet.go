package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the balancesheet response.
const (
	StockBalanceSheetFieldTSCode                = "ts_code"
	StockBalanceSheetFieldAnnDate               = "ann_date"
	StockBalanceSheetFieldFAnnDate              = "f_ann_date"
	StockBalanceSheetFieldEndDate               = "end_date"
	StockBalanceSheetFieldReportType            = "report_type"
	StockBalanceSheetFieldCompType              = "comp_type"
	StockBalanceSheetFieldEndType               = "end_type"
	StockBalanceSheetFieldTotalShare            = "total_share"
	StockBalanceSheetFieldCapRese               = "cap_rese"
	StockBalanceSheetFieldUndistrPorfit         = "undistr_porfit"
	StockBalanceSheetFieldSurplusRese           = "surplus_rese"
	StockBalanceSheetFieldSpecialRese           = "special_rese"
	StockBalanceSheetFieldMoneyCap              = "money_cap"
	StockBalanceSheetFieldTradAsset             = "trad_asset"
	StockBalanceSheetFieldNotesReceiv           = "notes_receiv"
	StockBalanceSheetFieldAccountsReceiv        = "accounts_receiv"
	StockBalanceSheetFieldOthReceiv             = "oth_receiv"
	StockBalanceSheetFieldPrepayment            = "prepayment"
	StockBalanceSheetFieldDivReceiv             = "div_receiv"
	StockBalanceSheetFieldIntReceiv             = "int_receiv"
	StockBalanceSheetFieldInventories           = "inventories"
	StockBalanceSheetFieldAmorExp               = "amor_exp"
	StockBalanceSheetFieldNcaWithin1y           = "nca_within_1y"
	StockBalanceSheetFieldSettRsrv              = "sett_rsrv"
	StockBalanceSheetFieldLoantoOthBankFi       = "loanto_oth_bank_fi"
	StockBalanceSheetFieldPremiumReceiv         = "premium_receiv"
	StockBalanceSheetFieldReinsurReceiv         = "reinsur_receiv"
	StockBalanceSheetFieldReinsurResReceiv      = "reinsur_res_receiv"
	StockBalanceSheetFieldPurResaleFa           = "pur_resale_fa"
	StockBalanceSheetFieldOthCurAssets          = "oth_cur_assets"
	StockBalanceSheetFieldTotalCurAssets        = "total_cur_assets"
	StockBalanceSheetFieldFaAvailForSale        = "fa_avail_for_sale"
	StockBalanceSheetFieldHtmInvest             = "htm_invest"
	StockBalanceSheetFieldLtEqtInvest           = "lt_eqt_invest"
	StockBalanceSheetFieldInvestRealEstate      = "invest_real_estate"
	StockBalanceSheetFieldTimeDeposits          = "time_deposits"
	StockBalanceSheetFieldOthAssets             = "oth_assets"
	StockBalanceSheetFieldLtRec                 = "lt_rec"
	StockBalanceSheetFieldFixAssets             = "fix_assets"
	StockBalanceSheetFieldCip                   = "cip"
	StockBalanceSheetFieldConstMaterials        = "const_materials"
	StockBalanceSheetFieldFixedAssetsDisp       = "fixed_assets_disp"
	StockBalanceSheetFieldProducBioAssets       = "produc_bio_assets"
	StockBalanceSheetFieldOilAndGasAssets       = "oil_and_gas_assets"
	StockBalanceSheetFieldIntanAssets           = "intan_assets"
	StockBalanceSheetFieldRAndD                 = "r_and_d"
	StockBalanceSheetFieldGoodwill              = "goodwill"
	StockBalanceSheetFieldLtAmorExp             = "lt_amor_exp"
	StockBalanceSheetFieldDeferTaxAssets        = "defer_tax_assets"
	StockBalanceSheetFieldDecrInDisbur          = "decr_in_disbur"
	StockBalanceSheetFieldOthNca                = "oth_nca"
	StockBalanceSheetFieldTotalNca              = "total_nca"
	StockBalanceSheetFieldCashReserCb           = "cash_reser_cb"
	StockBalanceSheetFieldDeposInOthBfi         = "depos_in_oth_bfi"
	StockBalanceSheetFieldPrecMetals            = "prec_metals"
	StockBalanceSheetFieldDerivAssets           = "deriv_assets"
	StockBalanceSheetFieldRrReinsUnePrem        = "rr_reins_une_prem"
	StockBalanceSheetFieldRrReinsOutstdCla      = "rr_reins_outstd_cla"
	StockBalanceSheetFieldRrReinsLinsLiab       = "rr_reins_lins_liab"
	StockBalanceSheetFieldRrReinsLthinsLiab     = "rr_reins_lthins_liab"
	StockBalanceSheetFieldRefundDepos           = "refund_depos"
	StockBalanceSheetFieldPhPledgeLoans         = "ph_pledge_loans"
	StockBalanceSheetFieldRefundCapDepos        = "refund_cap_depos"
	StockBalanceSheetFieldIndepAcctAssets       = "indep_acct_assets"
	StockBalanceSheetFieldClientDepos           = "client_depos"
	StockBalanceSheetFieldClientProv            = "client_prov"
	StockBalanceSheetFieldTransacSeatFee        = "transac_seat_fee"
	StockBalanceSheetFieldInvestAsReceiv        = "invest_as_receiv"
	StockBalanceSheetFieldTotalAssets           = "total_assets"
	StockBalanceSheetFieldLtBorr                = "lt_borr"
	StockBalanceSheetFieldStBorr                = "st_borr"
	StockBalanceSheetFieldCbBorr                = "cb_borr"
	StockBalanceSheetFieldDeposIbDeposits       = "depos_ib_deposits"
	StockBalanceSheetFieldLoanOthBank           = "loan_oth_bank"
	StockBalanceSheetFieldTradingFl             = "trading_fl"
	StockBalanceSheetFieldNotesPayable          = "notes_payable"
	StockBalanceSheetFieldAcctPayable           = "acct_payable"
	StockBalanceSheetFieldAdvReceipts           = "adv_receipts"
	StockBalanceSheetFieldSoldForRepurFa        = "sold_for_repur_fa"
	StockBalanceSheetFieldCommPayable           = "comm_payable"
	StockBalanceSheetFieldPayrollPayable        = "payroll_payable"
	StockBalanceSheetFieldTaxesPayable          = "taxes_payable"
	StockBalanceSheetFieldIntPayable            = "int_payable"
	StockBalanceSheetFieldDivPayable            = "div_payable"
	StockBalanceSheetFieldOthPayable            = "oth_payable"
	StockBalanceSheetFieldAccExp                = "acc_exp"
	StockBalanceSheetFieldDeferredInc           = "deferred_inc"
	StockBalanceSheetFieldStBondsPayable        = "st_bonds_payable"
	StockBalanceSheetFieldPayableToReinsurer    = "payable_to_reinsurer"
	StockBalanceSheetFieldRsrvInsurCont         = "rsrv_insur_cont"
	StockBalanceSheetFieldActingTradingSec      = "acting_trading_sec"
	StockBalanceSheetFieldActingUwSec           = "acting_uw_sec"
	StockBalanceSheetFieldNonCurLiabDue1y       = "non_cur_liab_due_1y"
	StockBalanceSheetFieldOthCurLiab            = "oth_cur_liab"
	StockBalanceSheetFieldTotalCurLiab          = "total_cur_liab"
	StockBalanceSheetFieldBondPayable           = "bond_payable"
	StockBalanceSheetFieldLtPayable             = "lt_payable"
	StockBalanceSheetFieldSpecificPayables      = "specific_payables"
	StockBalanceSheetFieldEstimatedLiab         = "estimated_liab"
	StockBalanceSheetFieldDeferTaxLiab          = "defer_tax_liab"
	StockBalanceSheetFieldDeferIncNonCurLiab    = "defer_inc_non_cur_liab"
	StockBalanceSheetFieldOthNcl                = "oth_ncl"
	StockBalanceSheetFieldTotalNcl              = "total_ncl"
	StockBalanceSheetFieldDeposOthBfi           = "depos_oth_bfi"
	StockBalanceSheetFieldDerivLiab             = "deriv_liab"
	StockBalanceSheetFieldDepos                 = "depos"
	StockBalanceSheetFieldAgencyBusLiab         = "agency_bus_liab"
	StockBalanceSheetFieldOthLiab               = "oth_liab"
	StockBalanceSheetFieldPremReceivAdva        = "prem_receiv_adva"
	StockBalanceSheetFieldDeposReceived         = "depos_received"
	StockBalanceSheetFieldPhInvest              = "ph_invest"
	StockBalanceSheetFieldReserUnePrem          = "reser_une_prem"
	StockBalanceSheetFieldReserOutstdClaims     = "reser_outstd_claims"
	StockBalanceSheetFieldReserLinsLiab         = "reser_lins_liab"
	StockBalanceSheetFieldReserLthinsLiab       = "reser_lthins_liab"
	StockBalanceSheetFieldIndeptAccLiab         = "indept_acc_liab"
	StockBalanceSheetFieldPledgeBorr            = "pledge_borr"
	StockBalanceSheetFieldIndemPayable          = "indem_payable"
	StockBalanceSheetFieldPolicyDivPayable      = "policy_div_payable"
	StockBalanceSheetFieldTotalLiab             = "total_liab"
	StockBalanceSheetFieldTreasuryShare         = "treasury_share"
	StockBalanceSheetFieldOrdinRiskReser        = "ordin_risk_reser"
	StockBalanceSheetFieldForexDiffer           = "forex_differ"
	StockBalanceSheetFieldInvestLossUnconf      = "invest_loss_unconf"
	StockBalanceSheetFieldMinorityInt           = "minority_int"
	StockBalanceSheetFieldTotalHldrEqyExcMinInt = "total_hldr_eqy_exc_min_int"
	StockBalanceSheetFieldTotalHldrEqyIncMinInt = "total_hldr_eqy_inc_min_int"
	StockBalanceSheetFieldTotalLiabHldrEqy      = "total_liab_hldr_eqy"
	StockBalanceSheetFieldLtPayrollPayable      = "lt_payroll_payable"
	StockBalanceSheetFieldOthCompIncome         = "oth_comp_income"
	StockBalanceSheetFieldOthEqtTools           = "oth_eqt_tools"
	StockBalanceSheetFieldOthEqtToolsPShr       = "oth_eqt_tools_p_shr"
	StockBalanceSheetFieldLendingFunds          = "lending_funds"
	StockBalanceSheetFieldAccReceivable         = "acc_receivable"
	StockBalanceSheetFieldStFinPayable          = "st_fin_payable"
	StockBalanceSheetFieldPayables              = "payables"
	StockBalanceSheetFieldHfsAssets             = "hfs_assets"
	StockBalanceSheetFieldHfsSales              = "hfs_sales"
	StockBalanceSheetFieldCostFinAssets         = "cost_fin_assets"
	StockBalanceSheetFieldFairValueFinAssets    = "fair_value_fin_assets"
	StockBalanceSheetFieldCipTotal              = "cip_total"
	StockBalanceSheetFieldOthPayTotal           = "oth_pay_total"
	StockBalanceSheetFieldLongPayTotal          = "long_pay_total"
	StockBalanceSheetFieldDebtInvest            = "debt_invest"
	StockBalanceSheetFieldOthDebtInvest         = "oth_debt_invest"
	StockBalanceSheetFieldOthEqInvest           = "oth_eq_invest"
	StockBalanceSheetFieldOthIlliqFinAssets     = "oth_illiq_fin_assets"
	StockBalanceSheetFieldOthEqPpbond           = "oth_eq_ppbond"
	StockBalanceSheetFieldReceivFinancing       = "receiv_financing"
	StockBalanceSheetFieldUseRightAssets        = "use_right_assets"
	StockBalanceSheetFieldLeaseLiab             = "lease_liab"
	StockBalanceSheetFieldContractAssets        = "contract_assets"
	StockBalanceSheetFieldContractLiab          = "contract_liab"
	StockBalanceSheetFieldAccountsReceivBill    = "accounts_receiv_bill"
	StockBalanceSheetFieldAccountsPay           = "accounts_pay"
	StockBalanceSheetFieldOthRcvTotal           = "oth_rcv_total"
	StockBalanceSheetFieldFixAssetsTotal        = "fix_assets_total"
	StockBalanceSheetFieldUpdateFlag            = "update_flag"
)

// Values accepted by the balancesheet API.
var StockBalanceSheetFields = []string{
	StockBalanceSheetFieldTSCode,
	StockBalanceSheetFieldAnnDate,
	StockBalanceSheetFieldFAnnDate,
	StockBalanceSheetFieldEndDate,
	StockBalanceSheetFieldReportType,
	StockBalanceSheetFieldCompType,
	StockBalanceSheetFieldEndType,
	StockBalanceSheetFieldTotalShare,
	StockBalanceSheetFieldCapRese,
	StockBalanceSheetFieldUndistrPorfit,
	StockBalanceSheetFieldSurplusRese,
	StockBalanceSheetFieldSpecialRese,
	StockBalanceSheetFieldMoneyCap,
	StockBalanceSheetFieldTradAsset,
	StockBalanceSheetFieldNotesReceiv,
	StockBalanceSheetFieldAccountsReceiv,
	StockBalanceSheetFieldOthReceiv,
	StockBalanceSheetFieldPrepayment,
	StockBalanceSheetFieldDivReceiv,
	StockBalanceSheetFieldIntReceiv,
	StockBalanceSheetFieldInventories,
	StockBalanceSheetFieldAmorExp,
	StockBalanceSheetFieldNcaWithin1y,
	StockBalanceSheetFieldSettRsrv,
	StockBalanceSheetFieldLoantoOthBankFi,
	StockBalanceSheetFieldPremiumReceiv,
	StockBalanceSheetFieldReinsurReceiv,
	StockBalanceSheetFieldReinsurResReceiv,
	StockBalanceSheetFieldPurResaleFa,
	StockBalanceSheetFieldOthCurAssets,
	StockBalanceSheetFieldTotalCurAssets,
	StockBalanceSheetFieldFaAvailForSale,
	StockBalanceSheetFieldHtmInvest,
	StockBalanceSheetFieldLtEqtInvest,
	StockBalanceSheetFieldInvestRealEstate,
	StockBalanceSheetFieldTimeDeposits,
	StockBalanceSheetFieldOthAssets,
	StockBalanceSheetFieldLtRec,
	StockBalanceSheetFieldFixAssets,
	StockBalanceSheetFieldCip,
	StockBalanceSheetFieldConstMaterials,
	StockBalanceSheetFieldFixedAssetsDisp,
	StockBalanceSheetFieldProducBioAssets,
	StockBalanceSheetFieldOilAndGasAssets,
	StockBalanceSheetFieldIntanAssets,
	StockBalanceSheetFieldRAndD,
	StockBalanceSheetFieldGoodwill,
	StockBalanceSheetFieldLtAmorExp,
	StockBalanceSheetFieldDeferTaxAssets,
	StockBalanceSheetFieldDecrInDisbur,
	StockBalanceSheetFieldOthNca,
	StockBalanceSheetFieldTotalNca,
	StockBalanceSheetFieldCashReserCb,
	StockBalanceSheetFieldDeposInOthBfi,
	StockBalanceSheetFieldPrecMetals,
	StockBalanceSheetFieldDerivAssets,
	StockBalanceSheetFieldRrReinsUnePrem,
	StockBalanceSheetFieldRrReinsOutstdCla,
	StockBalanceSheetFieldRrReinsLinsLiab,
	StockBalanceSheetFieldRrReinsLthinsLiab,
	StockBalanceSheetFieldRefundDepos,
	StockBalanceSheetFieldPhPledgeLoans,
	StockBalanceSheetFieldRefundCapDepos,
	StockBalanceSheetFieldIndepAcctAssets,
	StockBalanceSheetFieldClientDepos,
	StockBalanceSheetFieldClientProv,
	StockBalanceSheetFieldTransacSeatFee,
	StockBalanceSheetFieldInvestAsReceiv,
	StockBalanceSheetFieldTotalAssets,
	StockBalanceSheetFieldLtBorr,
	StockBalanceSheetFieldStBorr,
	StockBalanceSheetFieldCbBorr,
	StockBalanceSheetFieldDeposIbDeposits,
	StockBalanceSheetFieldLoanOthBank,
	StockBalanceSheetFieldTradingFl,
	StockBalanceSheetFieldNotesPayable,
	StockBalanceSheetFieldAcctPayable,
	StockBalanceSheetFieldAdvReceipts,
	StockBalanceSheetFieldSoldForRepurFa,
	StockBalanceSheetFieldCommPayable,
	StockBalanceSheetFieldPayrollPayable,
	StockBalanceSheetFieldTaxesPayable,
	StockBalanceSheetFieldIntPayable,
	StockBalanceSheetFieldDivPayable,
	StockBalanceSheetFieldOthPayable,
	StockBalanceSheetFieldAccExp,
	StockBalanceSheetFieldDeferredInc,
	StockBalanceSheetFieldStBondsPayable,
	StockBalanceSheetFieldPayableToReinsurer,
	StockBalanceSheetFieldRsrvInsurCont,
	StockBalanceSheetFieldActingTradingSec,
	StockBalanceSheetFieldActingUwSec,
	StockBalanceSheetFieldNonCurLiabDue1y,
	StockBalanceSheetFieldOthCurLiab,
	StockBalanceSheetFieldTotalCurLiab,
	StockBalanceSheetFieldBondPayable,
	StockBalanceSheetFieldLtPayable,
	StockBalanceSheetFieldSpecificPayables,
	StockBalanceSheetFieldEstimatedLiab,
	StockBalanceSheetFieldDeferTaxLiab,
	StockBalanceSheetFieldDeferIncNonCurLiab,
	StockBalanceSheetFieldOthNcl,
	StockBalanceSheetFieldTotalNcl,
	StockBalanceSheetFieldDeposOthBfi,
	StockBalanceSheetFieldDerivLiab,
	StockBalanceSheetFieldDepos,
	StockBalanceSheetFieldAgencyBusLiab,
	StockBalanceSheetFieldOthLiab,
	StockBalanceSheetFieldPremReceivAdva,
	StockBalanceSheetFieldDeposReceived,
	StockBalanceSheetFieldPhInvest,
	StockBalanceSheetFieldReserUnePrem,
	StockBalanceSheetFieldReserOutstdClaims,
	StockBalanceSheetFieldReserLinsLiab,
	StockBalanceSheetFieldReserLthinsLiab,
	StockBalanceSheetFieldIndeptAccLiab,
	StockBalanceSheetFieldPledgeBorr,
	StockBalanceSheetFieldIndemPayable,
	StockBalanceSheetFieldPolicyDivPayable,
	StockBalanceSheetFieldTotalLiab,
	StockBalanceSheetFieldTreasuryShare,
	StockBalanceSheetFieldOrdinRiskReser,
	StockBalanceSheetFieldForexDiffer,
	StockBalanceSheetFieldInvestLossUnconf,
	StockBalanceSheetFieldMinorityInt,
	StockBalanceSheetFieldTotalHldrEqyExcMinInt,
	StockBalanceSheetFieldTotalHldrEqyIncMinInt,
	StockBalanceSheetFieldTotalLiabHldrEqy,
	StockBalanceSheetFieldLtPayrollPayable,
	StockBalanceSheetFieldOthCompIncome,
	StockBalanceSheetFieldOthEqtTools,
	StockBalanceSheetFieldOthEqtToolsPShr,
	StockBalanceSheetFieldLendingFunds,
	StockBalanceSheetFieldAccReceivable,
	StockBalanceSheetFieldStFinPayable,
	StockBalanceSheetFieldPayables,
	StockBalanceSheetFieldHfsAssets,
	StockBalanceSheetFieldHfsSales,
	StockBalanceSheetFieldCostFinAssets,
	StockBalanceSheetFieldFairValueFinAssets,
	StockBalanceSheetFieldCipTotal,
	StockBalanceSheetFieldOthPayTotal,
	StockBalanceSheetFieldLongPayTotal,
	StockBalanceSheetFieldDebtInvest,
	StockBalanceSheetFieldOthDebtInvest,
	StockBalanceSheetFieldOthEqInvest,
	StockBalanceSheetFieldOthIlliqFinAssets,
	StockBalanceSheetFieldOthEqPpbond,
	StockBalanceSheetFieldReceivFinancing,
	StockBalanceSheetFieldUseRightAssets,
	StockBalanceSheetFieldLeaseLiab,
	StockBalanceSheetFieldContractAssets,
	StockBalanceSheetFieldContractLiab,
	StockBalanceSheetFieldAccountsReceivBill,
	StockBalanceSheetFieldAccountsPay,
	StockBalanceSheetFieldOthRcvTotal,
	StockBalanceSheetFieldFixAssetsTotal,
	StockBalanceSheetFieldUpdateFlag,
}

// StockBalanceSheetAPIName is the name of the balancesheet API, it also keys
// the rate limit declared by the API in apiRateLimits.
const StockBalanceSheetAPIName = "balancesheet"

// StockBalanceSheetParams holds the input parameters of the balancesheet API.
// TSCode is required.
type StockBalanceSheetParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the announcement date, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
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
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockBalanceSheetParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("balancesheet: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("balancesheet: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockBalanceSheetAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(StockBalanceSheetAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockBalanceSheetAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if err := validateDate(StockBalanceSheetAPIName, "period", p.Period); err != nil {
		return err
	}
	if p.ReportType != "" && !slices.Contains(StockFinancialReportTypes, p.ReportType) {
		return fmt.Errorf("balancesheet: invalid report_type %q", p.ReportType)
	}
	if p.CompType != "" && !slices.Contains(StockFinancialCompanyTypes, p.CompType) {
		return fmt.Errorf("balancesheet: invalid comp_type %q", p.CompType)
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockBalanceSheetFields, field) {
			return fmt.Errorf("balancesheet: unknown field %q", field)
		}
	}

	return nil
}

// StockBalanceSheetItem is one row of the balancesheet response.
type StockBalanceSheetItem struct {
	TSCode                string                    `json:"ts_code"`
	AnnDate               string                    `json:"ann_date"`
	FAnnDate              string                    `json:"f_ann_date"`
	EndDate               string                    `json:"end_date"`
	ReportType            StockFinancialReportType  `json:"report_type"`
	CompType              StockFinancialCompanyType `json:"comp_type"`
	EndType               string                    `json:"end_type"`
	TotalShare            float64                   `json:"total_share"`
	CapRese               float64                   `json:"cap_rese"`
	UndistrPorfit         float64                   `json:"undistr_porfit"`
	SurplusRese           float64                   `json:"surplus_rese"`
	SpecialRese           float64                   `json:"special_rese"`
	MoneyCap              float64                   `json:"money_cap"`
	TradAsset             float64                   `json:"trad_asset"`
	NotesReceiv           float64                   `json:"notes_receiv"`
	AccountsReceiv        float64                   `json:"accounts_receiv"`
	OthReceiv             float64                   `json:"oth_receiv"`
	Prepayment            float64                   `json:"prepayment"`
	DivReceiv             float64                   `json:"div_receiv"`
	IntReceiv             float64                   `json:"int_receiv"`
	Inventories           float64                   `json:"inventories"`
	AmorExp               float64                   `json:"amor_exp"`
	NcaWithin1y           float64                   `json:"nca_within_1y"`
	SettRsrv              float64                   `json:"sett_rsrv"`
	LoantoOthBankFi       float64                   `json:"loanto_oth_bank_fi"`
	PremiumReceiv         float64                   `json:"premium_receiv"`
	ReinsurReceiv         float64                   `json:"reinsur_receiv"`
	ReinsurResReceiv      float64                   `json:"reinsur_res_receiv"`
	PurResaleFa           float64                   `json:"pur_resale_fa"`
	OthCurAssets          float64                   `json:"oth_cur_assets"`
	TotalCurAssets        float64                   `json:"total_cur_assets"`
	FaAvailForSale        float64                   `json:"fa_avail_for_sale"`
	HtmInvest             float64                   `json:"htm_invest"`
	LtEqtInvest           float64                   `json:"lt_eqt_invest"`
	InvestRealEstate      float64                   `json:"invest_real_estate"`
	TimeDeposits          float64                   `json:"time_deposits"`
	OthAssets             float64                   `json:"oth_assets"`
	LtRec                 float64                   `json:"lt_rec"`
	FixAssets             float64                   `json:"fix_assets"`
	Cip                   float64                   `json:"cip"`
	ConstMaterials        float64                   `json:"const_materials"`
	FixedAssetsDisp       float64                   `json:"fixed_assets_disp"`
	ProducBioAssets       float64                   `json:"produc_bio_assets"`
	OilAndGasAssets       float64                   `json:"oil_and_gas_assets"`
	IntanAssets           float64                   `json:"intan_assets"`
	RAndD                 float64                   `json:"r_and_d"`
	Goodwill              float64                   `json:"goodwill"`
	LtAmorExp             float64                   `json:"lt_amor_exp"`
	DeferTaxAssets        float64                   `json:"defer_tax_assets"`
	DecrInDisbur          float64                   `json:"decr_in_disbur"`
	OthNca                float64                   `json:"oth_nca"`
	TotalNca              float64                   `json:"total_nca"`
	CashReserCb           float64                   `json:"cash_reser_cb"`
	DeposInOthBfi         float64                   `json:"depos_in_oth_bfi"`
	PrecMetals            float64                   `json:"prec_metals"`
	DerivAssets           float64                   `json:"deriv_assets"`
	RrReinsUnePrem        float64                   `json:"rr_reins_une_prem"`
	RrReinsOutstdCla      float64                   `json:"rr_reins_outstd_cla"`
	RrReinsLinsLiab       float64                   `json:"rr_reins_lins_liab"`
	RrReinsLthinsLiab     float64                   `json:"rr_reins_lthins_liab"`
	RefundDepos           float64                   `json:"refund_depos"`
	PhPledgeLoans         float64                   `json:"ph_pledge_loans"`
	RefundCapDepos        float64                   `json:"refund_cap_depos"`
	IndepAcctAssets       float64                   `json:"indep_acct_assets"`
	ClientDepos           float64                   `json:"client_depos"`
	ClientProv            float64                   `json:"client_prov"`
	TransacSeatFee        float64                   `json:"transac_seat_fee"`
	InvestAsReceiv        float64                   `json:"invest_as_receiv"`
	TotalAssets           float64                   `json:"total_assets"`
	LtBorr                float64                   `json:"lt_borr"`
	StBorr                float64                   `json:"st_borr"`
	CbBorr                float64                   `json:"cb_borr"`
	DeposIbDeposits       float64                   `json:"depos_ib_deposits"`
	LoanOthBank           float64                   `json:"loan_oth_bank"`
	TradingFl             float64                   `json:"trading_fl"`
	NotesPayable          float64                   `json:"notes_payable"`
	AcctPayable           float64                   `json:"acct_payable"`
	AdvReceipts           float64                   `json:"adv_receipts"`
	SoldForRepurFa        float64                   `json:"sold_for_repur_fa"`
	CommPayable           float64                   `json:"comm_payable"`
	PayrollPayable        float64                   `json:"payroll_payable"`
	TaxesPayable          float64                   `json:"taxes_payable"`
	IntPayable            float64                   `json:"int_payable"`
	DivPayable            float64                   `json:"div_payable"`
	OthPayable            float64                   `json:"oth_payable"`
	AccExp                float64                   `json:"acc_exp"`
	DeferredInc           float64                   `json:"deferred_inc"`
	StBondsPayable        float64                   `json:"st_bonds_payable"`
	PayableToReinsurer    float64                   `json:"payable_to_reinsurer"`
	RsrvInsurCont         float64                   `json:"rsrv_insur_cont"`
	ActingTradingSec      float64                   `json:"acting_trading_sec"`
	ActingUwSec           float64                   `json:"acting_uw_sec"`
	NonCurLiabDue1y       float64                   `json:"non_cur_liab_due_1y"`
	OthCurLiab            float64                   `json:"oth_cur_liab"`
	TotalCurLiab          float64                   `json:"total_cur_liab"`
	BondPayable           float64                   `json:"bond_payable"`
	LtPayable             float64                   `json:"lt_payable"`
	SpecificPayables      float64                   `json:"specific_payables"`
	EstimatedLiab         float64                   `json:"estimated_liab"`
	DeferTaxLiab          float64                   `json:"defer_tax_liab"`
	DeferIncNonCurLiab    float64                   `json:"defer_inc_non_cur_liab"`
	OthNcl                float64                   `json:"oth_ncl"`
	TotalNcl              float64                   `json:"total_ncl"`
	DeposOthBfi           float64                   `json:"depos_oth_bfi"`
	DerivLiab             float64                   `json:"deriv_liab"`
	Depos                 float64                   `json:"depos"`
	AgencyBusLiab         float64                   `json:"agency_bus_liab"`
	OthLiab               float64                   `json:"oth_liab"`
	PremReceivAdva        float64                   `json:"prem_receiv_adva"`
	DeposReceived         float64                   `json:"depos_received"`
	PhInvest              float64                   `json:"ph_invest"`
	ReserUnePrem          float64                   `json:"reser_une_prem"`
	ReserOutstdClaims     float64                   `json:"reser_outstd_claims"`
	ReserLinsLiab         float64                   `json:"reser_lins_liab"`
	ReserLthinsLiab       float64                   `json:"reser_lthins_liab"`
	IndeptAccLiab         float64                   `json:"indept_acc_liab"`
	PledgeBorr            float64                   `json:"pledge_borr"`
	IndemPayable          float64                   `json:"indem_payable"`
	PolicyDivPayable      float64                   `json:"policy_div_payable"`
	TotalLiab             float64                   `json:"total_liab"`
	TreasuryShare         float64                   `json:"treasury_share"`
	OrdinRiskReser        float64                   `json:"ordin_risk_reser"`
	ForexDiffer           float64                   `json:"forex_differ"`
	InvestLossUnconf      float64                   `json:"invest_loss_unconf"`
	MinorityInt           float64                   `json:"minority_int"`
	TotalHldrEqyExcMinInt float64                   `json:"total_hldr_eqy_exc_min_int"`
	TotalHldrEqyIncMinInt float64                   `json:"total_hldr_eqy_inc_min_int"`
	TotalLiabHldrEqy      float64                   `json:"total_liab_hldr_eqy"`
	LtPayrollPayable      float64                   `json:"lt_payroll_payable"`
	OthCompIncome         float64                   `json:"oth_comp_income"`
	OthEqtTools           float64                   `json:"oth_eqt_tools"`
	OthEqtToolsPShr       float64                   `json:"oth_eqt_tools_p_shr"`
	LendingFunds          float64                   `json:"lending_funds"`
	AccReceivable         float64                   `json:"acc_receivable"`
	StFinPayable          float64                   `json:"st_fin_payable"`
	Payables              float64                   `json:"payables"`
	HfsAssets             float64                   `json:"hfs_assets"`
	HfsSales              float64                   `json:"hfs_sales"`
	CostFinAssets         float64                   `json:"cost_fin_assets"`
	FairValueFinAssets    float64                   `json:"fair_value_fin_assets"`
	CipTotal              float64                   `json:"cip_total"`
	OthPayTotal           float64                   `json:"oth_pay_total"`
	LongPayTotal          float64                   `json:"long_pay_total"`
	DebtInvest            float64                   `json:"debt_invest"`
	OthDebtInvest         float64                   `json:"oth_debt_invest"`
	OthEqInvest           float64                   `json:"oth_eq_invest"`
	OthIlliqFinAssets     float64                   `json:"oth_illiq_fin_assets"`
	OthEqPpbond           float64                   `json:"oth_eq_ppbond"`
	ReceivFinancing       float64                   `json:"receiv_financing"`
	UseRightAssets        float64                   `json:"use_right_assets"`
	LeaseLiab             float64                   `json:"lease_liab"`
	ContractAssets        float64                   `json:"contract_assets"`
	ContractLiab          float64                   `json:"contract_liab"`
	AccountsReceivBill    float64                   `json:"accounts_receiv_bill"`
	AccountsPay           float64                   `json:"accounts_pay"`
	OthRcvTotal           float64                   `json:"oth_rcv_total"`
	FixAssetsTotal        float64                   `json:"fix_assets_total"`
	UpdateFlag            string                    `json:"update_flag"`
}

// StockBalanceSheetList is a list of balancesheet rows.
type StockBalanceSheetList []*StockBalanceSheetItem

// BalanceSheet returns the balance sheets of a listed company. The parameters
// select the stock, the announcement dates and the report periods to fetch,
// ts_code is required.
//
// API: balancesheet, see https://tushare.pro/document/2?doc_id=36.
// The API requires 2000 points and only returns the history of a single stock,
// the statements of a whole quarter are fetched with the balancesheet_vip API.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) BalanceSheet(ctx context.Context, params *StockBalanceSheetParams, opts ...*RequestOption) (StockBalanceSheetList, error) {
	if params == nil {
		params = &StockBalanceSheetParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockBalanceSheetAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockBalanceSheetList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
