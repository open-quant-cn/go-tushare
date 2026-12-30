package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_adjfactor response.
const (
	FuturesAdjustmentFactorFieldTSCode    = "ts_code"
	FuturesAdjustmentFactorFieldExchange  = "exchange"
	FuturesAdjustmentFactorFieldTradeDate = "trade_date"
	FuturesAdjustmentFactorFieldAdjFactor = "adj_factor"
)

// Values accepted by the fut_adjfactor API.
var (
	FuturesAdjustmentFactorExchanges = []Exchange{ExchangeCFFEX, ExchangeDCE, ExchangeCZCE, ExchangeSHFE, ExchangeINE, ExchangeGFEX}
	FuturesAdjustmentFactorFields    = []string{
		FuturesAdjustmentFactorFieldTSCode,
		FuturesAdjustmentFactorFieldExchange,
		FuturesAdjustmentFactorFieldTradeDate,
		FuturesAdjustmentFactorFieldAdjFactor,
	}
)

// FuturesAdjustmentFactorAPIName is the name of the fut_adjfactor API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FuturesAdjustmentFactorAPIName = "fut_adjfactor"

// FuturesAdjustmentFactorParams holds the input parameters of the
// fut_adjfactor API. Every parameter is optional.
type FuturesAdjustmentFactorParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS contract code, for example IF.CFX.
	TSCode string `json:"ts_code,omitempty"`
	// Exchange is the exchange code of the contracts.
	Exchange Exchange `json:"exchange,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FuturesAdjustmentFactorParams) validate() error {
	if err := validateDate(FuturesAdjustmentFactorAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(FuturesAdjustmentFactorExchanges, p.Exchange) {
		return fmt.Errorf("fut_adjfactor: invalid exchange %q", p.Exchange)
	}
	if err := validateDate(FuturesAdjustmentFactorAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FuturesAdjustmentFactorAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FuturesAdjustmentFactorFields, field) {
			return fmt.Errorf("fut_adjfactor: unknown field %q", field)
		}
	}

	return nil
}

// FuturesAdjustmentFactorItem is one row of the fut_adjfactor response.
type FuturesAdjustmentFactorItem struct {
	TSCode    string   `json:"ts_code"`
	Exchange  Exchange `json:"exchange"`
	TradeDate string   `json:"trade_date"`
	AdjFactor float64  `json:"adj_factor"`
}

// FuturesAdjustmentFactorList is a list of fut_adjfactor rows.
type FuturesAdjustmentFactorList []*FuturesAdjustmentFactorItem

// FuturesAdjustmentFactor returns the cumulative adjustment factors of the
// main futures contracts.
//
// API: fut_adjfactor, see https://tushare.pro/document/2?doc_id=499.
// The API requires 5000 points and returns at most 3000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The backward adjusted price of a day is its close price multiplied by the
// adjustment factor of the day.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesAdjustmentFactor(ctx context.Context, params *FuturesAdjustmentFactorParams, opts ...*RequestOption) (FuturesAdjustmentFactorList, error) {
	if params == nil {
		params = &FuturesAdjustmentFactorParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FuturesAdjustmentFactorAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesAdjustmentFactorList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
