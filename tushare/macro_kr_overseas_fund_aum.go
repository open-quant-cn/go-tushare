package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_overseas_kofia response.
const (
	KROverseasFundAUMFieldTradeDate         = "trade_date"
	KROverseasFundAUMFieldCisType           = "cis_type"
	KROverseasFundAUMFieldPublicPrivate     = "public_private"
	KROverseasFundAUMFieldFundType          = "fund_type"
	KROverseasFundAUMFieldOverseasFundCount = "overseas_fund_count"
	KROverseasFundAUMFieldOverseasAum       = "overseas_aum"
	KROverseasFundAUMFieldOverseasNav       = "overseas_nav"
	KROverseasFundAUMFieldMixedFundCount    = "mixed_fund_count"
	KROverseasFundAUMFieldMixedAum          = "mixed_aum"
	KROverseasFundAUMFieldMixedNav          = "mixed_nav"
)

// Values accepted by the fund_overseas_kofia API.
var krOverseasFundAUMFields = []string{
	KROverseasFundAUMFieldTradeDate,
	KROverseasFundAUMFieldCisType,
	KROverseasFundAUMFieldPublicPrivate,
	KROverseasFundAUMFieldFundType,
	KROverseasFundAUMFieldOverseasFundCount,
	KROverseasFundAUMFieldOverseasAum,
	KROverseasFundAUMFieldOverseasNav,
	KROverseasFundAUMFieldMixedFundCount,
	KROverseasFundAUMFieldMixedAum,
	KROverseasFundAUMFieldMixedNav,
}

// krOverseasFundAUMAPIName is the name of the fund_overseas_kofia API, it also keys the
// rate limit declared by the API in apiRateLimits.
const krOverseasFundAUMAPIName = "fund_overseas_kofia"

// KROverseasFundAUMParams holds the input parameters of the fund_overseas_kofia API.
// Every parameter is optional.
type KROverseasFundAUMParams struct {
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
func (p *KROverseasFundAUMParams) validate() error {
	if err := validateDate(krOverseasFundAUMAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(krOverseasFundAUMAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(krOverseasFundAUMAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(krOverseasFundAUMFields, field) {
			return fmt.Errorf("fund_overseas_kofia: unknown field %q", field)
		}
	}

	return nil
}

// KROverseasFundAUMItem is one row of the fund_overseas_kofia response.
type KROverseasFundAUMItem struct {
	TradeDate         string  `json:"trade_date"`
	CisType           string  `json:"cis_type"`
	PublicPrivate     string  `json:"public_private"`
	FundType          string  `json:"fund_type"`
	OverseasFundCount float64 `json:"overseas_fund_count"`
	OverseasAum       float64 `json:"overseas_aum"`
	OverseasNav       float64 `json:"overseas_nav"`
	MixedFundCount    float64 `json:"mixed_fund_count"`
	MixedAum          float64 `json:"mixed_aum"`
	MixedNav          float64 `json:"mixed_nav"`
}

// KROverseasFundAUMList is a list of fund_overseas_kofia rows.
type KROverseasFundAUMList []*KROverseasFundAUMItem

// KROverseasFundAUM returns the size of the Korean funds that invest overseas.
//
// API: fund_overseas_kofia, see https://tushare.pro/document/2?doc_id=516.
// The API requires 5000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) KROverseasFundAUM(ctx context.Context, params *KROverseasFundAUMParams, opts ...*RequestOption) (KROverseasFundAUMList, error) {
	if params == nil {
		params = &KROverseasFundAUMParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: krOverseasFundAUMAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(KROverseasFundAUMList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
