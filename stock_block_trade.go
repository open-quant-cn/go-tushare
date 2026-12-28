package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the block_trade response.
const (
	StockBlockTradeFieldTSCode    = "ts_code"
	StockBlockTradeFieldTradeDate = "trade_date"
	StockBlockTradeFieldPrice     = "price"
	StockBlockTradeFieldVol       = "vol"
	StockBlockTradeFieldAmount    = "amount"
	StockBlockTradeFieldBuyer     = "buyer"
	StockBlockTradeFieldSeller    = "seller"
)

// Values accepted by the block_trade API.
var stockBlockTradeFields = []string{
	StockBlockTradeFieldTSCode,
	StockBlockTradeFieldTradeDate,
	StockBlockTradeFieldPrice,
	StockBlockTradeFieldVol,
	StockBlockTradeFieldAmount,
	StockBlockTradeFieldBuyer,
	StockBlockTradeFieldSeller,
}

// stockBlockTradeAPIName is the name of the block_trade API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockBlockTradeAPIName = "block_trade"

// StockBlockTradeParams holds the input parameters of the block_trade API.
// At least one of TSCode, TradeDate, StartDate and EndDate is required.
type StockBlockTradeParams struct {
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

// validate checks the parameters against the values accepted by the API.
func (p *StockBlockTradeParams) validate() error {
	if p.TSCode == "" && p.TradeDate == "" && p.StartDate == "" && p.EndDate == "" {
		return fmt.Errorf("block_trade: at least one of ts_code, trade_date, start_date and end_date is required")
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("block_trade: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockBlockTradeAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockBlockTradeAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockBlockTradeAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockBlockTradeFields, field) {
			return fmt.Errorf("block_trade: unknown field %q", field)
		}
	}

	return nil
}

// StockBlockTradeItem is one row of the block_trade response.
type StockBlockTradeItem struct {
	TSCode    string  `json:"ts_code"`
	TradeDate string  `json:"trade_date"`
	Price     float64 `json:"price"`
	Vol       float64 `json:"vol"`
	Amount    float64 `json:"amount"`
	Buyer     string  `json:"buyer"`
	Seller    string  `json:"seller"`
}

// StockBlockTradeList is a list of block_trade rows.
type StockBlockTradeList []*StockBlockTradeItem

// BlockTrade returns the block trades of the listed companies. The parameters
// select the stocks and the trading days to fetch, at least one of them is
// required.
//
// API: block_trade, see https://tushare.pro/document/2?doc_id=161.
// The API requires 2000 points, limits the requests per minute without
// documenting the number and returns at most 1000 rows per request with no limit
// on the total. It documents no limit and offset, so the request is not
// paginated, and it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) BlockTrade(ctx context.Context, params *StockBlockTradeParams, opts ...*RequestOption) (StockBlockTradeList, error) {
	if params == nil {
		params = &StockBlockTradeParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockBlockTradeAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockBlockTradeList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
