package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_auction_o response.
const (
	StockOpeningAuctionFieldTSCode    = "ts_code"
	StockOpeningAuctionFieldTradeDate = "trade_date"
	StockOpeningAuctionFieldClose     = "close"
	StockOpeningAuctionFieldOpen      = "open"
	StockOpeningAuctionFieldHigh      = "high"
	StockOpeningAuctionFieldLow       = "low"
	StockOpeningAuctionFieldVol       = "vol"
	StockOpeningAuctionFieldAmount    = "amount"
	StockOpeningAuctionFieldVwap      = "vwap"
)

// Values accepted by the stk_auction_o API.
var (
	stockOpeningAuctionFields = []string{
		StockOpeningAuctionFieldTSCode,
		StockOpeningAuctionFieldTradeDate,
		StockOpeningAuctionFieldClose,
		StockOpeningAuctionFieldOpen,
		StockOpeningAuctionFieldHigh,
		StockOpeningAuctionFieldLow,
		StockOpeningAuctionFieldVol,
		StockOpeningAuctionFieldAmount,
		StockOpeningAuctionFieldVwap,
	}
)

// stockOpeningAuctionAPIName is the name of the stk_auction_o API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockOpeningAuctionAPIName = "stk_auction_o"

// StockOpeningAuctionParams holds the input parameters of the stk_auction_o
// API. Every parameter is optional.
type StockOpeningAuctionParams struct {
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
func (p *StockOpeningAuctionParams) validate() error {
	if err := validateDate(stockOpeningAuctionAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockOpeningAuctionAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockOpeningAuctionAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockOpeningAuctionFields, field) {
			return fmt.Errorf("stk_auction_o: unknown field %q", field)
		}
	}

	return nil
}

// StockOpeningAuctionItem is one row of the stk_auction_o response.
type StockOpeningAuctionItem struct {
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

// StockOpeningAuctionList is a list of stk_auction_o rows.
type StockOpeningAuctionList []*StockOpeningAuctionItem

// OpeningAuction returns the opening call auction of the A shares, the data
// of a day is published after the market closes.
//
// API: stk_auction_o, see https://tushare.pro/document/2?doc_id=353.
// The API requires a separately granted permission and returns at most 10000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) OpeningAuction(ctx context.Context, params *StockOpeningAuctionParams, opts ...*RequestOption) (StockOpeningAuctionList, error) {
	if params == nil {
		params = &StockOpeningAuctionParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockOpeningAuctionAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockOpeningAuctionList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
