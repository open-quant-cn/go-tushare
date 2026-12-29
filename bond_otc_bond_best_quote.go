package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the bc_bestotcqt response.
const (
	OTCBondBestQuoteFieldTradeDate      = "trade_date"
	OTCBondBestQuoteFieldTSCode         = "ts_code"
	OTCBondBestQuoteFieldName           = "name"
	OTCBondBestQuoteFieldRemainMaturity = "remain_maturity"
	OTCBondBestQuoteFieldBondType       = "bond_type"
	OTCBondBestQuoteFieldBestBuyBank    = "best_buy_bank"
	OTCBondBestQuoteFieldBestBuyYield   = "best_buy_yield"
	OTCBondBestQuoteFieldBestBuyPrice   = "best_buy_price"
	OTCBondBestQuoteFieldBestSellBank   = "best_sell_bank"
	OTCBondBestQuoteFieldBestSellYield  = "best_sell_yield"
	OTCBondBestQuoteFieldBestSellPrice  = "best_sell_price"
)

// Values accepted by the bc_bestotcqt API.
var otcBondBestQuoteFields = []string{
	OTCBondBestQuoteFieldTradeDate,
	OTCBondBestQuoteFieldTSCode,
	OTCBondBestQuoteFieldName,
	OTCBondBestQuoteFieldRemainMaturity,
	OTCBondBestQuoteFieldBondType,
	OTCBondBestQuoteFieldBestBuyBank,
	OTCBondBestQuoteFieldBestBuyYield,
	OTCBondBestQuoteFieldBestBuyPrice,
	OTCBondBestQuoteFieldBestSellBank,
	OTCBondBestQuoteFieldBestSellYield,
	OTCBondBestQuoteFieldBestSellPrice,
}

// otcBondBestQuoteAPIName is the name of the bc_bestotcqt API, it also keys the
// rate limit declared by the API in apiRateLimits.
const otcBondBestQuoteAPIName = "bc_bestotcqt"

// OTCBondBestQuoteParams holds the input parameters of the bc_bestotcqt API.
// Every parameter is optional.
type OTCBondBestQuoteParams struct {
	// TradeDate is the day of the quote, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// TSCode is the code of a bond quoted over the counter, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *OTCBondBestQuoteParams) validate() error {
	if err := validateDate(otcBondBestQuoteAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(otcBondBestQuoteAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(otcBondBestQuoteAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(otcBondBestQuoteFields, field) {
			return fmt.Errorf("bc_bestotcqt: unknown field %q", field)
		}
	}

	return nil
}

// OTCBondBestQuoteItem is one row of the bc_bestotcqt response.
type OTCBondBestQuoteItem struct {
	TradeDate      string  `json:"trade_date"`
	TSCode         string  `json:"ts_code"`
	Name           string  `json:"name"`
	RemainMaturity string  `json:"remain_maturity"`
	BondType       string  `json:"bond_type"`
	BestBuyBank    string  `json:"best_buy_bank"`
	BestBuyYield   float64 `json:"best_buy_yield"`
	BestBuyPrice   float64 `json:"best_buy_price"`
	BestSellBank   string  `json:"best_sell_bank"`
	BestSellYield  float64 `json:"best_sell_yield"`
	BestSellPrice  float64 `json:"best_sell_price"`
}

// OTCBondBestQuoteList is a list of bc_bestotcqt rows.
type OTCBondBestQuoteList []*OTCBondBestQuoteItem

// OTCBondBestQuote returns the best quotes of the bonds traded over the
// counter.
//
// API: bc_bestotcqt, see https://tushare.pro/document/2?doc_id=323.
// The API requires 500 points to try, 2000 points raise the frequency limit,
// and it returns at most 2000 rows per request. It documents no limit and
// offset, so the request is not paginated, and no requests per minute, so it
// falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) OTCBondBestQuote(ctx context.Context, params *OTCBondBestQuoteParams, opts ...*RequestOption) (OTCBondBestQuoteList, error) {
	if params == nil {
		params = &OTCBondBestQuoteParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: otcBondBestQuoteAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(OTCBondBestQuoteList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
