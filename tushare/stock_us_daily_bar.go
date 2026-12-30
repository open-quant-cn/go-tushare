package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_daily response.
const (
	USDailyBarFieldTSCode        = "ts_code"
	USDailyBarFieldTradeDate     = "trade_date"
	USDailyBarFieldClose         = "close"
	USDailyBarFieldOpen          = "open"
	USDailyBarFieldHigh          = "high"
	USDailyBarFieldLow           = "low"
	USDailyBarFieldPreClose      = "pre_close"
	USDailyBarFieldChange        = "change"
	USDailyBarFieldPctChange     = "pct_change"
	USDailyBarFieldVol           = "vol"
	USDailyBarFieldAmount        = "amount"
	USDailyBarFieldVwap          = "vwap"
	USDailyBarFieldTurnoverRatio = "turnover_ratio"
	USDailyBarFieldTotalMv       = "total_mv"
	USDailyBarFieldPE            = "pe"
	USDailyBarFieldPB            = "pb"
)

// Values accepted by the us_daily API.
var (
	UsDailyBarFields = []string{
		USDailyBarFieldTSCode,
		USDailyBarFieldTradeDate,
		USDailyBarFieldClose,
		USDailyBarFieldOpen,
		USDailyBarFieldHigh,
		USDailyBarFieldLow,
		USDailyBarFieldPreClose,
		USDailyBarFieldChange,
		USDailyBarFieldPctChange,
		USDailyBarFieldVol,
		USDailyBarFieldAmount,
		USDailyBarFieldVwap,
		USDailyBarFieldTurnoverRatio,
		USDailyBarFieldTotalMv,
		USDailyBarFieldPE,
		USDailyBarFieldPB,
	}
)

// UsDailyBarAPIName is the name of the us_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const UsDailyBarAPIName = "us_daily"

// USDailyBarParams holds the input parameters of the us_daily API. Every
// parameter is optional.
type USDailyBarParams struct {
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
func (p *USDailyBarParams) validate() error {
	if err := validateDate(UsDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(UsDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(UsDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(UsDailyBarFields, field) {
			return fmt.Errorf("us_daily: unknown field %q", field)
		}
	}

	return nil
}

// USDailyBarItem is one row of the us_daily response.
type USDailyBarItem struct {
	TSCode        string  `json:"ts_code"`
	TradeDate     string  `json:"trade_date"`
	Close         float64 `json:"close"`
	Open          float64 `json:"open"`
	High          float64 `json:"high"`
	Low           float64 `json:"low"`
	PreClose      float64 `json:"pre_close"`
	Change        float64 `json:"change"`
	PctChange     float64 `json:"pct_change"`
	Vol           float64 `json:"vol"`
	Amount        float64 `json:"amount"`
	Vwap          float64 `json:"vwap"`
	TurnoverRatio float64 `json:"turnover_ratio"`
	TotalMv       float64 `json:"total_mv"`
	PE            float64 `json:"pe"`
	PB            float64 `json:"pb"`
}

// USDailyBarList is a list of us_daily rows.
type USDailyBarList []*USDailyBarItem

// USDailyBar returns the unadjusted daily quotes of the US stocks, including
// the market and the valuation indicators.
//
// API: us_daily, see https://tushare.pro/document/2?doc_id=254.
// The API requires a separately granted permission and returns at most 6000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The PE and PB fields are updated on the next day.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) USDailyBar(ctx context.Context, params *USDailyBarParams, opts ...*RequestOption) (USDailyBarList, error) {
	if params == nil {
		params = &USDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: UsDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
