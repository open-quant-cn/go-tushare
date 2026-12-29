package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the income response.
const (
	StockIncomeStatementFieldTSCode                 = "ts_code"
	StockIncomeStatementFieldAnnDate                = "ann_date"
	StockIncomeStatementFieldFAnnDate               = "f_ann_date"
	StockIncomeStatementFieldEndDate                = "end_date"
	StockIncomeStatementFieldReportType             = "report_type"
	StockIncomeStatementFieldCompType               = "comp_type"
	StockIncomeStatementFieldEndType                = "end_type"
	StockIncomeStatementFieldBasicEPS               = "basic_eps"
	StockIncomeStatementFieldDilutedEPS             = "diluted_eps"
	StockIncomeStatementFieldTotalRevenue           = "total_revenue"
	StockIncomeStatementFieldRevenue                = "revenue"
	StockIncomeStatementFieldIntIncome              = "int_income"
	StockIncomeStatementFieldPremEarned             = "prem_earned"
	StockIncomeStatementFieldCommIncome             = "comm_income"
	StockIncomeStatementFieldNCommisIncome          = "n_commis_income"
	StockIncomeStatementFieldNOthIncome             = "n_oth_income"
	StockIncomeStatementFieldNOthBIncome            = "n_oth_b_income"
	StockIncomeStatementFieldPremIncome             = "prem_income"
	StockIncomeStatementFieldOutPrem                = "out_prem"
	StockIncomeStatementFieldUnePremReser           = "une_prem_reser"
	StockIncomeStatementFieldReinsIncome            = "reins_income"
	StockIncomeStatementFieldNSecTbIncome           = "n_sec_tb_income"
	StockIncomeStatementFieldNSecUwIncome           = "n_sec_uw_income"
	StockIncomeStatementFieldNAssetMgIncome         = "n_asset_mg_income"
	StockIncomeStatementFieldOthBIncome             = "oth_b_income"
	StockIncomeStatementFieldFvValueChgGain         = "fv_value_chg_gain"
	StockIncomeStatementFieldInvestIncome           = "invest_income"
	StockIncomeStatementFieldAssInvestIncome        = "ass_invest_income"
	StockIncomeStatementFieldForexGain              = "forex_gain"
	StockIncomeStatementFieldTotalCogs              = "total_cogs"
	StockIncomeStatementFieldOperCost               = "oper_cost"
	StockIncomeStatementFieldIntExp                 = "int_exp"
	StockIncomeStatementFieldCommExp                = "comm_exp"
	StockIncomeStatementFieldBizTaxSurchg           = "biz_tax_surchg"
	StockIncomeStatementFieldSellExp                = "sell_exp"
	StockIncomeStatementFieldAdminExp               = "admin_exp"
	StockIncomeStatementFieldFinExp                 = "fin_exp"
	StockIncomeStatementFieldAssetsImpairLoss       = "assets_impair_loss"
	StockIncomeStatementFieldPremRefund             = "prem_refund"
	StockIncomeStatementFieldCompensPayout          = "compens_payout"
	StockIncomeStatementFieldReserInsurLiab         = "reser_insur_liab"
	StockIncomeStatementFieldDivPayt                = "div_payt"
	StockIncomeStatementFieldReinsExp               = "reins_exp"
	StockIncomeStatementFieldOperExp                = "oper_exp"
	StockIncomeStatementFieldCompensPayoutRefu      = "compens_payout_refu"
	StockIncomeStatementFieldInsurReserRefu         = "insur_reser_refu"
	StockIncomeStatementFieldReinsCostRefund        = "reins_cost_refund"
	StockIncomeStatementFieldOtherBusCost           = "other_bus_cost"
	StockIncomeStatementFieldOperateProfit          = "operate_profit"
	StockIncomeStatementFieldNonOperIncome          = "non_oper_income"
	StockIncomeStatementFieldNonOperExp             = "non_oper_exp"
	StockIncomeStatementFieldNcaDisploss            = "nca_disploss"
	StockIncomeStatementFieldTotalProfit            = "total_profit"
	StockIncomeStatementFieldIncomeTax              = "income_tax"
	StockIncomeStatementFieldNIncome                = "n_income"
	StockIncomeStatementFieldNIncomeAttrP           = "n_income_attr_p"
	StockIncomeStatementFieldMinorityGain           = "minority_gain"
	StockIncomeStatementFieldOthComprIncome         = "oth_compr_income"
	StockIncomeStatementFieldTComprIncome           = "t_compr_income"
	StockIncomeStatementFieldComprIncAttrP          = "compr_inc_attr_p"
	StockIncomeStatementFieldComprIncAttrMS         = "compr_inc_attr_m_s"
	StockIncomeStatementFieldEBIT                   = "ebit"
	StockIncomeStatementFieldEBITDA                 = "ebitda"
	StockIncomeStatementFieldInsuranceExp           = "insurance_exp"
	StockIncomeStatementFieldUndistProfit           = "undist_profit"
	StockIncomeStatementFieldDistableProfit         = "distable_profit"
	StockIncomeStatementFieldRdExp                  = "rd_exp"
	StockIncomeStatementFieldFinExpIntExp           = "fin_exp_int_exp"
	StockIncomeStatementFieldFinExpIntInc           = "fin_exp_int_inc"
	StockIncomeStatementFieldTransferSurplusRese    = "transfer_surplus_rese"
	StockIncomeStatementFieldTransferHousingImprest = "transfer_housing_imprest"
	StockIncomeStatementFieldTransferOth            = "transfer_oth"
	StockIncomeStatementFieldAdjLossgain            = "adj_lossgain"
	StockIncomeStatementFieldWithdraLegalSurplus    = "withdra_legal_surplus"
	StockIncomeStatementFieldWithdraLegalPubfund    = "withdra_legal_pubfund"
	StockIncomeStatementFieldWithdraBizDevfund      = "withdra_biz_devfund"
	StockIncomeStatementFieldWithdraReseFund        = "withdra_rese_fund"
	StockIncomeStatementFieldWithdraOthErsu         = "withdra_oth_ersu"
	StockIncomeStatementFieldWorkersWelfare         = "workers_welfare"
	StockIncomeStatementFieldDistrProfitShrhder     = "distr_profit_shrhder"
	StockIncomeStatementFieldPrfsharePayableDvd     = "prfshare_payable_dvd"
	StockIncomeStatementFieldComsharePayableDvd     = "comshare_payable_dvd"
	StockIncomeStatementFieldCapitComstockDiv       = "capit_comstock_div"
	StockIncomeStatementFieldNetAfterNrLpCorrect    = "net_after_nr_lp_correct"
	StockIncomeStatementFieldCreditImpaLoss         = "credit_impa_loss"
	StockIncomeStatementFieldNetExpoHedgingBenefits = "net_expo_hedging_benefits"
	StockIncomeStatementFieldOthImpairLossAssets    = "oth_impair_loss_assets"
	StockIncomeStatementFieldTotalOpcost            = "total_opcost"
	StockIncomeStatementFieldAmodcostFinAssets      = "amodcost_fin_assets"
	StockIncomeStatementFieldOthIncome              = "oth_income"
	StockIncomeStatementFieldAssetDispIncome        = "asset_disp_income"
	StockIncomeStatementFieldContinuedNetProfit     = "continued_net_profit"
	StockIncomeStatementFieldEndNetProfit           = "end_net_profit"
	StockIncomeStatementFieldUpdateFlag             = "update_flag"
)

