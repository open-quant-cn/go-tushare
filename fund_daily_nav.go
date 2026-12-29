package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_nav response.
const (
	FundDailyNAVFieldTSCode        = "ts_code"
	FundDailyNAVFieldAnnDate       = "ann_date"
	FundDailyNAVFieldNavDate       = "nav_date"
	FundDailyNAVFieldUnitNav       = "unit_nav"
	FundDailyNAVFieldAccumNav      = "accum_nav"
	FundDailyNAVFieldAccumDiv      = "accum_div"
	FundDailyNAVFieldNetAsset      = "net_asset"
	FundDailyNAVFieldTotalNetasset = "total_netasset"
	FundDailyNAVFieldAdjNav        = "adj_nav"
)

// Values accepted by the fund_nav API.
var fundDailyNAVFields = []string{
	FundDailyNAVFieldTSCode,
	FundDailyNAVFieldAnnDate,
	FundDailyNAVFieldNavDate,
	FundDailyNAVFieldUnitNav,
	FundDailyNAVFieldAccumNav,
	FundDailyNAVFieldAccumDiv,
	FundDailyNAVFieldNetAsset,
	FundDailyNAVFieldTotalNetasset,
	FundDailyNAVFieldAdjNav,
}

// fundDailyNAVAPIName is the name of the fund_nav API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundDailyNAVAPIName = "fund_nav"

// FundDailyNAVMarket is the market a fund is traded on.
type FundDailyNAVMarket string

// Values accepted by FundDailyNAVMarket.
const (
	FundDailyNAVMarketExchange FundDailyNAVMarket = "E"
	FundDailyNAVMarketOTC      FundDailyNAVMarket = "O"
)

// fundDailyNAVMarkets are the markets accepted by the fund_nav API.
var fundDailyNAVMarkets = []FundDailyNAVMarket{
	FundDailyNAVMarketExchange,
	FundDailyNAVMarketOTC,
}

// FundDailyNAVParams holds the input parameters of the fund_nav API.
// Either TSCode or NavDate is required, every other parameter is optional.
type FundDailyNAVParams struct {
	// TSCode is the TS fund code, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// NavDate is the day of the net asset value, formatted as YYYYMMDD.
	NavDate string `json:"nav_date,omitempty"`
	// Market selects the market of the funds.
	Market FundDailyNAVMarket `json:"market,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundDailyNAVParams) validate() error {
	if p.TSCode == "" && p.NavDate == "" {
		return fmt.Errorf("fund_nav: ts_code or nav_date is required")
	}
	if err := validateDate(fundDailyNAVAPIName, "nav_date", p.NavDate); err != nil {
		return err
	}
	if p.Market != "" && !slices.Contains(fundDailyNAVMarkets, p.Market) {
		return fmt.Errorf("fund_nav: invalid market %q", p.Market)
	}
	if err := validateDate(fundDailyNAVAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(fundDailyNAVAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundDailyNAVFields, field) {
			return fmt.Errorf("fund_nav: unknown field %q", field)
		}
	}

	return nil
}

// FundDailyNAVItem is one row of the fund_nav response.
type FundDailyNAVItem struct {
	TSCode        string  `json:"ts_code"`
	AnnDate       string  `json:"ann_date"`
	NavDate       string  `json:"nav_date"`
	UnitNav       float64 `json:"unit_nav"`
	AccumNav      float64 `json:"accum_nav"`
	AccumDiv      float64 `json:"accum_div"`
	NetAsset      float64 `json:"net_asset"`
	TotalNetasset float64 `json:"total_netasset"`
	AdjNav        float64 `json:"adj_nav"`
}

// FundDailyNAVList is a list of fund_nav rows.
type FundDailyNAVList []*FundDailyNAVItem

// DailyNAV returns the net asset values of the public funds, the data of a
// trading day is updated at 20:30.
//
// API: fund_nav, see https://tushare.pro/document/2?doc_id=119.
// The API requires 2000 points and requires either ts_code or nav_date. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) DailyNAV(ctx context.Context, params *FundDailyNAVParams, opts ...*RequestOption) (FundDailyNAVList, error) {
	if params == nil {
		params = &FundDailyNAVParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fundDailyNAVAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundDailyNAVList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
