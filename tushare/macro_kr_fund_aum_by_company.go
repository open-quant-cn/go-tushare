package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_aum_amc_kofia response.
const (
	KRFundAUMByCompanyFieldTradeDate              = "trade_date"
	KRFundAUMByCompanyFieldValueType              = "value_type"
	KRFundAUMByCompanyFieldInvestmentRegion       = "investment_region"
	KRFundAUMByCompanyFieldCisType                = "cis_type"
	KRFundAUMByCompanyFieldPublicPrivate          = "public_private"
	KRFundAUMByCompanyFieldCompanyName            = "company_name"
	KRFundAUMByCompanyFieldSecuritiesEquity       = "securities_equity"
	KRFundAUMByCompanyFieldSecuritiesHybridEquity = "securities_hybrid_equity"
	KRFundAUMByCompanyFieldSecuritiesHybridBond   = "securities_hybrid_bond"
	KRFundAUMByCompanyFieldSecuritiesBond         = "securities_bond"
	KRFundAUMByCompanyFieldSecuritiesFundOfFunds  = "securities_fund_of_funds"
	KRFundAUMByCompanyFieldShortTermFinance       = "short_term_finance"
	KRFundAUMByCompanyFieldDerivatives            = "derivatives"
	KRFundAUMByCompanyFieldRealEstate             = "real_estate"
	KRFundAUMByCompanyFieldSpecialAsset           = "special_asset"
	KRFundAUMByCompanyFieldHybridAsset            = "hybrid_asset"
	KRFundAUMByCompanyFieldPef                    = "pef"
	KRFundAUMByCompanyFieldOtherDiscretionary     = "other_discretionary"
	KRFundAUMByCompanyFieldTotal                  = "total"
	KRFundAUMByCompanyFieldUnderFiduciaryMgmt     = "under_fiduciary_mgmt"
	KRFundAUMByCompanyFieldChangePrevDay          = "change_prev_day"
	KRFundAUMByCompanyFieldChangePrevYear         = "change_prev_year"
)

// Values accepted by the fund_aum_amc_kofia API.
var KrFundAUMByCompanyFields = []string{
	KRFundAUMByCompanyFieldTradeDate,
	KRFundAUMByCompanyFieldValueType,
	KRFundAUMByCompanyFieldInvestmentRegion,
	KRFundAUMByCompanyFieldCisType,
	KRFundAUMByCompanyFieldPublicPrivate,
	KRFundAUMByCompanyFieldCompanyName,
	KRFundAUMByCompanyFieldSecuritiesEquity,
	KRFundAUMByCompanyFieldSecuritiesHybridEquity,
	KRFundAUMByCompanyFieldSecuritiesHybridBond,
	KRFundAUMByCompanyFieldSecuritiesBond,
	KRFundAUMByCompanyFieldSecuritiesFundOfFunds,
	KRFundAUMByCompanyFieldShortTermFinance,
	KRFundAUMByCompanyFieldDerivatives,
	KRFundAUMByCompanyFieldRealEstate,
	KRFundAUMByCompanyFieldSpecialAsset,
	KRFundAUMByCompanyFieldHybridAsset,
	KRFundAUMByCompanyFieldPef,
	KRFundAUMByCompanyFieldOtherDiscretionary,
	KRFundAUMByCompanyFieldTotal,
	KRFundAUMByCompanyFieldUnderFiduciaryMgmt,
	KRFundAUMByCompanyFieldChangePrevDay,
	KRFundAUMByCompanyFieldChangePrevYear,
}

// KrFundAUMByCompanyAPIName is the name of the fund_aum_amc_kofia API, it also keys the
// rate limit declared by the API in apiRateLimits.
const KrFundAUMByCompanyAPIName = "fund_aum_amc_kofia"

// KRFundAUMByCompanyParams holds the input parameters of the fund_aum_amc_kofia API.
// Every parameter is optional.
type KRFundAUMByCompanyParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *KRFundAUMByCompanyParams) validate() error {
	if err := validateDate(KrFundAUMByCompanyAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(KrFundAUMByCompanyAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(KrFundAUMByCompanyAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(KrFundAUMByCompanyFields, field) {
			return fmt.Errorf("fund_aum_amc_kofia: unknown field %q", field)
		}
	}

	return nil
}

// KRFundAUMByCompanyItem is one row of the fund_aum_amc_kofia response.
type KRFundAUMByCompanyItem struct {
	TradeDate              string  `json:"trade_date"`
	ValueType              string  `json:"value_type"`
	InvestmentRegion       string  `json:"investment_region"`
	CisType                string  `json:"cis_type"`
	PublicPrivate          string  `json:"public_private"`
	CompanyName            string  `json:"company_name"`
	SecuritiesEquity       float64 `json:"securities_equity"`
	SecuritiesHybridEquity float64 `json:"securities_hybrid_equity"`
	SecuritiesHybridBond   float64 `json:"securities_hybrid_bond"`
	SecuritiesBond         float64 `json:"securities_bond"`
	SecuritiesFundOfFunds  float64 `json:"securities_fund_of_funds"`
	ShortTermFinance       float64 `json:"short_term_finance"`
	Derivatives            float64 `json:"derivatives"`
	RealEstate             float64 `json:"real_estate"`
	SpecialAsset           float64 `json:"special_asset"`
	HybridAsset            float64 `json:"hybrid_asset"`
	Pef                    float64 `json:"pef"`
	OtherDiscretionary     float64 `json:"other_discretionary"`
	Total                  float64 `json:"total"`
	UnderFiduciaryMgmt     float64 `json:"under_fiduciary_mgmt"`
	ChangePrevDay          float64 `json:"change_prev_day"`
	ChangePrevYear         float64 `json:"change_prev_year"`
}

// KRFundAUMByCompanyList is a list of fund_aum_amc_kofia rows.
type KRFundAUMByCompanyList []*KRFundAUMByCompanyItem

// KRFundAUMByCompany returns the assets under management of the Korean asset
// management companies.
//
// API: fund_aum_amc_kofia, see https://tushare.pro/document/2?doc_id=511.
// The API requires 5000 points and returns at most 9000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) KRFundAUMByCompany(ctx context.Context, params *KRFundAUMByCompanyParams, opts ...*RequestOption) (KRFundAUMByCompanyList, error) {
	if params == nil {
		params = &KRFundAUMByCompanyParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: KrFundAUMByCompanyAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(KRFundAUMByCompanyList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