// Values accepted by the income API.
var stockIncomeStatementFields = []string{
	StockIncomeStatementFieldTSCode,
	StockIncomeStatementFieldAnnDate,
	StockIncomeStatementFieldFAnnDate,
	StockIncomeStatementFieldEndDate,
	StockIncomeStatementFieldReportType,
	StockIncomeStatementFieldCompType,
	StockIncomeStatementFieldEndType,
	StockIncomeStatementFieldBasicEPS,
	StockIncomeStatementFieldDilutedEPS,
	StockIncomeStatementFieldTotalRevenue,
	StockIncomeStatementFieldRevenue,
	StockIncomeStatementFieldIntIncome,
	StockIncomeStatementFieldPremEarned,
	StockIncomeStatementFieldCommIncome,
	StockIncomeStatementFieldNCommisIncome,
	StockIncomeStatementFieldNOthIncome,
	StockIncomeStatementFieldNOthBIncome,
	StockIncomeStatementFieldPremIncome,
	StockIncomeStatementFieldOutPrem,
	StockIncomeStatementFieldUnePremReser,
	StockIncomeStatementFieldReinsIncome,
	StockIncomeStatementFieldNSecTbIncome,
	StockIncomeStatementFieldNSecUwIncome,
	StockIncomeStatementFieldNAssetMgIncome,
	StockIncomeStatementFieldOthBIncome,
	StockIncomeStatementFieldFvValueChgGain,
	StockIncomeStatementFieldInvestIncome,
	StockIncomeStatementFieldAssInvestIncome,
	StockIncomeStatementFieldForexGain,
	StockIncomeStatementFieldTotalCogs,
	StockIncomeStatementFieldOperCost,
	StockIncomeStatementFieldIntExp,
	StockIncomeStatementFieldCommExp,
	StockIncomeStatementFieldBizTaxSurchg,
	StockIncomeStatementFieldSellExp,
	StockIncomeStatementFieldAdminExp,
	StockIncomeStatementFieldFinExp,
	StockIncomeStatementFieldAssetsImpairLoss,
	StockIncomeStatementFieldPremRefund,
	StockIncomeStatementFieldCompensPayout,
	StockIncomeStatementFieldReserInsurLiab,
	StockIncomeStatementFieldDivPayt,
	StockIncomeStatementFieldReinsExp,
	StockIncomeStatementFieldOperExp,
	StockIncomeStatementFieldCompensPayoutRefu,
	StockIncomeStatementFieldInsurReserRefu,
	StockIncomeStatementFieldReinsCostRefund,
	StockIncomeStatementFieldOtherBusCost,
	StockIncomeStatementFieldOperateProfit,
	StockIncomeStatementFieldNonOperIncome,
	StockIncomeStatementFieldNonOperExp,
	StockIncomeStatementFieldNcaDisploss,
	StockIncomeStatementFieldTotalProfit,
	StockIncomeStatementFieldIncomeTax,
	StockIncomeStatementFieldNIncome,
	StockIncomeStatementFieldNIncomeAttrP,
	StockIncomeStatementFieldMinorityGain,
	StockIncomeStatementFieldOthComprIncome,
	StockIncomeStatementFieldTComprIncome,
	StockIncomeStatementFieldComprIncAttrP,
	StockIncomeStatementFieldComprIncAttrMS,
	StockIncomeStatementFieldEBIT,
	StockIncomeStatementFieldEBITDA,
	StockIncomeStatementFieldInsuranceExp,
	StockIncomeStatementFieldUndistProfit,
	StockIncomeStatementFieldDistableProfit,
	StockIncomeStatementFieldRdExp,
	StockIncomeStatementFieldFinExpIntExp,
	StockIncomeStatementFieldFinExpIntInc,
	StockIncomeStatementFieldTransferSurplusRese,
	StockIncomeStatementFieldTransferHousingImprest,
	StockIncomeStatementFieldTransferOth,
	StockIncomeStatementFieldAdjLossgain,
	StockIncomeStatementFieldWithdraLegalSurplus,
	StockIncomeStatementFieldWithdraLegalPubfund,
	StockIncomeStatementFieldWithdraBizDevfund,
	StockIncomeStatementFieldWithdraReseFund,
	StockIncomeStatementFieldWithdraOthErsu,
	StockIncomeStatementFieldWorkersWelfare,
	StockIncomeStatementFieldDistrProfitShrhder,
	StockIncomeStatementFieldPrfsharePayableDvd,
	StockIncomeStatementFieldComsharePayableDvd,
	StockIncomeStatementFieldCapitComstockDiv,
	StockIncomeStatementFieldNetAfterNrLpCorrect,
	StockIncomeStatementFieldCreditImpaLoss,
	StockIncomeStatementFieldNetExpoHedgingBenefits,
	StockIncomeStatementFieldOthImpairLossAssets,
	StockIncomeStatementFieldTotalOpcost,
	StockIncomeStatementFieldAmodcostFinAssets,
	StockIncomeStatementFieldOthIncome,
	StockIncomeStatementFieldAssetDispIncome,
	StockIncomeStatementFieldContinuedNetProfit,
	StockIncomeStatementFieldEndNetProfit,
	StockIncomeStatementFieldUpdateFlag,
}

