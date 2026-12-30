package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_adjfactor response.
const (
	USAdjustmentFactorFieldTSCode       = "ts_code"
	USAdjustmentFactorFieldTradeDate    = "trade_date"
	USAdjustmentFactorFieldExchange     = "exchange"
	USAdjustmentFactorFieldCumAdjfactor = "cum_adjfactor"
	USAdjustmentFactorFieldClosePrice   = "close_price"
)

// Values accepted by the us_adjfactor API.
var (
	UsAdjustmentFactorFields = []string{
		USAdjustmentFactorFieldTSCode,
		USAdjustmentFactorFieldTradeDate,
		USAdjustmentFactorFieldExchange,
		USAdjustmentFactorFieldCumAdjfactor,
		USAdjustmentFactorFieldClosePrice,
	}
)

// UsAdjustmentFactorAPIName is the name of the us_adjfactor API, it also keys the
// rate limit declared by the API in apiRateLimits.
const UsAdjustmentFactorAPIName = "us_adjfactor"

// USAdjustmentFactorParams holds the input parameters of the us_adjfactor
// API. Every parameter is optional.
type USAdjustmentFactorParams struct {
	// TSCode is the ticker of the US stock.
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
func (p *USAdjustmentFactorParams) validate() error {
	if err := validateDate(UsAdjustmentFactorAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(UsAdjustmentFactorAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(UsAdjustmentFactorAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(UsAdjustmentFactorFields, field) {
			return fmt.Errorf("us_adjfactor: unknown field %q", field)
		}
	}

	return nil
}

// USAdjustmentFactorItem is one row of the us_adjfactor response.
type USAdjustmentFactorItem struct {
	TSCode       string  `json:"ts_code"`
	TradeDate    string  `json:"trade_date"`
	Exchange     string  `json:"exchange"`
	CumAdjfactor float64 `json:"cum_adjfactor"`
	ClosePrice   float64 `json:"close_price"`
}

// USAdjustmentFactorList is a list of us_adjfactor rows.
type USAdjustmentFactorList []*USAdjustmentFactorItem

// USAdjustmentFactor returns the daily adjustment factors of the US stocks.
//
// API: us_adjfactor, see https://tushare.pro/document/2?doc_id=402.
// The API requires a separately granted permission and returns at most 15000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) USAdjustmentFactor(ctx context.Context, params *USAdjustmentFactorParams, opts ...*RequestOption) (USAdjustmentFactorList, error) {
	if params == nil {
		params = &USAdjustmentFactorParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: UsAdjustmentFactorAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USAdjustmentFactorList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
