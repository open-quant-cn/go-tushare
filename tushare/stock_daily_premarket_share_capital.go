package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_premarket response.
const (
	StockDailyPremarketShareCapitalFieldTradeDate  = "trade_date"
	StockDailyPremarketShareCapitalFieldTSCode     = "ts_code"
	StockDailyPremarketShareCapitalFieldTotalShare = "total_share"
	StockDailyPremarketShareCapitalFieldFloatShare = "float_share"
	StockDailyPremarketShareCapitalFieldPreClose   = "pre_close"
	StockDailyPremarketShareCapitalFieldUpLimit    = "up_limit"
	StockDailyPremarketShareCapitalFieldDownLimit  = "down_limit"
)

// Values accepted by the stk_premarket API.
var (
	stockDailyPremarketShareCapitalFields = []string{
		StockDailyPremarketShareCapitalFieldTradeDate,
		StockDailyPremarketShareCapitalFieldTSCode,
		StockDailyPremarketShareCapitalFieldTotalShare,
		StockDailyPremarketShareCapitalFieldFloatShare,
		StockDailyPremarketShareCapitalFieldPreClose,
		StockDailyPremarketShareCapitalFieldUpLimit,
		StockDailyPremarketShareCapitalFieldDownLimit,
	}
)

// stockDailyPremarketShareCapitalAPIName is the name of the stk_premarket API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockDailyPremarketShareCapitalAPIName = "stk_premarket"

// StockDailyPremarketShareCapitalParams holds the input parameters of the
// stk_premarket API. Every parameter is optional.
type StockDailyPremarketShareCapitalParams struct {
	// TSCode is the TS stock code.
	TSCode string `json:"ts_code,omitempty"`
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
func (p *StockDailyPremarketShareCapitalParams) validate() error {
	if err := validateDate(stockDailyPremarketShareCapitalAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyPremarketShareCapitalAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyPremarketShareCapitalAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockDailyPremarketShareCapitalFields, field) {
			return fmt.Errorf("stk_premarket: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyPremarketShareCapitalItem is one row of the stk_premarket response.
type StockDailyPremarketShareCapitalItem struct {
	TradeDate  string  `json:"trade_date"`
	TSCode     string  `json:"ts_code"`
	TotalShare float64 `json:"total_share"`
	FloatShare float64 `json:"float_share"`
	PreClose   float64 `json:"pre_close"`
	UpLimit    float64 `json:"up_limit"`
	DownLimit  float64 `json:"down_limit"`
}

// StockDailyPremarketShareCapitalList is a list of stk_premarket rows.
type StockDailyPremarketShareCapitalList []*StockDailyPremarketShareCapitalItem

// DailyPremarketShareCapital returns the share capital of the stocks before
// the market opens, including the total and the float shares, the previous
// close and the price limits of the day.
//
// API: stk_premarket, see https://tushare.pro/document/2?doc_id=329.
// The API requires a separately granted permission and returns at most 8000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyPremarketShareCapital(ctx context.Context, params *StockDailyPremarketShareCapitalParams, opts ...*RequestOption) (StockDailyPremarketShareCapitalList, error) {
	if params == nil {
		params = &StockDailyPremarketShareCapitalParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockDailyPremarketShareCapitalAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyPremarketShareCapitalList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
