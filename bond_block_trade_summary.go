package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the bond_blk response.
const (
	BondBlockTradeSummaryFieldTradeDate = "trade_date"
	BondBlockTradeSummaryFieldTSCode    = "ts_code"
	BondBlockTradeSummaryFieldName      = "name"
	BondBlockTradeSummaryFieldPrice     = "price"
	BondBlockTradeSummaryFieldVol       = "vol"
	BondBlockTradeSummaryFieldAmount    = "amount"
)

// Values accepted by the bond_blk API.
var bondBlockTradeSummaryFields = []string{
	BondBlockTradeSummaryFieldTradeDate,
	BondBlockTradeSummaryFieldTSCode,
	BondBlockTradeSummaryFieldName,
	BondBlockTradeSummaryFieldPrice,
	BondBlockTradeSummaryFieldVol,
	BondBlockTradeSummaryFieldAmount,
}

// bondBlockTradeSummaryAPIName is the name of the bond_blk API, it also keys the
// rate limit declared by the API in apiRateLimits.
const bondBlockTradeSummaryAPIName = "bond_blk"

// BondBlockTradeSummaryParams holds the input parameters of the bond_blk API.
// Every parameter is optional.
type BondBlockTradeSummaryParams struct {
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
func (p *BondBlockTradeSummaryParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("bond_blk: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(bondBlockTradeSummaryAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(bondBlockTradeSummaryAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(bondBlockTradeSummaryAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(bondBlockTradeSummaryFields, field) {
			return fmt.Errorf("bond_blk: unknown field %q", field)
		}
	}

	return nil
}

// BondBlockTradeSummaryItem is one row of the bond_blk response.
type BondBlockTradeSummaryItem struct {
	TradeDate string  `json:"trade_date"`
	TSCode    string  `json:"ts_code"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Vol       float64 `json:"vol"`
	Amount    float64 `json:"amount"`
}

// BondBlockTradeSummaryList is a list of bond_blk rows.
type BondBlockTradeSummaryList []*BondBlockTradeSummaryItem

// BondBlockTradeSummary returns the block trades of the bonds of the Shanghai
// and Shenzhen exchanges.
//
// API: bond_blk, see https://tushare.pro/document/2?doc_id=271.
// The API requires 5000 points and returns at most 1000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) BondBlockTradeSummary(ctx context.Context, params *BondBlockTradeSummaryParams, opts ...*RequestOption) (BondBlockTradeSummaryList, error) {
	if params == nil {
		params = &BondBlockTradeSummaryParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: bondBlockTradeSummaryAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(BondBlockTradeSummaryList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
