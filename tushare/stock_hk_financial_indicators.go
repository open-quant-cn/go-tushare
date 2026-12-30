package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the hk_fina_indicator response.
const (
	HKFinancialIndicatorsFieldTSCode                 = "ts_code"
	HKFinancialIndicatorsFieldName                   = "name"
	HKFinancialIndicatorsFieldEndDate                = "end_date"
	HKFinancialIndicatorsFieldIndType                = "ind_type"
	HKFinancialIndicatorsFieldReportType             = "report_type"
	HKFinancialIndicatorsFieldStdReportDate          = "std_report_date"
	HKFinancialIndicatorsFieldPerNetcashOperate      = "per_netcash_operate"
	HKFinancialIndicatorsFieldPerOI                  = "per_oi"
	HKFinancialIndicatorsFieldBps                    = "bps"
	HKFinancialIndicatorsFieldBasicEPS               = "basic_eps"
	HKFinancialIndicatorsFieldDilutedEPS             = "diluted_eps"
	HKFinancialIndicatorsFieldOperateIncome          = "operate_income"
	HKFinancialIndicatorsFieldOperateIncomeYoy       = "operate_income_yoy"
	HKFinancialIndicatorsFieldGrossProfit            = "gross_profit"
	HKFinancialIndicatorsFieldGrossProfitYoy         = "gross_profit_yoy"
	HKFinancialIndicatorsFieldHolderProfit           = "holder_profit"
	HKFinancialIndicatorsFieldHolderProfitYoy        = "holder_profit_yoy"
	HKFinancialIndicatorsFieldGrossProfitRatio       = "gross_profit_ratio"
	HKFinancialIndicatorsFieldEPSTtm                 = "eps_ttm"
	HKFinancialIndicatorsFieldOperateIncomeQoq       = "operate_income_qoq"
	HKFinancialIndicatorsFieldNetProfitRatio         = "net_profit_ratio"
	HKFinancialIndicatorsFieldROEAvg                 = "roe_avg"
	HKFinancialIndicatorsFieldGrossProfitQoq         = "gross_profit_qoq"
	HKFinancialIndicatorsFieldROA                    = "roa"
	HKFinancialIndicatorsFieldHolderProfitQoq        = "holder_profit_qoq"
	HKFinancialIndicatorsFieldROEYearly              = "roe_yearly"
	HKFinancialIndicatorsFieldROICYearly             = "roic_yearly"
	HKFinancialIndicatorsFieldTotalAssets            = "total_assets"
	HKFinancialIndicatorsFieldTotalLiabilities       = "total_liabilities"
	HKFinancialIndicatorsFieldTaxEbt                 = "tax_ebt"
	HKFinancialIndicatorsFieldOcfSales               = "ocf_sales"
	HKFinancialIndicatorsFieldTotalParentEquity      = "total_parent_equity"
	HKFinancialIndicatorsFieldDebtAssetRatio         = "debt_asset_ratio"
	HKFinancialIndicatorsFieldOperateProfit          = "operate_profit"
	HKFinancialIndicatorsFieldPretaxProfit           = "pretax_profit"
	HKFinancialIndicatorsFieldNetcashOperate         = "netcash_operate"
	HKFinancialIndicatorsFieldNetcashInvest          = "netcash_invest"
	HKFinancialIndicatorsFieldNetcashFinance         = "netcash_finance"
	HKFinancialIndicatorsFieldEndCash                = "end_cash"
	HKFinancialIndicatorsFieldDiviRatio              = "divi_ratio"
	HKFinancialIndicatorsFieldDividendRate           = "dividend_rate"
	HKFinancialIndicatorsFieldCurrentRatio           = "current_ratio"
	HKFinancialIndicatorsFieldCommonAcs              = "common_acs"
	HKFinancialIndicatorsFieldCurrentdebtDebt        = "currentdebt_debt"
	HKFinancialIndicatorsFieldIssuedCommonShares     = "issued_common_shares"
	HKFinancialIndicatorsFieldHkCommonShares         = "hk_common_shares"
	HKFinancialIndicatorsFieldPerShares              = "per_shares"
	HKFinancialIndicatorsFieldTotalMarketCap         = "total_market_cap"
	HKFinancialIndicatorsFieldHkskMarketCap          = "hksk_market_cap"
	HKFinancialIndicatorsFieldPETtm                  = "pe_ttm"
	HKFinancialIndicatorsFieldPBTtm                  = "pb_ttm"
	HKFinancialIndicatorsFieldReportDateSq           = "report_date_sq"
	HKFinancialIndicatorsFieldReportTypeSq           = "report_type_sq"
	HKFinancialIndicatorsFieldOperateIncomeSq        = "operate_income_sq"
	HKFinancialIndicatorsFieldDpsHkd                 = "dps_hkd"
	HKFinancialIndicatorsFieldOperateIncomeQoqSq     = "operate_income_qoq_sq"
	HKFinancialIndicatorsFieldNetProfitRatioSq       = "net_profit_ratio_sq"
	HKFinancialIndicatorsFieldHolderProfitSq         = "holder_profit_sq"
	HKFinancialIndicatorsFieldHolderProfitQoqSq      = "holder_profit_qoq_sq"
	HKFinancialIndicatorsFieldROEAvgSq               = "roe_avg_sq"
	HKFinancialIndicatorsFieldPETtmSq                = "pe_ttm_sq"
	HKFinancialIndicatorsFieldPBTtmSq                = "pb_ttm_sq"
	HKFinancialIndicatorsFieldROASq                  = "roa_sq"
	HKFinancialIndicatorsFieldStartDate              = "start_date"
	HKFinancialIndicatorsFieldFiscalYear             = "fiscal_year"
	HKFinancialIndicatorsFieldCurrency               = "currency"
	HKFinancialIndicatorsFieldIsCNYCode              = "is_cny_code"
	HKFinancialIndicatorsFieldDpsHkdLy               = "dps_hkd_ly"
	HKFinancialIndicatorsFieldOrgType                = "org_type"
	HKFinancialIndicatorsFieldPremiumIncome          = "premium_income"
	HKFinancialIndicatorsFieldPremiumIncomeYoy       = "premium_income_yoy"
	HKFinancialIndicatorsFieldNetInterestIncome      = "net_interest_income"
	HKFinancialIndicatorsFieldNetInterestIncomeYoy   = "net_interest_income_yoy"
	HKFinancialIndicatorsFieldFeeCommissionIncome    = "fee_commission_income"
	HKFinancialIndicatorsFieldFeeCommissionIncomeYoy = "fee_commission_income_yoy"
	HKFinancialIndicatorsFieldAccountsReceTdays      = "accounts_rece_tdays"
	HKFinancialIndicatorsFieldInventoryTdays         = "inventory_tdays"
	HKFinancialIndicatorsFieldCurrentAssetsTdays     = "current_assets_tdays"
	HKFinancialIndicatorsFieldTotalAssetsTdays       = "total_assets_tdays"
	HKFinancialIndicatorsFieldPremiumExpense         = "premium_expense"
	HKFinancialIndicatorsFieldLoanDeposit            = "loan_deposit"
	HKFinancialIndicatorsFieldLoanEquity             = "loan_equity"
	HKFinancialIndicatorsFieldLoanAssets             = "loan_assets"
	HKFinancialIndicatorsFieldDepositEquity          = "deposit_equity"
	HKFinancialIndicatorsFieldDepositAssets          = "deposit_assets"
	HKFinancialIndicatorsFieldEquityMultiplier       = "equity_multiplier"
	HKFinancialIndicatorsFieldEquityRatio            = "equity_ratio"
)

