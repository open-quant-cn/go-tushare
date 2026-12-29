package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_limit response.
const (
	StockDailyPriceLimitFieldTradeDate = "trade_date"
	StockDailyPriceLimitFieldTSCode    = "ts_code"
	StockDailyPriceLimitFieldPreClose  = "pre_close"
	StockDailyPriceLimitFieldUpLimit   = "up_limit"
	StockDailyPriceLimitFieldDownLimit = "down_limit"
	StockDailyPriceLimitFieldAssetType = "asset_type"
	StockDailyPriceLimitFieldExchange  = "exchange"
)

// Values accepted by the stk_limit API.
var stockDailyPriceLimitFields = []string{
	StockDailyPriceLimitFieldTradeDate,
	StockDailyPriceLimitFieldTSCode,
	StockDailyPriceLimitFieldPreClose,
	StockDailyPriceLimitFieldUpLimit,
	StockDailyPriceLimitFieldDownLimit,
	StockDailyPriceLimitFieldAssetType,
	StockDailyPriceLimitFieldExchange,
}

// stockDailyPriceLimitAPIName is the name of the stk_limit API, it also keys
// the rate limit declared by the API in apiRateLimits.
const stockDailyPriceLimitAPIName = "stk_limit"

// stockDailyPriceLimitMinDate is the first date the API has data for, earlier
// history cannot be fetched.
const stockDailyPriceLimitMinDate = "20070104"

// StockDailyPriceLimitParams holds the input parameters of the stk_limit API.
type StockDailyPriceLimitParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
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

// validateDailyPriceLimitDate checks that a date parameter of the API is empty,
// a real date formatted as YYYYMMDD and not earlier than the first date the API
// has data for.
func validateDailyPriceLimitDate(name, value string) error {
	if err := validateDate(stockDailyPriceLimitAPIName, name, value); err != nil {
		return err
	}
	if value != "" && value < stockDailyPriceLimitMinDate {
		return fmt.Errorf("stk_limit: %s %q is earlier than %s", name, value, stockDailyPriceLimitMinDate)
	}

	return nil
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyPriceLimitParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stk_limit: invalid ts_code %q", p.TSCode)
	}
	if err := validateDailyPriceLimitDate("trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDailyPriceLimitDate("start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDailyPriceLimitDate("end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockDailyPriceLimitFields, field) {
			return fmt.Errorf("stk_limit: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyPriceLimitItem is one row of the stk_limit response.
type StockDailyPriceLimitItem struct {
	TradeDate string   `json:"trade_date"`
	TSCode    string   `json:"ts_code"`
	PreClose  float64  `json:"pre_close"`
	UpLimit   float64  `json:"up_limit"`
	DownLimit float64  `json:"down_limit"`
	AssetType string   `json:"asset_type"`
	Exchange  Exchange `json:"exchange"`
}

// StockDailyPriceLimitList is a list of stk_limit rows.
type StockDailyPriceLimitList []*StockDailyPriceLimitItem

// DailyPriceLimit returns the daily price limits of the stocks, it covers the
// A shares, the B shares and the funds of the whole market. The parameters
// select the stocks and the trading days to fetch.
//
// API: stk_limit, see https://tushare.pro/document/2?doc_id=183.
// The API requires 2000 points, returns at most 5800 rows per call and has no
// data before 20070104. It documents no limit and offset, so the request is
// not paginated: the rows beyond that limit are fetched by calling it once per
// trade_date. It documents no frequency limit and falls back to the base rate
// limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyPriceLimit(ctx context.Context, params *StockDailyPriceLimitParams, opts ...*RequestOption) (StockDailyPriceLimitList, error) {
	if params == nil {
		params = &StockDailyPriceLimitParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockDailyPriceLimitAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyPriceLimitList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
