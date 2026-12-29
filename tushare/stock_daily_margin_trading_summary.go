package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the margin response.
const (
	StockDailyMarginTradingSummaryFieldTradeDate  = "trade_date"
	StockDailyMarginTradingSummaryFieldExchangeID = "exchange_id"
	StockDailyMarginTradingSummaryFieldRzye       = "rzye"
	StockDailyMarginTradingSummaryFieldRzmre      = "rzmre"
	StockDailyMarginTradingSummaryFieldRzche      = "rzche"
	StockDailyMarginTradingSummaryFieldRqye       = "rqye"
	StockDailyMarginTradingSummaryFieldRqmcl      = "rqmcl"
	StockDailyMarginTradingSummaryFieldRzrqye     = "rzrqye"
	StockDailyMarginTradingSummaryFieldRqyl       = "rqyl"
)

// Values accepted by the margin API.
var stockDailyMarginTradingSummaryFields = []string{
	StockDailyMarginTradingSummaryFieldTradeDate,
	StockDailyMarginTradingSummaryFieldExchangeID,
	StockDailyMarginTradingSummaryFieldRzye,
	StockDailyMarginTradingSummaryFieldRzmre,
	StockDailyMarginTradingSummaryFieldRzche,
	StockDailyMarginTradingSummaryFieldRqye,
	StockDailyMarginTradingSummaryFieldRqmcl,
	StockDailyMarginTradingSummaryFieldRzrqye,
	StockDailyMarginTradingSummaryFieldRqyl,
}

// stockDailyMarginTradingSummaryAPIName is the name of the margin API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockDailyMarginTradingSummaryAPIName = "margin"

// stockDailyMarginTradingSummaryExchanges are the exchanges accepted by the margin API.
var stockDailyMarginTradingSummaryExchanges = []Exchange{
	ExchangeSSE,
	ExchangeSZSE,
	ExchangeBSE,
}

// StockDailyMarginTradingSummaryParams holds the input parameters of the margin API.
// Every parameter is optional.
type StockDailyMarginTradingSummaryParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// ExchangeID selects the exchange of the summary.
	ExchangeID Exchange `json:"exchange_id,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockDailyMarginTradingSummaryParams) validate() error {
	if err := validateDate(stockDailyMarginTradingSummaryAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyMarginTradingSummaryAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyMarginTradingSummaryAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.ExchangeID != "" && !slices.Contains(stockDailyMarginTradingSummaryExchanges, p.ExchangeID) {
		return fmt.Errorf("margin: invalid exchange_id %q", p.ExchangeID)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockDailyMarginTradingSummaryFields, field) {
			return fmt.Errorf("margin: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyMarginTradingSummaryItem is one row of the margin response.
type StockDailyMarginTradingSummaryItem struct {
	TradeDate  string   `json:"trade_date"`
	ExchangeID Exchange `json:"exchange_id"`
	Rzye       float64  `json:"rzye"`
	Rzmre      float64  `json:"rzmre"`
	Rzche      float64  `json:"rzche"`
	Rqye       float64  `json:"rqye"`
	Rqmcl      float64  `json:"rqmcl"`
	Rzrqye     float64  `json:"rzrqye"`
	Rqyl       float64  `json:"rqyl"`
}

// StockDailyMarginTradingSummaryList is a list of margin rows.
type StockDailyMarginTradingSummaryList []*StockDailyMarginTradingSummaryItem

// DailyMarginTradingSummary returns the daily summary of the margin trading
// of the exchanges, the data of the previous trading day is updated around
// 8:30 every morning.
//
// API: margin, see https://tushare.pro/document/2?doc_id=58.
// The API requires 2000 points and returns at most 4000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyMarginTradingSummary(ctx context.Context, params *StockDailyMarginTradingSummaryParams, opts ...*RequestOption) (StockDailyMarginTradingSummaryList, error) {
	if params == nil {
		params = &StockDailyMarginTradingSummaryParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockDailyMarginTradingSummaryAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyMarginTradingSummaryList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
