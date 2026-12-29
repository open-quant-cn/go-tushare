package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the sz_daily_info response.
const (
	IndexMarketDailyTradingSummarySZFieldTradeDate  = "trade_date"
	IndexMarketDailyTradingSummarySZFieldTSCode     = "ts_code"
	IndexMarketDailyTradingSummarySZFieldCount      = "count"
	IndexMarketDailyTradingSummarySZFieldAmount     = "amount"
	IndexMarketDailyTradingSummarySZFieldVol        = "vol"
	IndexMarketDailyTradingSummarySZFieldTotalShare = "total_share"
	IndexMarketDailyTradingSummarySZFieldTotalMV    = "total_mv"
	IndexMarketDailyTradingSummarySZFieldFloatShare = "float_share"
	IndexMarketDailyTradingSummarySZFieldFloatMV    = "float_mv"
)

// Values accepted by the sz_daily_info API.
var indexMarketDailyTradingSummarySZFields = []string{
	IndexMarketDailyTradingSummarySZFieldTradeDate,
	IndexMarketDailyTradingSummarySZFieldTSCode,
	IndexMarketDailyTradingSummarySZFieldCount,
	IndexMarketDailyTradingSummarySZFieldAmount,
	IndexMarketDailyTradingSummarySZFieldVol,
	IndexMarketDailyTradingSummarySZFieldTotalShare,
	IndexMarketDailyTradingSummarySZFieldTotalMV,
	IndexMarketDailyTradingSummarySZFieldFloatShare,
	IndexMarketDailyTradingSummarySZFieldFloatMV,
}

// indexMarketDailyTradingSummarySZAPIName is the name of the sz_daily_info API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexMarketDailyTradingSummarySZAPIName = "sz_daily_info"

// IndexMarketDailyTradingSummarySZParams holds the input parameters of the sz_daily_info API.
// Every parameter is optional.
type IndexMarketDailyTradingSummarySZParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the name of a board, for example 股票, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexMarketDailyTradingSummarySZParams) validate() error {
	if err := validateDate(indexMarketDailyTradingSummarySZAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(indexMarketDailyTradingSummarySZAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(indexMarketDailyTradingSummarySZAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexMarketDailyTradingSummarySZFields, field) {
			return fmt.Errorf("sz_daily_info: unknown field %q", field)
		}
	}

	return nil
}

// IndexMarketDailyTradingSummarySZItem is one row of the sz_daily_info response.
type IndexMarketDailyTradingSummarySZItem struct {
	TradeDate  string  `json:"trade_date"`
	TSCode     string  `json:"ts_code"`
	Count      int     `json:"count"`
	Amount     float64 `json:"amount"`
	Vol        int     `json:"vol"`
	TotalShare float64 `json:"total_share"`
	TotalMV    float64 `json:"total_mv"`
	FloatShare float64 `json:"float_share"`
	FloatMV    float64 `json:"float_mv"`
}

// IndexMarketDailyTradingSummarySZList is a list of sz_daily_info rows.
type IndexMarketDailyTradingSummarySZList []*IndexMarketDailyTradingSummarySZItem

// MarketDailyTradingSummarySZ returns the daily trading statistics of the
// boards of the Shenzhen Stock Exchange.
//
// API: sz_daily_info, see https://tushare.pro/document/2?doc_id=268.
// The API requires 2000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated. It limits
// its frequency without documenting a number of requests per minute, so the
// request falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) MarketDailyTradingSummarySZ(ctx context.Context, params *IndexMarketDailyTradingSummarySZParams, opts ...*RequestOption) (IndexMarketDailyTradingSummarySZList, error) {
	if params == nil {
		params = &IndexMarketDailyTradingSummarySZParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexMarketDailyTradingSummarySZAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexMarketDailyTradingSummarySZList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
