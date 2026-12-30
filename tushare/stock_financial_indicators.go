package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fina_indicator response.
const (
	StockFinancialIndicatorsFieldTSCode                    = "ts_code"
	StockFinancialIndicatorsFieldAnnDate                   = "ann_date"
	StockFinancialIndicatorsFieldEndDate                   = "end_date"
	StockFinancialIndicatorsFieldEPS                       = "eps"
	StockFinancialIndicatorsFieldDtEPS                     = "dt_eps"
	StockFinancialIndicatorsFieldTotalRevenuePS            = "total_revenue_ps"
	StockFinancialIndicatorsFieldRevenuePS                 = "revenue_ps"
	StockFinancialIndicatorsFieldCapitalResePS             = "capital_rese_ps"
	StockFinancialIndicatorsFieldSurplusResePS             = "surplus_rese_ps"
	StockFinancialIndicatorsFieldUndistProfitPS            = "undist_profit_ps"
	StockFinancialIndicatorsFieldExtraItem                 = "extra_item"
	StockFinancialIndicatorsFieldProfitDedt                = "profit_dedt"
	StockFinancialIndicatorsFieldGrossMargin               = "gross_margin"
	StockFinancialIndicatorsFieldCurrentRatio              = "current_ratio"
	StockFinancialIndicatorsFieldQuickRatio                = "quick_ratio"
	StockFinancialIndicatorsFieldCashRatio                 = "cash_ratio"
	StockFinancialIndicatorsFieldInvturnDays               = "invturn_days"
	StockFinancialIndicatorsFieldArturnDays                = "arturn_days"
	StockFinancialIndicatorsFieldInvTurn                   = "inv_turn"
	StockFinancialIndicatorsFieldArTurn                    = "ar_turn"
	StockFinancialIndicatorsFieldCaTurn                    = "ca_turn"
	StockFinancialIndicatorsFieldFaTurn                    = "fa_turn"
	StockFinancialIndicatorsFieldAssetsTurn                = "assets_turn"
	StockFinancialIndicatorsFieldOpIncome                  = "op_income"
	StockFinancialIndicatorsFieldValuechangeIncome         = "valuechange_income"
	StockFinancialIndicatorsFieldInterstIncome             = "interst_income"
	StockFinancialIndicatorsFieldDaa                       = "daa"
	StockFinancialIndicatorsFieldEBIT                      = "ebit"
	StockFinancialIndicatorsFieldEBITDA                    = "ebitda"
	StockFinancialIndicatorsFieldFCFF                      = "fcff"
	StockFinancialIndicatorsFieldFCFE                      = "fcfe"
	StockFinancialIndicatorsFieldCurrentExint              = "current_exint"
	StockFinancialIndicatorsFieldNoncurrentExint           = "noncurrent_exint"
	StockFinancialIndicatorsFieldInterestdebt              = "interestdebt"
	StockFinancialIndicatorsFieldNetdebt                   = "netdebt"
	StockFinancialIndicatorsFieldTangibleAsset             = "tangible_asset"
	StockFinancialIndicatorsFieldWorkingCapital            = "working_capital"
	StockFinancialIndicatorsFieldNetworkingCapital         = "networking_capital"
	StockFinancialIndicatorsFieldInvestCapital             = "invest_capital"
	StockFinancialIndicatorsFieldRetainedEarnings          = "retained_earnings"
	StockFinancialIndicatorsFieldDiluted2EPS               = "diluted2_eps"
	StockFinancialIndicatorsFieldBPS                       = "bps"
	StockFinancialIndicatorsFieldOCFPS                     = "ocfps"
	StockFinancialIndicatorsFieldRetainedps                = "retainedps"
	StockFinancialIndicatorsFieldCFPS                      = "cfps"
	StockFinancialIndicatorsFieldEBITPS                    = "ebit_ps"
	StockFinancialIndicatorsFieldFCFFPS                    = "fcff_ps"
	StockFinancialIndicatorsFieldFCFEPS                    = "fcfe_ps"
	StockFinancialIndicatorsFieldNetprofitMargin           = "netprofit_margin"
	StockFinancialIndicatorsFieldGrossprofitMargin         = "grossprofit_margin"
	StockFinancialIndicatorsFieldCogsOfSales               = "cogs_of_sales"
	StockFinancialIndicatorsFieldExpenseOfSales            = "expense_of_sales"
	StockFinancialIndicatorsFieldProfitToGr                = "profit_to_gr"
	StockFinancialIndicatorsFieldSaleexpToGr               = "saleexp_to_gr"
	StockFinancialIndicatorsFieldAdminexpOfGr              = "adminexp_of_gr"
	StockFinancialIndicatorsFieldFinaexpOfGr               = "finaexp_of_gr"
	StockFinancialIndicatorsFieldImpaiTtm                  = "impai_ttm"
	StockFinancialIndicatorsFieldGcOfGr                    = "gc_of_gr"
	StockFinancialIndicatorsFieldOpOfGr                    = "op_of_gr"
	StockFinancialIndicatorsFieldEBITOfGr                  = "ebit_of_gr"
	StockFinancialIndicatorsFieldROE                       = "roe"
	StockFinancialIndicatorsFieldROEWaa                    = "roe_waa"
	StockFinancialIndicatorsFieldROEDt                     = "roe_dt"
	StockFinancialIndicatorsFieldROA                       = "roa"
	StockFinancialIndicatorsFieldNpta                      = "npta"
	StockFinancialIndicatorsFieldROIC                      = "roic"
	StockFinancialIndicatorsFieldROEYearly                 = "roe_yearly"
	StockFinancialIndicatorsFieldRoa2Yearly                = "roa2_yearly"
	StockFinancialIndicatorsFieldROEAvg                    = "roe_avg"
	StockFinancialIndicatorsFieldOpincomeOfEbt             = "opincome_of_ebt"
	StockFinancialIndicatorsFieldInvestincomeOfEbt         = "investincome_of_ebt"
	StockFinancialIndicatorsFieldNOpProfitOfEbt            = "n_op_profit_of_ebt"
	StockFinancialIndicatorsFieldTaxToEbt                  = "tax_to_ebt"
	StockFinancialIndicatorsFieldDtprofitToProfit          = "dtprofit_to_profit"
	StockFinancialIndicatorsFieldSalescashToOr             = "salescash_to_or"
	StockFinancialIndicatorsFieldOcfToOr                   = "ocf_to_or"
	StockFinancialIndicatorsFieldOcfToOpincome             = "ocf_to_opincome"
	StockFinancialIndicatorsFieldCapitalizedToDa           = "capitalized_to_da"
	StockFinancialIndicatorsFieldDebtToAssets              = "debt_to_assets"
	StockFinancialIndicatorsFieldAssetsToEqt               = "assets_to_eqt"
	StockFinancialIndicatorsFieldDpAssetsToEqt             = "dp_assets_to_eqt"
	StockFinancialIndicatorsFieldCaToAssets                = "ca_to_assets"
	StockFinancialIndicatorsFieldNcaToAssets               = "nca_to_assets"
	StockFinancialIndicatorsFieldTbassetsToTotalassets     = "tbassets_to_totalassets"
	StockFinancialIndicatorsFieldIntToTalcap               = "int_to_talcap"
	StockFinancialIndicatorsFieldEqtToTalcapital           = "eqt_to_talcapital"
	StockFinancialIndicatorsFieldCurrentdebtToDebt         = "currentdebt_to_debt"
	StockFinancialIndicatorsFieldLongdebToDebt             = "longdeb_to_debt"
	StockFinancialIndicatorsFieldOcfToShortdebt            = "ocf_to_shortdebt"
	StockFinancialIndicatorsFieldDebtToEqt                 = "debt_to_eqt"
	StockFinancialIndicatorsFieldEqtToDebt                 = "eqt_to_debt"
	StockFinancialIndicatorsFieldEqtToInterestdebt         = "eqt_to_interestdebt"
	StockFinancialIndicatorsFieldTangibleassetToDebt       = "tangibleasset_to_debt"
	StockFinancialIndicatorsFieldTangassetToIntdebt        = "tangasset_to_intdebt"
	StockFinancialIndicatorsFieldTangibleassetToNetdebt    = "tangibleasset_to_netdebt"
	StockFinancialIndicatorsFieldOcfToDebt                 = "ocf_to_debt"
	StockFinancialIndicatorsFieldOcfToInterestdebt         = "ocf_to_interestdebt"
	StockFinancialIndicatorsFieldOcfToNetdebt              = "ocf_to_netdebt"
	StockFinancialIndicatorsFieldEBITToInterest            = "ebit_to_interest"
	StockFinancialIndicatorsFieldLongdebtToWorkingcapital  = "longdebt_to_workingcapital"
	StockFinancialIndicatorsFieldEBITDAToDebt              = "ebitda_to_debt"
	StockFinancialIndicatorsFieldTurnDays                  = "turn_days"
	StockFinancialIndicatorsFieldROAYearly                 = "roa_yearly"
	StockFinancialIndicatorsFieldROADp                     = "roa_dp"
	StockFinancialIndicatorsFieldFixedAssets               = "fixed_assets"
	StockFinancialIndicatorsFieldProfitPrefinExp           = "profit_prefin_exp"
	StockFinancialIndicatorsFieldNonOpProfit               = "non_op_profit"
	StockFinancialIndicatorsFieldOpToEbt                   = "op_to_ebt"
	StockFinancialIndicatorsFieldNopToEbt                  = "nop_to_ebt"
	StockFinancialIndicatorsFieldOcfToProfit               = "ocf_to_profit"
	StockFinancialIndicatorsFieldCashToLiqdebt             = "cash_to_liqdebt"
	StockFinancialIndicatorsFieldCashToLiqdebtWithinterest = "cash_to_liqdebt_withinterest"
	StockFinancialIndicatorsFieldOpToLiqdebt               = "op_to_liqdebt"
	StockFinancialIndicatorsFieldOpToDebt                  = "op_to_debt"
	StockFinancialIndicatorsFieldROICYearly                = "roic_yearly"
	StockFinancialIndicatorsFieldTotalFaTrun               = "total_fa_trun"
	StockFinancialIndicatorsFieldProfitToOp                = "profit_to_op"
	StockFinancialIndicatorsFieldQOpincome                 = "q_opincome"
	StockFinancialIndicatorsFieldQInvestincome             = "q_investincome"
	StockFinancialIndicatorsFieldQDtprofit                 = "q_dtprofit"
	StockFinancialIndicatorsFieldQEPS                      = "q_eps"
	StockFinancialIndicatorsFieldQNetprofitMargin          = "q_netprofit_margin"
	StockFinancialIndicatorsFieldQGsprofitMargin           = "q_gsprofit_margin"
	StockFinancialIndicatorsFieldQExpToSales               = "q_exp_to_sales"
	StockFinancialIndicatorsFieldQProfitToGr               = "q_profit_to_gr"
	StockFinancialIndicatorsFieldQSaleexpToGr              = "q_saleexp_to_gr"
	StockFinancialIndicatorsFieldQAdminexpToGr             = "q_adminexp_to_gr"
	StockFinancialIndicatorsFieldQFinaexpToGr              = "q_finaexp_to_gr"
	StockFinancialIndicatorsFieldQImpairToGrTtm            = "q_impair_to_gr_ttm"
	StockFinancialIndicatorsFieldQGcToGr                   = "q_gc_to_gr"
	StockFinancialIndicatorsFieldQOpToGr                   = "q_op_to_gr"
	StockFinancialIndicatorsFieldQROE                      = "q_roe"
	StockFinancialIndicatorsFieldQDtROE                    = "q_dt_roe"
	StockFinancialIndicatorsFieldQNpta                     = "q_npta"
	StockFinancialIndicatorsFieldQOpincomeToEbt            = "q_opincome_to_ebt"
	StockFinancialIndicatorsFieldQInvestincomeToEbt        = "q_investincome_to_ebt"
	StockFinancialIndicatorsFieldQDtprofitToProfit         = "q_dtprofit_to_profit"
	StockFinancialIndicatorsFieldQSalescashToOr            = "q_salescash_to_or"
	StockFinancialIndicatorsFieldQOcfToSales               = "q_ocf_to_sales"
	StockFinancialIndicatorsFieldQOcfToOr                  = "q_ocf_to_or"
	StockFinancialIndicatorsFieldBasicEPSYoy               = "basic_eps_yoy"
	StockFinancialIndicatorsFieldDtEPSYoy                  = "dt_eps_yoy"
	StockFinancialIndicatorsFieldCFPSYoy                   = "cfps_yoy"
	StockFinancialIndicatorsFieldOpYoy                     = "op_yoy"
	StockFinancialIndicatorsFieldEbtYoy                    = "ebt_yoy"
	StockFinancialIndicatorsFieldNetprofitYoy              = "netprofit_yoy"
	StockFinancialIndicatorsFieldDtNetprofitYoy            = "dt_netprofit_yoy"
	StockFinancialIndicatorsFieldOcfYoy                    = "ocf_yoy"
	StockFinancialIndicatorsFieldROEYoy                    = "roe_yoy"
	StockFinancialIndicatorsFieldBPSYoy                    = "bps_yoy"
	StockFinancialIndicatorsFieldAssetsYoy                 = "assets_yoy"
	StockFinancialIndicatorsFieldEqtYoy                    = "eqt_yoy"
	StockFinancialIndicatorsFieldTrYoy                     = "tr_yoy"
	StockFinancialIndicatorsFieldOrYoy                     = "or_yoy"
	StockFinancialIndicatorsFieldQGrYoy                    = "q_gr_yoy"
	StockFinancialIndicatorsFieldQGrQoq                    = "q_gr_qoq"
	StockFinancialIndicatorsFieldQSalesYoy                 = "q_sales_yoy"
	StockFinancialIndicatorsFieldQSalesQoq                 = "q_sales_qoq"
	StockFinancialIndicatorsFieldQOpYoy                    = "q_op_yoy"
	StockFinancialIndicatorsFieldQOpQoq                    = "q_op_qoq"
	StockFinancialIndicatorsFieldQProfitYoy                = "q_profit_yoy"
	StockFinancialIndicatorsFieldQProfitQoq                = "q_profit_qoq"
	StockFinancialIndicatorsFieldQNetprofitYoy             = "q_netprofit_yoy"
	StockFinancialIndicatorsFieldQNetprofitQoq             = "q_netprofit_qoq"
	StockFinancialIndicatorsFieldEquityYoy                 = "equity_yoy"
	StockFinancialIndicatorsFieldRdExp                     = "rd_exp"
	StockFinancialIndicatorsFieldUpdateFlag                = "update_flag"
)

