package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the bond_blk_detail response.
const (
	BondBlockTradeDetailFieldTradeDate = "trade_date"
	BondBlockTradeDetailFieldTSCode    = "ts_code"
	BondBlockTradeDetailFieldName      = "name"
	BondBlockTradeDetailFieldPrice     = "price"
	BondBlockTradeDetailFieldVol       = "vol"
	BondBlockTradeDetailFieldAmount    = "amount"
	BondBlockTradeDetailFieldBuyDp     = "buy_dp"
	BondBlockTradeDetailFieldSellDp    = "sell_dp"
)

// Values accepted by the bond_blk_detail API.
var bondBlockTradeDetailFields = []string{
	BondBlockTradeDetailFieldTradeDate,
	BondBlockTradeDetailFieldTSCode,
	BondBlockTradeDetailFieldName,
	BondBlockTradeDetailFieldPrice,
	BondBlockTradeDetailFieldVol,
	BondBlockTradeDetailFieldAmount,
	BondBlockTradeDetailFieldBuyDp,
	BondBlockTradeDetailFieldSellDp,
}

// bondBlockTradeDetailAPIName is the name of the bond_blk_detail API, it also keys the
// rate limit declared by the API in apiRateLimits.
const bondBlockTradeDetailAPIName = "bond_blk_detail"

// BondBlockTradeDetailParams holds the input parameters of the bond_blk_detail API.
// Every parameter is optional.
type BondBlockTradeDetailParams struct {
	// TSCode is the TS code of a bond, a single code or several codes separated by commas.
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
func (p *BondBlockTradeDetailParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("bond_blk_detail: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(bondBlockTradeDetailAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(bondBlockTradeDetailAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(bondBlockTradeDetailAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(bondBlockTradeDetailFields, field) {
			return fmt.Errorf("bond_blk_detail: unknown field %q", field)
		}
	}

	return nil
}

// BondBlockTradeDetailItem is one row of the bond_blk_detail response.
type BondBlockTradeDetailItem struct {
	TradeDate string  `json:"trade_date"`
	TSCode    string  `json:"ts_code"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Vol       float64 `json:"vol"`
	Amount    float64 `json:"amount"`
	BuyDp     string  `json:"buy_dp"`
	SellDp    string  `json:"sell_dp"`
}

// BondBlockTradeDetailList is a list of bond_blk_detail rows.
type BondBlockTradeDetailList []*BondBlockTradeDetailItem

// BondBlockTradeDetail returns the details of the block trades of the bonds,
// the API only returns the details of the Shenzhen exchange, the details of
// the Shanghai exchange are part of the summary of the block trades.
//
// API: bond_blk_detail, see https://tushare.pro/document/2?doc_id=272.
// The API requires 5000 points and returns at most 1000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) BondBlockTradeDetail(ctx context.Context, params *BondBlockTradeDetailParams, opts ...*RequestOption) (BondBlockTradeDetailList, error) {
	if params == nil {
		params = &BondBlockTradeDetailParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: bondBlockTradeDetailAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(BondBlockTradeDetailList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
