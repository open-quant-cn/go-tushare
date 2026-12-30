package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_mmf_kofia response.
const (
	KRMoneyMarketFundAUMFieldTradeDate           = "trade_date"
	KRMoneyMarketFundAUMFieldValueType           = "value_type"
	KRMoneyMarketFundAUMFieldAssetManagementFirm = "asset_management_firm"
	KRMoneyMarketFundAUMFieldMmfTotal            = "mmf_total"
	KRMoneyMarketFundAUMFieldMmfIndividual       = "mmf_individual"
	KRMoneyMarketFundAUMFieldMmfCorporate        = "mmf_corporate"
	KRMoneyMarketFundAUMFieldMmfUnderFormerLaw   = "mmf_under_former_law"
	KRMoneyMarketFundAUMFieldChangePrevDay       = "change_prev_day"
	KRMoneyMarketFundAUMFieldChangePrevMonth     = "change_prev_month"
)

// Values accepted by the fund_mmf_kofia API.
var KrMoneyMarketFundAUMFields = []string{
	KRMoneyMarketFundAUMFieldTradeDate,
	KRMoneyMarketFundAUMFieldValueType,
	KRMoneyMarketFundAUMFieldAssetManagementFirm,
	KRMoneyMarketFundAUMFieldMmfTotal,
	KRMoneyMarketFundAUMFieldMmfIndividual,
	KRMoneyMarketFundAUMFieldMmfCorporate,
	KRMoneyMarketFundAUMFieldMmfUnderFormerLaw,
	KRMoneyMarketFundAUMFieldChangePrevDay,
	KRMoneyMarketFundAUMFieldChangePrevMonth,
}

// KrMoneyMarketFundAUMAPIName is the name of the fund_mmf_kofia API, it also keys the
// rate limit declared by the API in apiRateLimits.
const KrMoneyMarketFundAUMAPIName = "fund_mmf_kofia"

// KRMoneyMarketFundAUMParams holds the input parameters of the fund_mmf_kofia API.
// Every parameter is optional.
type KRMoneyMarketFundAUMParams struct {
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
func (p *KRMoneyMarketFundAUMParams) validate() error {
	if err := validateDate(KrMoneyMarketFundAUMAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(KrMoneyMarketFundAUMAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(KrMoneyMarketFundAUMAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(KrMoneyMarketFundAUMFields, field) {
			return fmt.Errorf("fund_mmf_kofia: unknown field %q", field)
		}
	}

	return nil
}

// KRMoneyMarketFundAUMItem is one row of the fund_mmf_kofia response.
type KRMoneyMarketFundAUMItem struct {
	TradeDate           string  `json:"trade_date"`
	ValueType           string  `json:"value_type"`
	AssetManagementFirm string  `json:"asset_management_firm"`
	MmfTotal            float64 `json:"mmf_total"`
	MmfIndividual       float64 `json:"mmf_individual"`
	MmfCorporate        float64 `json:"mmf_corporate"`
	MmfUnderFormerLaw   float64 `json:"mmf_under_former_law"`
	ChangePrevDay       float64 `json:"change_prev_day"`
	ChangePrevMonth     float64 `json:"change_prev_month"`
}

// KRMoneyMarketFundAUMList is a list of fund_mmf_kofia rows.
type KRMoneyMarketFundAUMList []*KRMoneyMarketFundAUMItem

// KRMoneyMarketFundAUM returns the assets under management of the Korean money
// market funds.
//
// API: fund_mmf_kofia, see https://tushare.pro/document/2?doc_id=514.
// The API requires 5000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) KRMoneyMarketFundAUM(ctx context.Context, params *KRMoneyMarketFundAUMParams, opts ...*RequestOption) (KRMoneyMarketFundAUMList, error) {
	if params == nil {
		params = &KRMoneyMarketFundAUMParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: KrMoneyMarketFundAUMAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(KRMoneyMarketFundAUMList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
