package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the bc_otcqt response.
const (
	OTCBondQuoteFieldTradeDate      = "trade_date"
	OTCBondQuoteFieldQtTime         = "qt_time"
	OTCBondQuoteFieldBank           = "bank"
	OTCBondQuoteFieldTSCode         = "ts_code"
	OTCBondQuoteFieldName           = "name"
	OTCBondQuoteFieldMaturity       = "maturity"
	OTCBondQuoteFieldRemainMaturity = "remain_maturity"
	OTCBondQuoteFieldBondType       = "bond_type"
	OTCBondQuoteFieldCouponRate     = "coupon_rate"
	OTCBondQuoteFieldBuyPrice       = "buy_price"
	OTCBondQuoteFieldSellPrice      = "sell_price"
	OTCBondQuoteFieldBuyYield       = "buy_yield"
	OTCBondQuoteFieldSellYield      = "sell_yield"
)

// Values accepted by the bc_otcqt API.
var OtcBondQuoteFields = []string{
	OTCBondQuoteFieldTradeDate,
	OTCBondQuoteFieldQtTime,
	OTCBondQuoteFieldBank,
	OTCBondQuoteFieldTSCode,
	OTCBondQuoteFieldName,
	OTCBondQuoteFieldMaturity,
	OTCBondQuoteFieldRemainMaturity,
	OTCBondQuoteFieldBondType,
	OTCBondQuoteFieldCouponRate,
	OTCBondQuoteFieldBuyPrice,
	OTCBondQuoteFieldSellPrice,
	OTCBondQuoteFieldBuyYield,
	OTCBondQuoteFieldSellYield,
}

// OtcBondQuoteAPIName is the name of the bc_otcqt API, it also keys the
// rate limit declared by the API in apiRateLimits.
const OtcBondQuoteAPIName = "bc_otcqt"

// OTCBondQuoteParams holds the input parameters of the bc_otcqt API.
// Every parameter is optional.
type OTCBondQuoteParams struct {
	// TradeDate is the day of the quote, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// TSCode is the code of a bond quoted over the counter, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// Bank is the name of the bank that quotes the bonds.
	Bank string `json:"bank,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *OTCBondQuoteParams) validate() error {
	if err := validateDate(OtcBondQuoteAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(OtcBondQuoteAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(OtcBondQuoteAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(OtcBondQuoteFields, field) {
			return fmt.Errorf("bc_otcqt: unknown field %q", field)
		}
	}

	return nil
}

// OTCBondQuoteItem is one row of the bc_otcqt response.
type OTCBondQuoteItem struct {
	TradeDate      string  `json:"trade_date"`
	QtTime         string  `json:"qt_time"`
	Bank           string  `json:"bank"`
	TSCode         string  `json:"ts_code"`
	Name           string  `json:"name"`
	Maturity       string  `json:"maturity"`
	RemainMaturity string  `json:"remain_maturity"`
	BondType       string  `json:"bond_type"`
	CouponRate     float64 `json:"coupon_rate"`
	BuyPrice       float64 `json:"buy_price"`
	SellPrice      float64 `json:"sell_price"`
	BuyYield       float64 `json:"buy_yield"`
	SellYield      float64 `json:"sell_yield"`
}

// OTCBondQuoteList is a list of bc_otcqt rows.
type OTCBondQuoteList []*OTCBondQuoteItem

// OTCBondQuote returns the quotes of the bonds traded over the counter.
//
// API: bc_otcqt, see https://tushare.pro/document/2?doc_id=322.
// The API requires 500 points to try, 2000 points raise the frequency limit,
// and it returns at most 2000 rows per request. It documents no limit and
// offset, so the request is not paginated, and no requests per minute, so it
// falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) OTCBondQuote(ctx context.Context, params *OTCBondQuoteParams, opts ...*RequestOption) (OTCBondQuoteList, error) {
	if params == nil {
		params = &OTCBondQuoteParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: OtcBondQuoteAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(OTCBondQuoteList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
