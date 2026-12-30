package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_etf_daily response.
const (
	FundUSETFDailyBarFieldTSCode        = "ts_code"
	FundUSETFDailyBarFieldTradeDate     = "trade_date"
	FundUSETFDailyBarFieldClose         = "close"
	FundUSETFDailyBarFieldOpen          = "open"
	FundUSETFDailyBarFieldHigh          = "high"
	FundUSETFDailyBarFieldLow           = "low"
	FundUSETFDailyBarFieldPreClose      = "pre_close"
	FundUSETFDailyBarFieldChange        = "change"
	FundUSETFDailyBarFieldPctChange     = "pct_change"
	FundUSETFDailyBarFieldVol           = "vol"
	FundUSETFDailyBarFieldAmount        = "amount"
	FundUSETFDailyBarFieldVwap          = "vwap"
	FundUSETFDailyBarFieldTurnoverRatio = "turnover_ratio"
	FundUSETFDailyBarFieldTotalMv       = "total_mv"
)

// Values accepted by the us_etf_daily API.
var (
	fundUSETFDailyBarFields = []string{
		FundUSETFDailyBarFieldTSCode,
		FundUSETFDailyBarFieldTradeDate,
		FundUSETFDailyBarFieldClose,
		FundUSETFDailyBarFieldOpen,
		FundUSETFDailyBarFieldHigh,
		FundUSETFDailyBarFieldLow,
		FundUSETFDailyBarFieldPreClose,
		FundUSETFDailyBarFieldChange,
		FundUSETFDailyBarFieldPctChange,
		FundUSETFDailyBarFieldVol,
		FundUSETFDailyBarFieldAmount,
		FundUSETFDailyBarFieldVwap,
		FundUSETFDailyBarFieldTurnoverRatio,
		FundUSETFDailyBarFieldTotalMv,
	}
)

// fundUSETFDailyBarAPIName is the name of the us_etf_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundUSETFDailyBarAPIName = "us_etf_daily"

// FundUSETFDailyBarParams holds the input parameters of the us_etf_daily API.
// Every parameter is optional.
type FundUSETFDailyBarParams struct {
	// TSCode is the ticker of the US ETF.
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
func (p *FundUSETFDailyBarParams) validate() error {
	if err := validateDate(fundUSETFDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(fundUSETFDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(fundUSETFDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundUSETFDailyBarFields, field) {
			return fmt.Errorf("us_etf_daily: unknown field %q", field)
		}
	}

	return nil
}

// FundUSETFDailyBarItem is one row of the us_etf_daily response.
type FundUSETFDailyBarItem struct {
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
}

// FundUSETFDailyBarList is a list of us_etf_daily rows.
type FundUSETFDailyBarList []*FundUSETFDailyBarItem

// USETFDailyBar returns the daily quotes of the US ETFs, including part of
// the after hours quotes of the OTC market.
//
// API: us_etf_daily, see https://tushare.pro/document/2?doc_id=506.
// The API requires a separately granted permission and returns at most 6000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The documentation leaves the type of vol open, it is decoded as a float.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) USETFDailyBar(ctx context.Context, params *FundUSETFDailyBarParams, opts ...*RequestOption) (FundUSETFDailyBarList, error) {
	if params == nil {
		params = &FundUSETFDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fundUSETFDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundUSETFDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
