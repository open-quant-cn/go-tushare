package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_daily response.
const (
	FundETFDailyBarFieldTSCode    = "ts_code"
	FundETFDailyBarFieldTradeDate = "trade_date"
	FundETFDailyBarFieldOpen      = "open"
	FundETFDailyBarFieldHigh      = "high"
	FundETFDailyBarFieldLow       = "low"
	FundETFDailyBarFieldClose     = "close"
	FundETFDailyBarFieldPreClose  = "pre_close"
	FundETFDailyBarFieldChange    = "change"
	FundETFDailyBarFieldPctChg    = "pct_chg"
	FundETFDailyBarFieldVol       = "vol"
	FundETFDailyBarFieldAmount    = "amount"
)

// Values accepted by the fund_daily API.
var fundETFDailyBarFields = []string{
	FundETFDailyBarFieldTSCode,
	FundETFDailyBarFieldTradeDate,
	FundETFDailyBarFieldOpen,
	FundETFDailyBarFieldHigh,
	FundETFDailyBarFieldLow,
	FundETFDailyBarFieldClose,
	FundETFDailyBarFieldPreClose,
	FundETFDailyBarFieldChange,
	FundETFDailyBarFieldPctChg,
	FundETFDailyBarFieldVol,
	FundETFDailyBarFieldAmount,
}

// fundETFDailyBarAPIName is the name of the fund_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundETFDailyBarAPIName = "fund_daily"

// FundETFDailyBarParams holds the input parameters of the fund_daily API.
// Every parameter is optional.
type FundETFDailyBarParams struct {
	// TSCode is the TS fund code, a single code or several codes separated by commas.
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
func (p *FundETFDailyBarParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("fund_daily: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(fundETFDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(fundETFDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(fundETFDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundETFDailyBarFields, field) {
			return fmt.Errorf("fund_daily: unknown field %q", field)
		}
	}

	return nil
}

// FundETFDailyBarItem is one row of the fund_daily response.
type FundETFDailyBarItem struct {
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

// FundETFDailyBarList is a list of fund_daily rows.
type FundETFDailyBarList []*FundETFDailyBarItem

// ETFDailyBar returns the daily quotes of the ETFs, the data starts on
// 2000-01-03 and is updated after the close of every trading day.
//
// API: fund_daily, see https://tushare.pro/document/2?doc_id=127.
// The API requires 5000 points, 8000 points allow a higher frequency it does
// not document. It returns at most 5000 rows per request. It documents no
// limit and offset, so the request is not paginated, and no requests per
// minute, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFDailyBar(ctx context.Context, params *FundETFDailyBarParams, opts ...*RequestOption) (FundETFDailyBarList, error) {
	if params == nil {
		params = &FundETFDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fundETFDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
