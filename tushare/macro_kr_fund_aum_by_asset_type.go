package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_aum_type_kofia response.
const (
	KRFundAUMByAssetTypeFieldTradeDate        = "trade_date"
	KRFundAUMByAssetTypeFieldEquity           = "equity"
	KRFundAUMByAssetTypeFieldHybridEquity     = "hybrid_equity"
	KRFundAUMByAssetTypeFieldHybridBond       = "hybrid_bond"
	KRFundAUMByAssetTypeFieldBond             = "bond"
	KRFundAUMByAssetTypeFieldFundOfFunds      = "fund_of_funds"
	KRFundAUMByAssetTypeFieldShortTermFinance = "short_term_finance"
	KRFundAUMByAssetTypeFieldDerivatives      = "derivatives"
	KRFundAUMByAssetTypeFieldRealEstate       = "real_estate"
	KRFundAUMByAssetTypeFieldSpecialAsset     = "special_asset"
	KRFundAUMByAssetTypeFieldHybridAsset      = "hybrid_asset"
	KRFundAUMByAssetTypeFieldTotal            = "total"
)

// Values accepted by the fund_aum_type_kofia API.
var KrFundAUMByAssetTypeFields = []string{
	KRFundAUMByAssetTypeFieldTradeDate,
	KRFundAUMByAssetTypeFieldEquity,
	KRFundAUMByAssetTypeFieldHybridEquity,
	KRFundAUMByAssetTypeFieldHybridBond,
	KRFundAUMByAssetTypeFieldBond,
	KRFundAUMByAssetTypeFieldFundOfFunds,
	KRFundAUMByAssetTypeFieldShortTermFinance,
	KRFundAUMByAssetTypeFieldDerivatives,
	KRFundAUMByAssetTypeFieldRealEstate,
	KRFundAUMByAssetTypeFieldSpecialAsset,
	KRFundAUMByAssetTypeFieldHybridAsset,
	KRFundAUMByAssetTypeFieldTotal,
}

// KrFundAUMByAssetTypeAPIName is the name of the fund_aum_type_kofia API, it also keys the
// rate limit declared by the API in apiRateLimits.
const KrFundAUMByAssetTypeAPIName = "fund_aum_type_kofia"

// KRFundAUMByAssetTypeParams holds the input parameters of the fund_aum_type_kofia API.
// Every parameter is optional.
type KRFundAUMByAssetTypeParams struct {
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
func (p *KRFundAUMByAssetTypeParams) validate() error {
	if err := validateDate(KrFundAUMByAssetTypeAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(KrFundAUMByAssetTypeAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(KrFundAUMByAssetTypeAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(KrFundAUMByAssetTypeFields, field) {
			return fmt.Errorf("fund_aum_type_kofia: unknown field %q", field)
		}
	}

	return nil
}

// KRFundAUMByAssetTypeItem is one row of the fund_aum_type_kofia response.
type KRFundAUMByAssetTypeItem struct {
	TradeDate        string  `json:"trade_date"`
	Equity           float64 `json:"equity"`
	HybridEquity     float64 `json:"hybrid_equity"`
	HybridBond       float64 `json:"hybrid_bond"`
	Bond             float64 `json:"bond"`
	FundOfFunds      float64 `json:"fund_of_funds"`
	ShortTermFinance float64 `json:"short_term_finance"`
	Derivatives      float64 `json:"derivatives"`
	RealEstate       float64 `json:"real_estate"`
	SpecialAsset     float64 `json:"special_asset"`
	HybridAsset      float64 `json:"hybrid_asset"`
	Total            float64 `json:"total"`
}

// KRFundAUMByAssetTypeList is a list of fund_aum_type_kofia rows.
type KRFundAUMByAssetTypeList []*KRFundAUMByAssetTypeItem

// KRFundAUMByAssetType returns the assets under management of the Korean funds
// split by the type of the invested assets.
//
// API: fund_aum_type_kofia, see https://tushare.pro/document/2?doc_id=512.
// The API requires 5000 points and returns at most 300 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) KRFundAUMByAssetType(ctx context.Context, params *KRFundAUMByAssetTypeParams, opts ...*RequestOption) (KRFundAUMByAssetTypeList, error) {
	if params == nil {
		params = &KRFundAUMByAssetTypeParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: KrFundAUMByAssetTypeAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(KRFundAUMByAssetTypeList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