// Values accepted by the hk_fina_indicator API.
var (
	HkFinancialIndicatorsReportTypes = []HKFinancialIndicatorsReportType{HKFinancialIndicatorsReportTypeQ1, HKFinancialIndicatorsReportTypeQ2, HKFinancialIndicatorsReportTypeQ3, HKFinancialIndicatorsReportTypeQ4}
	HkFinancialIndicatorsFields      = []string{
		HKFinancialIndicatorsFieldTSCode,
		HKFinancialIndicatorsFieldName,
		HKFinancialIndicatorsFieldEndDate,
		HKFinancialIndicatorsFieldIndType,
		HKFinancialIndicatorsFieldReportType,
		HKFinancialIndicatorsFieldStdReportDate,
		HKFinancialIndicatorsFieldPerNetcashOperate,
		HKFinancialIndicatorsFieldPerOI,
		HKFinancialIndicatorsFieldBps,
		HKFinancialIndicatorsFieldBasicEPS,
		HKFinancialIndicatorsFieldDilutedEPS,
		HKFinancialIndicatorsFieldOperateIncome,
		HKFinancialIndicatorsFieldOperateIncomeYoy,
		HKFinancialIndicatorsFieldGrossProfit,
		HKFinancialIndicatorsFieldGrossProfitYoy,
		HKFinancialIndicatorsFieldHolderProfit,
		HKFinancialIndicatorsFieldHolderProfitYoy,
		HKFinancialIndicatorsFieldGrossProfitRatio,
		HKFinancialIndicatorsFieldEPSTtm,
		HKFinancialIndicatorsFieldOperateIncomeQoq,
		HKFinancialIndicatorsFieldNetProfitRatio,
		HKFinancialIndicatorsFieldROEAvg,
		HKFinancialIndicatorsFieldGrossProfitQoq,
		HKFinancialIndicatorsFieldROA,
		HKFinancialIndicatorsFieldHolderProfitQoq,
		HKFinancialIndicatorsFieldROEYearly,
		HKFinancialIndicatorsFieldROICYearly,
		HKFinancialIndicatorsFieldTotalAssets,
		HKFinancialIndicatorsFieldTotalLiabilities,
		HKFinancialIndicatorsFieldTaxEbt,
		HKFinancialIndicatorsFieldOcfSales,
		HKFinancialIndicatorsFieldTotalParentEquity,
		HKFinancialIndicatorsFieldDebtAssetRatio,
		HKFinancialIndicatorsFieldOperateProfit,
		HKFinancialIndicatorsFieldPretaxProfit,
		HKFinancialIndicatorsFieldNetcashOperate,
		HKFinancialIndicatorsFieldNetcashInvest,
		HKFinancialIndicatorsFieldNetcashFinance,
		HKFinancialIndicatorsFieldEndCash,
		HKFinancialIndicatorsFieldDiviRatio,
		HKFinancialIndicatorsFieldDividendRate,
		HKFinancialIndicatorsFieldCurrentRatio,
		HKFinancialIndicatorsFieldCommonAcs,
		HKFinancialIndicatorsFieldCurrentdebtDebt,
		HKFinancialIndicatorsFieldIssuedCommonShares,
		HKFinancialIndicatorsFieldHkCommonShares,
		HKFinancialIndicatorsFieldPerShares,
		HKFinancialIndicatorsFieldTotalMarketCap,
		HKFinancialIndicatorsFieldHkskMarketCap,
		HKFinancialIndicatorsFieldPETtm,
		HKFinancialIndicatorsFieldPBTtm,
		HKFinancialIndicatorsFieldReportDateSq,
		HKFinancialIndicatorsFieldReportTypeSq,
		HKFinancialIndicatorsFieldOperateIncomeSq,
		HKFinancialIndicatorsFieldDpsHkd,
		HKFinancialIndicatorsFieldOperateIncomeQoqSq,
		HKFinancialIndicatorsFieldNetProfitRatioSq,
		HKFinancialIndicatorsFieldHolderProfitSq,
		HKFinancialIndicatorsFieldHolderProfitQoqSq,
		HKFinancialIndicatorsFieldROEAvgSq,
		HKFinancialIndicatorsFieldPETtmSq,
		HKFinancialIndicatorsFieldPBTtmSq,
		HKFinancialIndicatorsFieldROASq,
		HKFinancialIndicatorsFieldStartDate,
		HKFinancialIndicatorsFieldFiscalYear,
		HKFinancialIndicatorsFieldCurrency,
		HKFinancialIndicatorsFieldIsCNYCode,
		HKFinancialIndicatorsFieldDpsHkdLy,
		HKFinancialIndicatorsFieldOrgType,
		HKFinancialIndicatorsFieldPremiumIncome,
		HKFinancialIndicatorsFieldPremiumIncomeYoy,
		HKFinancialIndicatorsFieldNetInterestIncome,
		HKFinancialIndicatorsFieldNetInterestIncomeYoy,
		HKFinancialIndicatorsFieldFeeCommissionIncome,
		HKFinancialIndicatorsFieldFeeCommissionIncomeYoy,
		HKFinancialIndicatorsFieldAccountsReceTdays,
		HKFinancialIndicatorsFieldInventoryTdays,
		HKFinancialIndicatorsFieldCurrentAssetsTdays,
		HKFinancialIndicatorsFieldTotalAssetsTdays,
		HKFinancialIndicatorsFieldPremiumExpense,
		HKFinancialIndicatorsFieldLoanDeposit,
		HKFinancialIndicatorsFieldLoanEquity,
		HKFinancialIndicatorsFieldLoanAssets,
		HKFinancialIndicatorsFieldDepositEquity,
		HKFinancialIndicatorsFieldDepositAssets,
		HKFinancialIndicatorsFieldEquityMultiplier,
		HKFinancialIndicatorsFieldEquityRatio,
	}
)

