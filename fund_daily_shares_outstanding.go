package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_share response.
const (
	FundDailySharesOutstandingFieldTSCode    = "ts_code"
	FundDailySharesOutstandingFieldTradeDate = "trade_date"
	FundDailySharesOutstandingFieldFdShare   = "fd_share"
)

// Values accepted by the fund_share API.
var fundDailySharesOutstandingFields = []string{
	FundDailySharesOutstandingFieldTSCode,
	FundDailySharesOutstandingFieldTradeDate,
	FundDailySharesOutstandingFieldFdShare,
}

// fundDailySharesOutstandingAPIName is the name of the fund_share API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundDailySharesOutstandingAPIName = "fund_share"

// FundDailySharesOutstandingMarket is the market a fund is traded on.
type FundDailySharesOutstandingMarket string

// Values accepted by FundDailySharesOutstandingMarket.
const (
	FundDailySharesOutstandingMarketSH  FundDailySharesOutstandingMarket = "SH"
	FundDailySharesOutstandingMarketSZ  FundDailySharesOutstandingMarket = "SZ"
	FundDailySharesOutstandingMarketOTC FundDailySharesOutstandingMarket = "O"
)

// fundDailySharesOutstandingMarkets are the markets accepted by the fund_share API.
var fundDailySharesOutstandingMarkets = []FundDailySharesOutstandingMarket{
	FundDailySharesOutstandingMarketSH,
	FundDailySharesOutstandingMarketSZ,
	FundDailySharesOutstandingMarketOTC,
}

// FundDailySharesOutstandingParams holds the input parameters of the fund_share API.
// Every parameter is optional.
type FundDailySharesOutstandingParams struct {
	// TSCode is the TS fund code, several codes separated by commas are accepted, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the day the shares changed, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Market selects the market of the funds.
	Market FundDailySharesOutstandingMarket `json:"market,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundDailySharesOutstandingParams) validate() error {
	if err := validateDate(fundDailySharesOutstandingAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(fundDailySharesOutstandingAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(fundDailySharesOutstandingAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.Market != "" && !slices.Contains(fundDailySharesOutstandingMarkets, p.Market) {
		return fmt.Errorf("fund_share: invalid market %q", p.Market)
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundDailySharesOutstandingFields, field) {
			return fmt.Errorf("fund_share: unknown field %q", field)
		}
	}

	return nil
}

// FundDailySharesOutstandingItem is one row of the fund_share response.
type FundDailySharesOutstandingItem struct {
	TSCode    string  `json:"ts_code"`
	TradeDate string  `json:"trade_date"`
	FdShare   float64 `json:"fd_share"`
}

// FundDailySharesOutstandingList is a list of fund_share rows.
type FundDailySharesOutstandingList []*FundDailySharesOutstandingItem

// DailySharesOutstanding returns the shares outstanding of the funds of
// Shanghai and Shenzhen.
//
// API: fund_share, see https://tushare.pro/document/2?doc_id=207.
// The API requires 2000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) DailySharesOutstanding(ctx context.Context, params *FundDailySharesOutstandingParams, opts ...*RequestOption) (FundDailySharesOutstandingList, error) {
	if params == nil {
		params = &FundDailySharesOutstandingParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fundDailySharesOutstandingAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundDailySharesOutstandingList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