// Values accepted by the fina_indicator API.
var StockFinancialIndicatorsFields = []string{
	StockFinancialIndicatorsFieldTSCode,
	StockFinancialIndicatorsFieldAnnDate,
	StockFinancialIndicatorsFieldEndDate,
	StockFinancialIndicatorsFieldEPS,
	StockFinancialIndicatorsFieldDtEPS,
	StockFinancialIndicatorsFieldTotalRevenuePS,
	StockFinancialIndicatorsFieldRevenuePS,
	StockFinancialIndicatorsFieldCapitalResePS,
	StockFinancialIndicatorsFieldSurplusResePS,
	StockFinancialIndicatorsFieldUndistProfitPS,
	StockFinancialIndicatorsFieldExtraItem,
	StockFinancialIndicatorsFieldProfitDedt,
	StockFinancialIndicatorsFieldGrossMargin,
	StockFinancialIndicatorsFieldCurrentRatio,
	StockFinancialIndicatorsFieldQuickRatio,
	StockFinancialIndicatorsFieldCashRatio,
	StockFinancialIndicatorsFieldInvturnDays,
	StockFinancialIndicatorsFieldArturnDays,
	StockFinancialIndicatorsFieldInvTurn,
	StockFinancialIndicatorsFieldArTurn,
	StockFinancialIndicatorsFieldCaTurn,
	StockFinancialIndicatorsFieldFaTurn,
	StockFinancialIndicatorsFieldAssetsTurn,
	StockFinancialIndicatorsFieldOpIncome,
	StockFinancialIndicatorsFieldValuechangeIncome,
	StockFinancialIndicatorsFieldInterstIncome,
	StockFinancialIndicatorsFieldDaa,
	StockFinancialIndicatorsFieldEBIT,
	StockFinancialIndicatorsFieldEBITDA,
	StockFinancialIndicatorsFieldFCFF,
	StockFinancialIndicatorsFieldFCFE,
	StockFinancialIndicatorsFieldCurrentExint,
	StockFinancialIndicatorsFieldNoncurrentExint,
	StockFinancialIndicatorsFieldInterestdebt,
	StockFinancialIndicatorsFieldNetdebt,
	StockFinancialIndicatorsFieldTangibleAsset,
	StockFinancialIndicatorsFieldWorkingCapital,
	StockFinancialIndicatorsFieldNetworkingCapital,
	StockFinancialIndicatorsFieldInvestCapital,
	StockFinancialIndicatorsFieldRetainedEarnings,
	StockFinancialIndicatorsFieldDiluted2EPS,
	StockFinancialIndicatorsFieldBPS,
	StockFinancialIndicatorsFieldOCFPS,
	StockFinancialIndicatorsFieldRetainedps,
	StockFinancialIndicatorsFieldCFPS,
	StockFinancialIndicatorsFieldEBITPS,
	StockFinancialIndicatorsFieldFCFFPS,
	StockFinancialIndicatorsFieldFCFEPS,
	StockFinancialIndicatorsFieldNetprofitMargin,
	StockFinancialIndicatorsFieldGrossprofitMargin,
	StockFinancialIndicatorsFieldCogsOfSales,
	StockFinancialIndicatorsFieldExpenseOfSales,
	StockFinancialIndicatorsFieldProfitToGr,
	StockFinancialIndicatorsFieldSaleexpToGr,
	StockFinancialIndicatorsFieldAdminexpOfGr,
	StockFinancialIndicatorsFieldFinaexpOfGr,
	StockFinancialIndicatorsFieldImpaiTtm,
	StockFinancialIndicatorsFieldGcOfGr,
	StockFinancialIndicatorsFieldOpOfGr,
	StockFinancialIndicatorsFieldEBITOfGr,
	StockFinancialIndicatorsFieldROE,
	StockFinancialIndicatorsFieldROEWaa,
	StockFinancialIndicatorsFieldROEDt,
	StockFinancialIndicatorsFieldROA,
	StockFinancialIndicatorsFieldNpta,
	StockFinancialIndicatorsFieldROIC,
	StockFinancialIndicatorsFieldROEYearly,
	StockFinancialIndicatorsFieldRoa2Yearly,
	StockFinancialIndicatorsFieldROEAvg,
	StockFinancialIndicatorsFieldOpincomeOfEbt,
	StockFinancialIndicatorsFieldInvestincomeOfEbt,
	StockFinancialIndicatorsFieldNOpProfitOfEbt,
	StockFinancialIndicatorsFieldTaxToEbt,
	StockFinancialIndicatorsFieldDtprofitToProfit,
	StockFinancialIndicatorsFieldSalescashToOr,
	StockFinancialIndicatorsFieldOcfToOr,
	StockFinancialIndicatorsFieldOcfToOpincome,
	StockFinancialIndicatorsFieldCapitalizedToDa,
	StockFinancialIndicatorsFieldDebtToAssets,
	StockFinancialIndicatorsFieldAssetsToEqt,
	StockFinancialIndicatorsFieldDpAssetsToEqt,
	StockFinancialIndicatorsFieldCaToAssets,
	StockFinancialIndicatorsFieldNcaToAssets,
	StockFinancialIndicatorsFieldTbassetsToTotalassets,
	StockFinancialIndicatorsFieldIntToTalcap,
	StockFinancialIndicatorsFieldEqtToTalcapital,
	StockFinancialIndicatorsFieldCurrentdebtToDebt,
	StockFinancialIndicatorsFieldLongdebToDebt,
	StockFinancialIndicatorsFieldOcfToShortdebt,
	StockFinancialIndicatorsFieldDebtToEqt,
	StockFinancialIndicatorsFieldEqtToDebt,
	StockFinancialIndicatorsFieldEqtToInterestdebt,
	StockFinancialIndicatorsFieldTangibleassetToDebt,
	StockFinancialIndicatorsFieldTangassetToIntdebt,
	StockFinancialIndicatorsFieldTangibleassetToNetdebt,
	StockFinancialIndicatorsFieldOcfToDebt,
	StockFinancialIndicatorsFieldOcfToInterestdebt,
	StockFinancialIndicatorsFieldOcfToNetdebt,
	StockFinancialIndicatorsFieldEBITToInterest,
	StockFinancialIndicatorsFieldLongdebtToWorkingcapital,
	StockFinancialIndicatorsFieldEBITDAToDebt,
	StockFinancialIndicatorsFieldTurnDays,
	StockFinancialIndicatorsFieldROAYearly,
	StockFinancialIndicatorsFieldROADp,
	StockFinancialIndicatorsFieldFixedAssets,
	StockFinancialIndicatorsFieldProfitPrefinExp,
	StockFinancialIndicatorsFieldNonOpProfit,
	StockFinancialIndicatorsFieldOpToEbt,
	StockFinancialIndicatorsFieldNopToEbt,
	StockFinancialIndicatorsFieldOcfToProfit,
	StockFinancialIndicatorsFieldCashToLiqdebt,
	StockFinancialIndicatorsFieldCashToLiqdebtWithinterest,
	StockFinancialIndicatorsFieldOpToLiqdebt,
	StockFinancialIndicatorsFieldOpToDebt,
	StockFinancialIndicatorsFieldROICYearly,
	StockFinancialIndicatorsFieldTotalFaTrun,
	StockFinancialIndicatorsFieldProfitToOp,
	StockFinancialIndicatorsFieldQOpincome,
	StockFinancialIndicatorsFieldQInvestincome,
	StockFinancialIndicatorsFieldQDtprofit,
	StockFinancialIndicatorsFieldQEPS,
	StockFinancialIndicatorsFieldQNetprofitMargin,
	StockFinancialIndicatorsFieldQGsprofitMargin,
	StockFinancialIndicatorsFieldQExpToSales,
	StockFinancialIndicatorsFieldQProfitToGr,
	StockFinancialIndicatorsFieldQSaleexpToGr,
	StockFinancialIndicatorsFieldQAdminexpToGr,
	StockFinancialIndicatorsFieldQFinaexpToGr,
	StockFinancialIndicatorsFieldQImpairToGrTtm,
	StockFinancialIndicatorsFieldQGcToGr,
	StockFinancialIndicatorsFieldQOpToGr,
	StockFinancialIndicatorsFieldQROE,
	StockFinancialIndicatorsFieldQDtROE,
	StockFinancialIndicatorsFieldQNpta,
	StockFinancialIndicatorsFieldQOpincomeToEbt,
	StockFinancialIndicatorsFieldQInvestincomeToEbt,
	StockFinancialIndicatorsFieldQDtprofitToProfit,
	StockFinancialIndicatorsFieldQSalescashToOr,
	StockFinancialIndicatorsFieldQOcfToSales,
	StockFinancialIndicatorsFieldQOcfToOr,
	StockFinancialIndicatorsFieldBasicEPSYoy,
	StockFinancialIndicatorsFieldDtEPSYoy,
	StockFinancialIndicatorsFieldCFPSYoy,
	StockFinancialIndicatorsFieldOpYoy,
	StockFinancialIndicatorsFieldEbtYoy,
	StockFinancialIndicatorsFieldNetprofitYoy,
	StockFinancialIndicatorsFieldDtNetprofitYoy,
	StockFinancialIndicatorsFieldOcfYoy,
	StockFinancialIndicatorsFieldROEYoy,
	StockFinancialIndicatorsFieldBPSYoy,
	StockFinancialIndicatorsFieldAssetsYoy,
	StockFinancialIndicatorsFieldEqtYoy,
	StockFinancialIndicatorsFieldTrYoy,
	StockFinancialIndicatorsFieldOrYoy,
	StockFinancialIndicatorsFieldQGrYoy,
	StockFinancialIndicatorsFieldQGrQoq,
	StockFinancialIndicatorsFieldQSalesYoy,
	StockFinancialIndicatorsFieldQSalesQoq,
	StockFinancialIndicatorsFieldQOpYoy,
	StockFinancialIndicatorsFieldQOpQoq,
	StockFinancialIndicatorsFieldQProfitYoy,
	StockFinancialIndicatorsFieldQProfitQoq,
	StockFinancialIndicatorsFieldQNetprofitYoy,
	StockFinancialIndicatorsFieldQNetprofitQoq,
	StockFinancialIndicatorsFieldEquityYoy,
	StockFinancialIndicatorsFieldRdExp,
	StockFinancialIndicatorsFieldUpdateFlag,
}

