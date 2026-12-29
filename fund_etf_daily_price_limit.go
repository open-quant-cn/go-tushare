package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the etf_limit response.
const (
	FundETFDailyPriceLimitFieldTradeDate = "trade_date"
	FundETFDailyPriceLimitFieldTSCode    = "ts_code"
	FundETFDailyPriceLimitFieldPreClose  = "pre_close"
	FundETFDailyPriceLimitFieldUpLimit   = "up_limit"
	FundETFDailyPriceLimitFieldDownLimit = "down_limit"
	FundETFDailyPriceLimitFieldAssetType = "asset_type"
	FundETFDailyPriceLimitFieldExchange  = "exchange"
)

// Values accepted by the etf_limit API.
var fundETFDailyPriceLimitFields = []string{
	FundETFDailyPriceLimitFieldTradeDate,
	FundETFDailyPriceLimitFieldTSCode,
	FundETFDailyPriceLimitFieldPreClose,
	FundETFDailyPriceLimitFieldUpLimit,
	FundETFDailyPriceLimitFieldDownLimit,
	FundETFDailyPriceLimitFieldAssetType,
	FundETFDailyPriceLimitFieldExchange,
}

// fundETFDailyPriceLimitAPIName is the name of the etf_limit API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundETFDailyPriceLimitAPIName = "etf_limit"

// FundETFDailyPriceLimitParams holds the input parameters of the etf_limit API.
// Every parameter is optional.
type FundETFDailyPriceLimitParams struct {
	// TSCode is the TS fund code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundETFDailyPriceLimitParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("etf_limit: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(fundETFDailyPriceLimitAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(fundETFDailyPriceLimitAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(fundETFDailyPriceLimitAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundETFDailyPriceLimitFields, field) {
			return fmt.Errorf("etf_limit: unknown field %q", field)
		}
	}

	return nil
}

// FundETFDailyPriceLimitItem is one row of the etf_limit response.
type FundETFDailyPriceLimitItem struct {
	TradeDate string  `json:"trade_date"`
	TSCode    string  `json:"ts_code"`
	PreClose  float64 `json:"pre_close"`
	UpLimit   float64 `json:"up_limit"`
	DownLimit float64 `json:"down_limit"`
	AssetType string  `json:"asset_type"`
	Exchange  string  `json:"exchange"`
}

// FundETFDailyPriceLimitList is a list of etf_limit rows.
type FundETFDailyPriceLimitList []*FundETFDailyPriceLimitItem

// ETFDailyPriceLimit returns the daily price limits of the ETFs, the limits
// of the current trading day are updated around 8:40 every trading day.
//
// API: etf_limit, see https://tushare.pro/document/2?doc_id=491.
// The API requires 2000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFDailyPriceLimit(ctx context.Context, params *FundETFDailyPriceLimitParams, opts ...*RequestOption) (FundETFDailyPriceLimitList, error) {
	if params == nil {
		params = &FundETFDailyPriceLimitParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fundETFDailyPriceLimitAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFDailyPriceLimitList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