// HkFinancialIndicatorsAPIName is the name of the hk_fina_indicator API, it also keys the
// rate limit declared by the API in apiRateLimits.
const HkFinancialIndicatorsAPIName = "hk_fina_indicator"

// HKFinancialIndicatorsReportType is the type of the report period.
type HKFinancialIndicatorsReportType string

// Values accepted by HKFinancialIndicatorsReportType.
const (
	// HKFinancialIndicatorsReportTypeQ1 is the first quarter report.
	HKFinancialIndicatorsReportTypeQ1 HKFinancialIndicatorsReportType = "Q1"
	// HKFinancialIndicatorsReportTypeQ2 is the half year report.
	HKFinancialIndicatorsReportTypeQ2 HKFinancialIndicatorsReportType = "Q2"
	// HKFinancialIndicatorsReportTypeQ3 is the third quarter report.
	HKFinancialIndicatorsReportTypeQ3 HKFinancialIndicatorsReportType = "Q3"
	// HKFinancialIndicatorsReportTypeQ4 is the annual report.
	HKFinancialIndicatorsReportTypeQ4 HKFinancialIndicatorsReportType = "Q4"
)

// HKFinancialIndicatorsParams holds the input parameters of the
// hk_fina_indicator API. TSCode is required.
type HKFinancialIndicatorsParams struct {
	// TSCode is the TS code of the Hong Kong stock.
	TSCode string `json:"ts_code,omitempty"`
	// Period is the report period, formatted as YYYYMMDD.
	Period string `json:"period,omitempty"`
	// ReportType selects the type of the report period.
	ReportType HKFinancialIndicatorsReportType `json:"report_type,omitempty"`
	// StartDate is the first report period of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last report period of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *HKFinancialIndicatorsParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("hk_fina_indicator: ts_code is required")
	}
	if err := validateDate(HkFinancialIndicatorsAPIName, "period", p.Period); err != nil {
		return err
	}
	if p.ReportType != "" && !slices.Contains(HkFinancialIndicatorsReportTypes, p.ReportType) {
		return fmt.Errorf("hk_fina_indicator: invalid report_type %q", p.ReportType)
	}
	if err := validateDate(HkFinancialIndicatorsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(HkFinancialIndicatorsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(HkFinancialIndicatorsFields, field) {
			return fmt.Errorf("hk_fina_indicator: unknown field %q", field)
		}
	}

	return nil
}