// stockIncomeStatementAPIName is the name of the income API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockIncomeStatementAPIName = "income"

// StockIncomeStatementParams holds the input parameters of the income API.
// TSCode is required.
type StockIncomeStatementParams struct {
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
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockIncomeStatementParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("income: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("income: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockIncomeStatementAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(stockIncomeStatementAPIName, "f_ann_date", p.FAnnDate); err != nil {
		return err
	}
	if err := validateDate(stockIncomeStatementAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockIncomeStatementAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if err := validateDate(stockIncomeStatementAPIName, "period", p.Period); err != nil {
		return err
	}
	if p.ReportType != "" && !slices.Contains(stockFinancialReportTypes, p.ReportType) {
		return fmt.Errorf("income: invalid report_type %q", p.ReportType)
	}
	if p.CompType != "" && !slices.Contains(stockFinancialCompanyTypes, p.CompType) {
		return fmt.Errorf("income: invalid comp_type %q", p.CompType)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockIncomeStatementFields, field) {
			return fmt.Errorf("income: unknown field %q", field)
		}
	}

	return nil
}

// StockIncomeStatementItem is one row of the income response.
type StockIncomeStatementItem struct {
	TSCode                 string                    `json:"ts_code"`
	AnnDate                string                    `json:"ann_date"`
	FAnnDate               string                    `json:"f_ann_date"`
	EndDate                string                    `json:"end_date"`
	ReportType             StockFinancialReportType  `json:"report_type"`
	CompType               StockFinancialCompanyType `json:"comp_type"`
	EndType                string                    `json:"end_type"`
	BasicEPS               float64                   `json:"basic_eps"`
	DilutedEPS             float64                   `json:"diluted_eps"`
	TotalRevenue           float64                   `json:"total_revenue"`
	Revenue                float64                   `json:"revenue"`
	IntIncome              float64                   `json:"int_income"`
	PremEarned             float64                   `json:"prem_earned"`
	CommIncome             float64                   `json:"comm_income"`
	NCommisIncome          float64                   `json:"n_commis_income"`
	NOthIncome             float64                   `json:"n_oth_income"`
	NOthBIncome            float64                   `json:"n_oth_b_income"`
	PremIncome             float64                   `json:"prem_income"`
	OutPrem                float64                   `json:"out_prem"`
	UnePremReser           float64                   `json:"une_prem_reser"`
	ReinsIncome            float64                   `json:"reins_income"`
	NSecTbIncome           float64                   `json:"n_sec_tb_income"`
	NSecUwIncome           float64                   `json:"n_sec_uw_income"`
	NAssetMgIncome         float64                   `json:"n_asset_mg_income"`
	OthBIncome             float64                   `json:"oth_b_income"`
	FvValueChgGain         float64                   `json:"fv_value_chg_gain"`
	InvestIncome           float64                   `json:"invest_income"`
	AssInvestIncome        float64                   `json:"ass_invest_income"`
	ForexGain              float64                   `json:"forex_gain"`
	TotalCogs              float64                   `json:"total_cogs"`
	OperCost               float64                   `json:"oper_cost"`
	IntExp                 float64                   `json:"int_exp"`
	CommExp                float64                   `json:"comm_exp"`
	BizTaxSurchg           float64                   `json:"biz_tax_surchg"`
	SellExp                float64                   `json:"sell_exp"`
	AdminExp               float64                   `json:"admin_exp"`
	FinExp                 float64                   `json:"fin_exp"`
	AssetsImpairLoss       float64                   `json:"assets_impair_loss"`
	PremRefund             float64                   `json:"prem_refund"`
	CompensPayout          float64                   `json:"compens_payout"`
	ReserInsurLiab         float64                   `json:"reser_insur_liab"`
	DivPayt                float64                   `json:"div_payt"`
	ReinsExp               float64                   `json:"reins_exp"`
	OperExp                float64                   `json:"oper_exp"`
	CompensPayoutRefu      float64                   `json:"compens_payout_refu"`
	InsurReserRefu         float64                   `json:"insur_reser_refu"`
	ReinsCostRefund        float64                   `json:"reins_cost_refund"`
	OtherBusCost           float64                   `json:"other_bus_cost"`
	OperateProfit          float64                   `json:"operate_profit"`
	NonOperIncome          float64                   `json:"non_oper_income"`
	NonOperExp             float64                   `json:"non_oper_exp"`
	NcaDisploss            float64                   `json:"nca_disploss"`
	TotalProfit            float64                   `json:"total_profit"`
	IncomeTax              float64                   `json:"income_tax"`
	NIncome                float64                   `json:"n_income"`
	NIncomeAttrP           float64                   `json:"n_income_attr_p"`
	MinorityGain           float64                   `json:"minority_gain"`
	OthComprIncome         float64                   `json:"oth_compr_income"`
	TComprIncome           float64                   `json:"t_compr_income"`
	ComprIncAttrP          float64                   `json:"compr_inc_attr_p"`
	ComprIncAttrMS         float64                   `json:"compr_inc_attr_m_s"`
	EBIT                   float64                   `json:"ebit"`
	EBITDA                 float64                   `json:"ebitda"`
	InsuranceExp           float64                   `json:"insurance_exp"`
	UndistProfit           float64                   `json:"undist_profit"`
	DistableProfit         float64                   `json:"distable_profit"`
	RdExp                  float64                   `json:"rd_exp"`
	FinExpIntExp           float64                   `json:"fin_exp_int_exp"`
	FinExpIntInc           float64                   `json:"fin_exp_int_inc"`
	TransferSurplusRese    float64                   `json:"transfer_surplus_rese"`
	TransferHousingImprest float64                   `json:"transfer_housing_imprest"`
	TransferOth            float64                   `json:"transfer_oth"`
	AdjLossgain            float64                   `json:"adj_lossgain"`
	WithdraLegalSurplus    float64                   `json:"withdra_legal_surplus"`
	WithdraLegalPubfund    float64                   `json:"withdra_legal_pubfund"`
	WithdraBizDevfund      float64                   `json:"withdra_biz_devfund"`
	WithdraReseFund        float64                   `json:"withdra_rese_fund"`
	WithdraOthErsu         float64                   `json:"withdra_oth_ersu"`
	WorkersWelfare         float64                   `json:"workers_welfare"`
	DistrProfitShrhder     float64                   `json:"distr_profit_shrhder"`
	PrfsharePayableDvd     float64                   `json:"prfshare_payable_dvd"`
	ComsharePayableDvd     float64                   `json:"comshare_payable_dvd"`
	CapitComstockDiv       float64                   `json:"capit_comstock_div"`
	NetAfterNrLpCorrect    float64                   `json:"net_after_nr_lp_correct"`
	CreditImpaLoss         float64                   `json:"credit_impa_loss"`
	NetExpoHedgingBenefits float64                   `json:"net_expo_hedging_benefits"`
	OthImpairLossAssets    float64                   `json:"oth_impair_loss_assets"`
	TotalOpcost            float64                   `json:"total_opcost"`
	AmodcostFinAssets      float64                   `json:"amodcost_fin_assets"`
	OthIncome              float64                   `json:"oth_income"`
	AssetDispIncome        float64                   `json:"asset_disp_income"`
	ContinuedNetProfit     float64                   `json:"continued_net_profit"`
	EndNetProfit           float64                   `json:"end_net_profit"`
	UpdateFlag             string                    `json:"update_flag"`
}

// StockIncomeStatementList is a list of income rows.
type StockIncomeStatementList []*StockIncomeStatementItem

// IncomeStatement returns the income statements of a listed company. The
// parameters select the stock, the announcement dates and the report periods
// to fetch, ts_code is required.
//
// API: income, see https://tushare.pro/document/2?doc_id=33.
// The API requires 2000 points and only returns the history of a single stock,
// the statements of a whole quarter are fetched with the income_vip API. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) IncomeStatement(ctx context.Context, params *StockIncomeStatementParams, opts ...*RequestOption) (StockIncomeStatementList, error) {
	if params == nil {
		params = &StockIncomeStatementParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockIncomeStatementAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockIncomeStatementList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
