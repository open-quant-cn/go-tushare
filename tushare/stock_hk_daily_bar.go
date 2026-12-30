package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the hk_daily response.
const (
	HKDailyBarFieldTSCode    = "ts_code"
	HKDailyBarFieldTradeDate = "trade_date"
	HKDailyBarFieldOpen      = "open"
	HKDailyBarFieldHigh      = "high"
	HKDailyBarFieldLow       = "low"
	HKDailyBarFieldClose     = "close"
	HKDailyBarFieldPreClose  = "pre_close"
	HKDailyBarFieldChange    = "change"
	HKDailyBarFieldPctChg    = "pct_chg"
	HKDailyBarFieldVol       = "vol"
	HKDailyBarFieldAmount    = "amount"
)

// Values accepted by the hk_daily API.
var (
	hkDailyBarFields = []string{
		HKDailyBarFieldTSCode,
		HKDailyBarFieldTradeDate,
		HKDailyBarFieldOpen,
		HKDailyBarFieldHigh,
		HKDailyBarFieldLow,
		HKDailyBarFieldClose,
		HKDailyBarFieldPreClose,
		HKDailyBarFieldChange,
		HKDailyBarFieldPctChg,
		HKDailyBarFieldVol,
		HKDailyBarFieldAmount,
	}
)

// hkDailyBarAPIName is the name of the hk_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const hkDailyBarAPIName = "hk_daily"

// HKDailyBarParams holds the input parameters of the hk_daily API. Every
// parameter is optional.
type HKDailyBarParams struct {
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
func (p *HKDailyBarParams) validate() error {
	if err := validateDate(hkDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(hkDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(hkDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(hkDailyBarFields, field) {
			return fmt.Errorf("hk_daily: unknown field %q", field)
		}
	}

	return nil
}

// HKDailyBarItem is one row of the hk_daily response.
type HKDailyBarItem struct {
	TSCode    string  `json:"ts_code"`
	TradeDate string  `json:"trade_date"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	PreClose  float64 `json:"pre_close"`
	Change    float64 `json:"change"`
	PctChg    float64 `json:"pct_chg"`
	Vol       float64 `json:"vol"`
	Amount    float64 `json:"amount"`
}

// HKDailyBarList is a list of hk_daily rows.
type HKDailyBarList []*HKDailyBarItem

// HKDailyBar returns the unadjusted daily quotes of the Hong Kong stocks.
//
// API: hk_daily, see https://tushare.pro/document/2?doc_id=192.
// The API requires a separately granted permission and returns at most 5000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HKDailyBar(ctx context.Context, params *HKDailyBarParams, opts ...*RequestOption) (HKDailyBarList, error) {
	if params == nil {
		params = &HKDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: hkDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(HKDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