// HKFinancialIndicatorsItem is one row of the hk_fina_indicator response.
type HKFinancialIndicatorsItem struct {
	TSCode                 string  `json:"ts_code"`
	Name                   string  `json:"name"`
	EndDate                string  `json:"end_date"`
	IndType                string  `json:"ind_type"`
	ReportType             string  `json:"report_type"`
	StdReportDate          string  `json:"std_report_date"`
	PerNetcashOperate      float64 `json:"per_netcash_operate"`
	PerOI                  float64 `json:"per_oi"`
	Bps                    float64 `json:"bps"`
	BasicEPS               float64 `json:"basic_eps"`
	DilutedEPS             float64 `json:"diluted_eps"`
	OperateIncome          float64 `json:"operate_income"`
	OperateIncomeYoy       float64 `json:"operate_income_yoy"`
	GrossProfit            float64 `json:"gross_profit"`
	GrossProfitYoy         float64 `json:"gross_profit_yoy"`
	HolderProfit           float64 `json:"holder_profit"`
	HolderProfitYoy        float64 `json:"holder_profit_yoy"`
	GrossProfitRatio       float64 `json:"gross_profit_ratio"`
	EPSTtm                 float64 `json:"eps_ttm"`
	OperateIncomeQoq       float64 `json:"operate_income_qoq"`
	NetProfitRatio         float64 `json:"net_profit_ratio"`
	ROEAvg                 float64 `json:"roe_avg"`
	GrossProfitQoq         float64 `json:"gross_profit_qoq"`
	ROA                    float64 `json:"roa"`
	HolderProfitQoq        float64 `json:"holder_profit_qoq"`
	ROEYearly              float64 `json:"roe_yearly"`
	ROICYearly             float64 `json:"roic_yearly"`
	TotalAssets            float64 `json:"total_assets"`
	TotalLiabilities       float64 `json:"total_liabilities"`
	TaxEbt                 float64 `json:"tax_ebt"`
	OcfSales               float64 `json:"ocf_sales"`
	TotalParentEquity      float64 `json:"total_parent_equity"`
	DebtAssetRatio         float64 `json:"debt_asset_ratio"`
	OperateProfit          float64 `json:"operate_profit"`
	PretaxProfit           float64 `json:"pretax_profit"`
	NetcashOperate         float64 `json:"netcash_operate"`
	NetcashInvest          float64 `json:"netcash_invest"`
	NetcashFinance         float64 `json:"netcash_finance"`
	EndCash                float64 `json:"end_cash"`
	DiviRatio              float64 `json:"divi_ratio"`
	DividendRate           float64 `json:"dividend_rate"`
	CurrentRatio           float64 `json:"current_ratio"`
	CommonAcs              float64 `json:"common_acs"`
	CurrentdebtDebt        float64 `json:"currentdebt_debt"`
	IssuedCommonShares     float64 `json:"issued_common_shares"`
	HkCommonShares         float64 `json:"hk_common_shares"`
	PerShares              float64 `json:"per_shares"`
	TotalMarketCap         float64 `json:"total_market_cap"`
	HkskMarketCap          float64 `json:"hksk_market_cap"`
	PETtm                  float64 `json:"pe_ttm"`
	PBTtm                  float64 `json:"pb_ttm"`
	ReportDateSq           string  `json:"report_date_sq"`
	ReportTypeSq           string  `json:"report_type_sq"`
	OperateIncomeSq        float64 `json:"operate_income_sq"`
	DpsHkd                 float64 `json:"dps_hkd"`
	OperateIncomeQoqSq     float64 `json:"operate_income_qoq_sq"`
	NetProfitRatioSq       float64 `json:"net_profit_ratio_sq"`
	HolderProfitSq         float64 `json:"holder_profit_sq"`
	HolderProfitQoqSq      float64 `json:"holder_profit_qoq_sq"`
	ROEAvgSq               float64 `json:"roe_avg_sq"`
	PETtmSq                float64 `json:"pe_ttm_sq"`
	PBTtmSq                float64 `json:"pb_ttm_sq"`
	ROASq                  float64 `json:"roa_sq"`
	StartDate              string  `json:"start_date"`
	FiscalYear             string  `json:"fiscal_year"`
	Currency               string  `json:"currency"`
	IsCNYCode              float64 `json:"is_cny_code"`
	DpsHkdLy               float64 `json:"dps_hkd_ly"`
	OrgType                string  `json:"org_type"`
	PremiumIncome          float64 `json:"premium_income"`
	PremiumIncomeYoy       float64 `json:"premium_income_yoy"`
	NetInterestIncome      float64 `json:"net_interest_income"`
	NetInterestIncomeYoy   float64 `json:"net_interest_income_yoy"`
	FeeCommissionIncome    float64 `json:"fee_commission_income"`
	FeeCommissionIncomeYoy float64 `json:"fee_commission_income_yoy"`
	AccountsReceTdays      float64 `json:"accounts_rece_tdays"`
	InventoryTdays         float64 `json:"inventory_tdays"`
	CurrentAssetsTdays     float64 `json:"current_assets_tdays"`
	TotalAssetsTdays       float64 `json:"total_assets_tdays"`
	PremiumExpense         float64 `json:"premium_expense"`
	LoanDeposit            float64 `json:"loan_deposit"`
	LoanEquity             float64 `json:"loan_equity"`
	LoanAssets             float64 `json:"loan_assets"`
	DepositEquity          float64 `json:"deposit_equity"`
	DepositAssets          float64 `json:"deposit_assets"`
	EquityMultiplier       float64 `json:"equity_multiplier"`
	EquityRatio            float64 `json:"equity_ratio"`
}

// HKFinancialIndicatorsList is a list of hk_fina_indicator rows.
type HKFinancialIndicatorsList []*HKFinancialIndicatorsItem

// HKFinancialIndicators returns the financial indicators of a Hong Kong
// stock.
//
// API: hk_fina_indicator, see https://tushare.pro/document/2?doc_id=388.
// The API requires a separately granted permission and returns at most 200
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The documentation types start_date and fiscal_year as floats, they are
// decoded as strings because they are dates.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HKFinancialIndicators(ctx context.Context, params *HKFinancialIndicatorsParams, opts ...*RequestOption) (HKFinancialIndicatorsList, error) {
	if params == nil {
		params = &HKFinancialIndicatorsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: HkFinancialIndicatorsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(HKFinancialIndicatorsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
