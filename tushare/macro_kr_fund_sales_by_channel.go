package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_sales_kofia response.
const (
	KRFundSalesByChannelFieldTradeDate        = "trade_date"
	KRFundSalesByChannelFieldValueType        = "value_type"
	KRFundSalesByChannelFieldInvestmentRegion = "investment_region"
	KRFundSalesByChannelFieldCisType          = "cis_type"
	KRFundSalesByChannelFieldPublicPrivate    = "public_private"
	KRFundSalesByChannelFieldFundType         = "fund_type"
	KRFundSalesByChannelFieldSecuritiesData   = "securities_data"
	KRFundSalesByChannelFieldSecuritiesRatio  = "securities_ratio"
	KRFundSalesByChannelFieldBankData         = "bank_data"
	KRFundSalesByChannelFieldBankRatio        = "bank_ratio"
	KRFundSalesByChannelFieldInsuranceData    = "insurance_data"
	KRFundSalesByChannelFieldInsuranceRatio   = "insurance_ratio"
	KRFundSalesByChannelFieldOthersData       = "others_data"
	KRFundSalesByChannelFieldOthersRatio      = "others_ratio"
	KRFundSalesByChannelFieldTotal            = "total"
)

// Values accepted by the fund_sales_kofia API.
var KrFundSalesByChannelFields = []string{
	KRFundSalesByChannelFieldTradeDate,
	KRFundSalesByChannelFieldValueType,
	KRFundSalesByChannelFieldInvestmentRegion,
	KRFundSalesByChannelFieldCisType,
	KRFundSalesByChannelFieldPublicPrivate,
	KRFundSalesByChannelFieldFundType,
	KRFundSalesByChannelFieldSecuritiesData,
	KRFundSalesByChannelFieldSecuritiesRatio,
	KRFundSalesByChannelFieldBankData,
	KRFundSalesByChannelFieldBankRatio,
	KRFundSalesByChannelFieldInsuranceData,
	KRFundSalesByChannelFieldInsuranceRatio,
	KRFundSalesByChannelFieldOthersData,
	KRFundSalesByChannelFieldOthersRatio,
	KRFundSalesByChannelFieldTotal,
}

// KrFundSalesByChannelAPIName is the name of the fund_sales_kofia API, it also keys the
// rate limit declared by the API in apiRateLimits.
const KrFundSalesByChannelAPIName = "fund_sales_kofia"

// KRFundSalesByChannelParams holds the input parameters of the fund_sales_kofia API.
// Every parameter is optional.
type KRFundSalesByChannelParams struct {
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
func (p *KRFundSalesByChannelParams) validate() error {
	if err := validateDate(KrFundSalesByChannelAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(KrFundSalesByChannelAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(KrFundSalesByChannelAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(KrFundSalesByChannelFields, field) {
			return fmt.Errorf("fund_sales_kofia: unknown field %q", field)
		}
	}

	return nil
}

// KRFundSalesByChannelItem is one row of the fund_sales_kofia response.
type KRFundSalesByChannelItem struct {
	TradeDate        string  `json:"trade_date"`
	ValueType        string  `json:"value_type"`
	InvestmentRegion string  `json:"investment_region"`
	CisType          string  `json:"cis_type"`
	PublicPrivate    string  `json:"public_private"`
	FundType         string  `json:"fund_type"`
	SecuritiesData   float64 `json:"securities_data"`
	SecuritiesRatio  float64 `json:"securities_ratio"`
	BankData         float64 `json:"bank_data"`
	BankRatio        float64 `json:"bank_ratio"`
	InsuranceData    float64 `json:"insurance_data"`
	InsuranceRatio   float64 `json:"insurance_ratio"`
	OthersData       float64 `json:"others_data"`
	OthersRatio      float64 `json:"others_ratio"`
	Total            float64 `json:"total"`
}

// KRFundSalesByChannelList is a list of fund_sales_kofia rows.
type KRFundSalesByChannelList []*KRFundSalesByChannelItem

// KRFundSalesByChannel returns the sales balance and the number of accounts of
// the Korean funds split by the distribution channel.
//
// API: fund_sales_kofia, see https://tushare.pro/document/2?doc_id=515.
// The API requires 5000 points and returns at most 300 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) KRFundSalesByChannel(ctx context.Context, params *KRFundSalesByChannelParams, opts ...*RequestOption) (KRFundSalesByChannelList, error) {
	if params == nil {
		params = &KRFundSalesByChannelParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: KrFundSalesByChannelAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(KRFundSalesByChannelList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