// StockFinancialIndicatorsAPIName is the name of the fina_indicator API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockFinancialIndicatorsAPIName = "fina_indicator"

// StockFinancialIndicatorsParams holds the input parameters of the fina_indicator API.
// TSCode is required.
type StockFinancialIndicatorsParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the announcement date, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// StartDate is the first report period of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last report period of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Period is the report period, the last day of a quarter, formatted as YYYYMMDD.
	Period string `json:"period,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockFinancialIndicatorsParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("fina_indicator: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("fina_indicator: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockFinancialIndicatorsAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(StockFinancialIndicatorsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockFinancialIndicatorsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if err := validateDate(StockFinancialIndicatorsAPIName, "period", p.Period); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockFinancialIndicatorsFields, field) {
			return fmt.Errorf("fina_indicator: unknown field %q", field)
		}
	}

	return nil
}

// StockFinancialIndicatorsItem is one row of the fina_indicator response.
type StockFinancialIndicatorsItem struct {
	TSCode                    string  `json:"ts_code"`
	AnnDate                   string  `json:"ann_date"`
	EndDate                   string  `json:"end_date"`
	EPS                       float64 `json:"eps"`
	DtEPS                     float64 `json:"dt_eps"`
	TotalRevenuePS            float64 `json:"total_revenue_ps"`
	RevenuePS                 float64 `json:"revenue_ps"`
	CapitalResePS             float64 `json:"capital_rese_ps"`
	SurplusResePS             float64 `json:"surplus_rese_ps"`
	UndistProfitPS            float64 `json:"undist_profit_ps"`
	ExtraItem                 float64 `json:"extra_item"`
	ProfitDedt                float64 `json:"profit_dedt"`
	GrossMargin               float64 `json:"gross_margin"`
	CurrentRatio              float64 `json:"current_ratio"`
	QuickRatio                float64 `json:"quick_ratio"`
	CashRatio                 float64 `json:"cash_ratio"`
	InvturnDays               float64 `json:"invturn_days"`
	ArturnDays                float64 `json:"arturn_days"`
	InvTurn                   float64 `json:"inv_turn"`
	ArTurn                    float64 `json:"ar_turn"`
	CaTurn                    float64 `json:"ca_turn"`
	FaTurn                    float64 `json:"fa_turn"`
	AssetsTurn                float64 `json:"assets_turn"`
	OpIncome                  float64 `json:"op_income"`
	ValuechangeIncome         float64 `json:"valuechange_income"`
	InterstIncome             float64 `json:"interst_income"`
	Daa                       float64 `json:"daa"`
	EBIT                      float64 `json:"ebit"`
	EBITDA                    float64 `json:"ebitda"`
	FCFF                      float64 `json:"fcff"`
	FCFE                      float64 `json:"fcfe"`
	CurrentExint              float64 `json:"current_exint"`
	NoncurrentExint           float64 `json:"noncurrent_exint"`
	Interestdebt              float64 `json:"interestdebt"`
	Netdebt                   float64 `json:"netdebt"`
	TangibleAsset             float64 `json:"tangible_asset"`
	WorkingCapital            float64 `json:"working_capital"`
	NetworkingCapital         float64 `json:"networking_capital"`
	InvestCapital             float64 `json:"invest_capital"`
	RetainedEarnings          float64 `json:"retained_earnings"`
	Diluted2EPS               float64 `json:"diluted2_eps"`
	BPS                       float64 `json:"bps"`
	OCFPS                     float64 `json:"ocfps"`
	Retainedps                float64 `json:"retainedps"`
	CFPS                      float64 `json:"cfps"`
	EBITPS                    float64 `json:"ebit_ps"`
	FCFFPS                    float64 `json:"fcff_ps"`
	FCFEPS                    float64 `json:"fcfe_ps"`
	NetprofitMargin           float64 `json:"netprofit_margin"`
	GrossprofitMargin         float64 `json:"grossprofit_margin"`
	CogsOfSales               float64 `json:"cogs_of_sales"`
	ExpenseOfSales            float64 `json:"expense_of_sales"`
	ProfitToGr                float64 `json:"profit_to_gr"`
	SaleexpToGr               float64 `json:"saleexp_to_gr"`
	AdminexpOfGr              float64 `json:"adminexp_of_gr"`
	FinaexpOfGr               float64 `json:"finaexp_of_gr"`
	ImpaiTtm                  float64 `json:"impai_ttm"`
	GcOfGr                    float64 `json:"gc_of_gr"`
	OpOfGr                    float64 `json:"op_of_gr"`
	EBITOfGr                  float64 `json:"ebit_of_gr"`
	ROE                       float64 `json:"roe"`
	ROEWaa                    float64 `json:"roe_waa"`
	ROEDt                     float64 `json:"roe_dt"`
	ROA                       float64 `json:"roa"`
	Npta                      float64 `json:"npta"`
	ROIC                      float64 `json:"roic"`
	ROEYearly                 float64 `json:"roe_yearly"`
	Roa2Yearly                float64 `json:"roa2_yearly"`
	ROEAvg                    float64 `json:"roe_avg"`
	OpincomeOfEbt             float64 `json:"opincome_of_ebt"`
	InvestincomeOfEbt         float64 `json:"investincome_of_ebt"`
	NOpProfitOfEbt            float64 `json:"n_op_profit_of_ebt"`
	TaxToEbt                  float64 `json:"tax_to_ebt"`
	DtprofitToProfit          float64 `json:"dtprofit_to_profit"`
	SalescashToOr             float64 `json:"salescash_to_or"`
	OcfToOr                   float64 `json:"ocf_to_or"`
	OcfToOpincome             float64 `json:"ocf_to_opincome"`
	CapitalizedToDa           float64 `json:"capitalized_to_da"`
	DebtToAssets              float64 `json:"debt_to_assets"`
	AssetsToEqt               float64 `json:"assets_to_eqt"`
	DpAssetsToEqt             float64 `json:"dp_assets_to_eqt"`
	CaToAssets                float64 `json:"ca_to_assets"`
	NcaToAssets               float64 `json:"nca_to_assets"`
	TbassetsToTotalassets     float64 `json:"tbassets_to_totalassets"`
	IntToTalcap               float64 `json:"int_to_talcap"`
	EqtToTalcapital           float64 `json:"eqt_to_talcapital"`
	CurrentdebtToDebt         float64 `json:"currentdebt_to_debt"`
	LongdebToDebt             float64 `json:"longdeb_to_debt"`
	OcfToShortdebt            float64 `json:"ocf_to_shortdebt"`
	DebtToEqt                 float64 `json:"debt_to_eqt"`
	EqtToDebt                 float64 `json:"eqt_to_debt"`
	EqtToInterestdebt         float64 `json:"eqt_to_interestdebt"`
	TangibleassetToDebt       float64 `json:"tangibleasset_to_debt"`
	TangassetToIntdebt        float64 `json:"tangasset_to_intdebt"`
	TangibleassetToNetdebt    float64 `json:"tangibleasset_to_netdebt"`
	OcfToDebt                 float64 `json:"ocf_to_debt"`
	OcfToInterestdebt         float64 `json:"ocf_to_interestdebt"`
	OcfToNetdebt              float64 `json:"ocf_to_netdebt"`
	EBITToInterest            float64 `json:"ebit_to_interest"`
	LongdebtToWorkingcapital  float64 `json:"longdebt_to_workingcapital"`
	EBITDAToDebt              float64 `json:"ebitda_to_debt"`
	TurnDays                  float64 `json:"turn_days"`
	ROAYearly                 float64 `json:"roa_yearly"`
	ROADp                     float64 `json:"roa_dp"`
	FixedAssets               float64 `json:"fixed_assets"`
	ProfitPrefinExp           float64 `json:"profit_prefin_exp"`
	NonOpProfit               float64 `json:"non_op_profit"`
	OpToEbt                   float64 `json:"op_to_ebt"`
	NopToEbt                  float64 `json:"nop_to_ebt"`
	OcfToProfit               float64 `json:"ocf_to_profit"`
	CashToLiqdebt             float64 `json:"cash_to_liqdebt"`
	CashToLiqdebtWithinterest float64 `json:"cash_to_liqdebt_withinterest"`
	OpToLiqdebt               float64 `json:"op_to_liqdebt"`
	OpToDebt                  float64 `json:"op_to_debt"`
	ROICYearly                float64 `json:"roic_yearly"`
	TotalFaTrun               float64 `json:"total_fa_trun"`
	ProfitToOp                float64 `json:"profit_to_op"`
	QOpincome                 float64 `json:"q_opincome"`
	QInvestincome             float64 `json:"q_investincome"`
	QDtprofit                 float64 `json:"q_dtprofit"`
	QEPS                      float64 `json:"q_eps"`
	QNetprofitMargin          float64 `json:"q_netprofit_margin"`
	QGsprofitMargin           float64 `json:"q_gsprofit_margin"`
	QExpToSales               float64 `json:"q_exp_to_sales"`
	QProfitToGr               float64 `json:"q_profit_to_gr"`
	QSaleexpToGr              float64 `json:"q_saleexp_to_gr"`
	QAdminexpToGr             float64 `json:"q_adminexp_to_gr"`
	QFinaexpToGr              float64 `json:"q_finaexp_to_gr"`
	QImpairToGrTtm            float64 `json:"q_impair_to_gr_ttm"`
	QGcToGr                   float64 `json:"q_gc_to_gr"`
	QOpToGr                   float64 `json:"q_op_to_gr"`
	QROE                      float64 `json:"q_roe"`
	QDtROE                    float64 `json:"q_dt_roe"`
	QNpta                     float64 `json:"q_npta"`
	QOpincomeToEbt            float64 `json:"q_opincome_to_ebt"`
	QInvestincomeToEbt        float64 `json:"q_investincome_to_ebt"`
	QDtprofitToProfit         float64 `json:"q_dtprofit_to_profit"`
	QSalescashToOr            float64 `json:"q_salescash_to_or"`
	QOcfToSales               float64 `json:"q_ocf_to_sales"`
	QOcfToOr                  float64 `json:"q_ocf_to_or"`
	BasicEPSYoy               float64 `json:"basic_eps_yoy"`
	DtEPSYoy                  float64 `json:"dt_eps_yoy"`
	CFPSYoy                   float64 `json:"cfps_yoy"`
	OpYoy                     float64 `json:"op_yoy"`
	EbtYoy                    float64 `json:"ebt_yoy"`
	NetprofitYoy              float64 `json:"netprofit_yoy"`
	DtNetprofitYoy            float64 `json:"dt_netprofit_yoy"`
	OcfYoy                    float64 `json:"ocf_yoy"`
	ROEYoy                    float64 `json:"roe_yoy"`
	BPSYoy                    float64 `json:"bps_yoy"`
	AssetsYoy                 float64 `json:"assets_yoy"`
	EqtYoy                    float64 `json:"eqt_yoy"`
	TrYoy                     float64 `json:"tr_yoy"`
	OrYoy                     float64 `json:"or_yoy"`
	QGrYoy                    float64 `json:"q_gr_yoy"`
	QGrQoq                    float64 `json:"q_gr_qoq"`
	QSalesYoy                 float64 `json:"q_sales_yoy"`
	QSalesQoq                 float64 `json:"q_sales_qoq"`
	QOpYoy                    float64 `json:"q_op_yoy"`
	QOpQoq                    float64 `json:"q_op_qoq"`
	QProfitYoy                float64 `json:"q_profit_yoy"`
	QProfitQoq                float64 `json:"q_profit_qoq"`
	QNetprofitYoy             float64 `json:"q_netprofit_yoy"`
	QNetprofitQoq             float64 `json:"q_netprofit_qoq"`
	EquityYoy                 float64 `json:"equity_yoy"`
	RdExp                     float64 `json:"rd_exp"`
	UpdateFlag                string  `json:"update_flag"`
}

// StockFinancialIndicatorsList is a list of fina_indicator rows.
type StockFinancialIndicatorsList []*StockFinancialIndicatorsItem

// FinancialIndicators returns the financial indicators of a listed company. The
// parameters select the stock, the announcement date and the report periods to
// fetch, ts_code is required.
//
// API: fina_indicator, see https://tushare.pro/document/2?doc_id=79.
// The API requires 2000 points and returns at most 100 rows per request, more
// rows are fetched by narrowing the report periods. It only returns the history
// of a single stock, the indicators of a whole quarter are fetched with the
// fina_indicator_vip API. It documents no limit and offset, so the request is
// not paginated, and no frequency limit, so it falls back to the base rate
// limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) FinancialIndicators(ctx context.Context, params *StockFinancialIndicatorsParams, opts ...*RequestOption) (StockFinancialIndicatorsList, error) {
	if params == nil {
		params = &StockFinancialIndicatorsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockFinancialIndicatorsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockFinancialIndicatorsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
