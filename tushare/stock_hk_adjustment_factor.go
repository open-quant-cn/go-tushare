package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the hk_adjfactor response.
const (
	HKAdjustmentFactorFieldTSCode       = "ts_code"
	HKAdjustmentFactorFieldTradeDate    = "trade_date"
	HKAdjustmentFactorFieldCumAdjfactor = "cum_adjfactor"
	HKAdjustmentFactorFieldClosePrice   = "close_price"
)

// Values accepted by the hk_adjfactor API.
var (
	HkAdjustmentFactorFields = []string{
		HKAdjustmentFactorFieldTSCode,
		HKAdjustmentFactorFieldTradeDate,
		HKAdjustmentFactorFieldCumAdjfactor,
		HKAdjustmentFactorFieldClosePrice,
	}
)

// HkAdjustmentFactorAPIName is the name of the hk_adjfactor API, it also keys the
// rate limit declared by the API in apiRateLimits.
const HkAdjustmentFactorAPIName = "hk_adjfactor"

// HKAdjustmentFactorParams holds the input parameters of the hk_adjfactor
// API. Every parameter is optional.
type HKAdjustmentFactorParams struct {
	// TSCode is the TS code of the Hong Kong stock.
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
func (p *HKAdjustmentFactorParams) validate() error {
	if err := validateDate(HkAdjustmentFactorAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(HkAdjustmentFactorAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(HkAdjustmentFactorAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(HkAdjustmentFactorFields, field) {
			return fmt.Errorf("hk_adjfactor: unknown field %q", field)
		}
	}

	return nil
}

// HKAdjustmentFactorItem is one row of the hk_adjfactor response.
type HKAdjustmentFactorItem struct {
	TSCode       string  `json:"ts_code"`
	TradeDate    string  `json:"trade_date"`
	CumAdjfactor float64 `json:"cum_adjfactor"`
	ClosePrice   float64 `json:"close_price"`
}

// HKAdjustmentFactorList is a list of hk_adjfactor rows.
type HKAdjustmentFactorList []*HKAdjustmentFactorItem

// HKAdjustmentFactor returns the daily adjustment factors of the Hong Kong
// stocks.
//
// API: hk_adjfactor, see https://tushare.pro/document/2?doc_id=401.
// The API requires a separately granted permission and returns at most 6000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HKAdjustmentFactor(ctx context.Context, params *HKAdjustmentFactorParams, opts ...*RequestOption) (HKAdjustmentFactorList, error) {
	if params == nil {
		params = &HKAdjustmentFactorParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: HkAdjustmentFactorAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(HKAdjustmentFactorList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
