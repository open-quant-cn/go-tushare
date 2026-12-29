package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the daily_info response.
const (
	IndexMarketDailyTradingSummaryFieldTradeDate  = "trade_date"
	IndexMarketDailyTradingSummaryFieldTSCode     = "ts_code"
	IndexMarketDailyTradingSummaryFieldTSName     = "ts_name"
	IndexMarketDailyTradingSummaryFieldComCount   = "com_count"
	IndexMarketDailyTradingSummaryFieldTotalShare = "total_share"
	IndexMarketDailyTradingSummaryFieldFloatShare = "float_share"
	IndexMarketDailyTradingSummaryFieldTotalMV    = "total_mv"
	IndexMarketDailyTradingSummaryFieldFloatMV    = "float_mv"
	IndexMarketDailyTradingSummaryFieldAmount     = "amount"
	IndexMarketDailyTradingSummaryFieldVol        = "vol"
	IndexMarketDailyTradingSummaryFieldTransCount = "trans_count"
	IndexMarketDailyTradingSummaryFieldPE         = "pe"
	IndexMarketDailyTradingSummaryFieldTr         = "tr"
	IndexMarketDailyTradingSummaryFieldExchange   = "exchange"
)

// Values accepted by the daily_info API.
var indexMarketDailyTradingSummaryFields = []string{
	IndexMarketDailyTradingSummaryFieldTradeDate,
	IndexMarketDailyTradingSummaryFieldTSCode,
	IndexMarketDailyTradingSummaryFieldTSName,
	IndexMarketDailyTradingSummaryFieldComCount,
	IndexMarketDailyTradingSummaryFieldTotalShare,
	IndexMarketDailyTradingSummaryFieldFloatShare,
	IndexMarketDailyTradingSummaryFieldTotalMV,
	IndexMarketDailyTradingSummaryFieldFloatMV,
	IndexMarketDailyTradingSummaryFieldAmount,
	IndexMarketDailyTradingSummaryFieldVol,
	IndexMarketDailyTradingSummaryFieldTransCount,
	IndexMarketDailyTradingSummaryFieldPE,
	IndexMarketDailyTradingSummaryFieldTr,
	IndexMarketDailyTradingSummaryFieldExchange,
}

// indexMarketDailyTradingSummaryAPIName is the name of the daily_info API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexMarketDailyTradingSummaryAPIName = "daily_info"

// IndexMarketDailyTradingSummaryParams holds the input parameters of the daily_info API.
// Every parameter is optional.
type IndexMarketDailyTradingSummaryParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the code of a board, for example SZ_MARKET, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// Exchange selects the stock market, SH or SZ, several values separated by commas are accepted.
	Exchange string `json:"exchange,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexMarketDailyTradingSummaryParams) validate() error {
	if err := validateDate(indexMarketDailyTradingSummaryAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(indexMarketDailyTradingSummaryAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(indexMarketDailyTradingSummaryAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexMarketDailyTradingSummaryFields, field) {
			return fmt.Errorf("daily_info: unknown field %q", field)
		}
	}

	return nil
}

// IndexMarketDailyTradingSummaryItem is one row of the daily_info response.
type IndexMarketDailyTradingSummaryItem struct {
	TradeDate  string  `json:"trade_date"`
	TSCode     string  `json:"ts_code"`
	TSName     string  `json:"ts_name"`
	ComCount   int     `json:"com_count"`
	TotalShare float64 `json:"total_share"`
	FloatShare float64 `json:"float_share"`
	TotalMV    float64 `json:"total_mv"`
	FloatMV    float64 `json:"float_mv"`
	Amount     float64 `json:"amount"`
	Vol        float64 `json:"vol"`
	TransCount int     `json:"trans_count"`
	PE         float64 `json:"pe"`
	Tr         float64 `json:"tr"`
	Exchange   string  `json:"exchange"`
}

// IndexMarketDailyTradingSummaryList is a list of daily_info rows.
type IndexMarketDailyTradingSummaryList []*IndexMarketDailyTradingSummaryItem

// MarketDailyTradingSummary returns the daily trading statistics of the
// boards of the Shanghai and the Shenzhen stock exchanges.
//
// API: daily_info, see https://tushare.pro/document/2?doc_id=215.
// The API requires 600 points and returns at most 4000 rows per request. It
// documents no limit and offset, so the request is not paginated. It limits
// its frequency without documenting a number of requests per minute, so the
// request falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) MarketDailyTradingSummary(ctx context.Context, params *IndexMarketDailyTradingSummaryParams, opts ...*RequestOption) (IndexMarketDailyTradingSummaryList, error) {
	if params == nil {
		params = &IndexMarketDailyTradingSummaryParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexMarketDailyTradingSummaryAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexMarketDailyTradingSummaryList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
