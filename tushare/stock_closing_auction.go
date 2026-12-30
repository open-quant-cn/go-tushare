package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_auction_c response.
const (
	StockClosingAuctionFieldTSCode    = "ts_code"
	StockClosingAuctionFieldTradeDate = "trade_date"
	StockClosingAuctionFieldClose     = "close"
	StockClosingAuctionFieldOpen      = "open"
	StockClosingAuctionFieldHigh      = "high"
	StockClosingAuctionFieldLow       = "low"
	StockClosingAuctionFieldVol       = "vol"
	StockClosingAuctionFieldAmount    = "amount"
	StockClosingAuctionFieldVwap      = "vwap"
)

// Values accepted by the stk_auction_c API.
var (
	StockClosingAuctionFields = []string{
		StockClosingAuctionFieldTSCode,
		StockClosingAuctionFieldTradeDate,
		StockClosingAuctionFieldClose,
		StockClosingAuctionFieldOpen,
		StockClosingAuctionFieldHigh,
		StockClosingAuctionFieldLow,
		StockClosingAuctionFieldVol,
		StockClosingAuctionFieldAmount,
		StockClosingAuctionFieldVwap,
	}
)

// StockClosingAuctionAPIName is the name of the stk_auction_c API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockClosingAuctionAPIName = "stk_auction_c"

// StockClosingAuctionParams holds the input parameters of the stk_auction_c
// API. Every parameter is optional.
type StockClosingAuctionParams struct {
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
func (p *StockClosingAuctionParams) validate() error {
	if err := validateDate(StockClosingAuctionAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockClosingAuctionAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockClosingAuctionAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockClosingAuctionFields, field) {
			return fmt.Errorf("stk_auction_c: unknown field %q", field)
		}
	}

	return nil
}

// StockClosingAuctionItem is one row of the stk_auction_c response.
type StockClosingAuctionItem struct {
	TSCode    string  `json:"ts_code"`
	TradeDate string  `json:"trade_date"`
	Close     float64 `json:"close"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Vol       float64 `json:"vol"`
	Amount    float64 `json:"amount"`
	Vwap      float64 `json:"vwap"`
}

// StockClosingAuctionList is a list of stk_auction_c rows.
type StockClosingAuctionList []*StockClosingAuctionItem

// ClosingAuction returns the closing call auction of the A shares, the data
// of a day is published after the market closes.
//
// API: stk_auction_c, see https://tushare.pro/document/2?doc_id=354.
// The API requires a separately granted permission and returns at most 10000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) ClosingAuction(ctx context.Context, params *StockClosingAuctionParams, opts ...*RequestOption) (StockClosingAuctionList, error) {
	if params == nil {
		params = &StockClosingAuctionParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockClosingAuctionAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockClosingAuctionList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
