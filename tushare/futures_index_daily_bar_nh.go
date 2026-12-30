package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_index_daily response.
const (
	FuturesIndexDailyBarNHFieldTSCode    = "ts_code"
	FuturesIndexDailyBarNHFieldTradeDate = "trade_date"
	FuturesIndexDailyBarNHFieldClose     = "close"
	FuturesIndexDailyBarNHFieldOpen      = "open"
	FuturesIndexDailyBarNHFieldHigh      = "high"
	FuturesIndexDailyBarNHFieldLow       = "low"
	FuturesIndexDailyBarNHFieldPreClose  = "pre_close"
	FuturesIndexDailyBarNHFieldChange    = "change"
	FuturesIndexDailyBarNHFieldPctChg    = "pct_chg"
	FuturesIndexDailyBarNHFieldVol       = "vol"
	FuturesIndexDailyBarNHFieldAmount    = "amount"
)

// Values accepted by the fut_index_daily API.
var (
	FuturesIndexDailyBarNHFields = []string{
		FuturesIndexDailyBarNHFieldTSCode,
		FuturesIndexDailyBarNHFieldTradeDate,
		FuturesIndexDailyBarNHFieldClose,
		FuturesIndexDailyBarNHFieldOpen,
		FuturesIndexDailyBarNHFieldHigh,
		FuturesIndexDailyBarNHFieldLow,
		FuturesIndexDailyBarNHFieldPreClose,
		FuturesIndexDailyBarNHFieldChange,
		FuturesIndexDailyBarNHFieldPctChg,
		FuturesIndexDailyBarNHFieldVol,
		FuturesIndexDailyBarNHFieldAmount,
	}
)

// FuturesIndexDailyBarNHAPIName is the name of the fut_index_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FuturesIndexDailyBarNHAPIName = "fut_index_daily"

// FuturesIndexDailyBarNHParams holds the input parameters of the
// fut_index_daily API. Every parameter is optional.
type FuturesIndexDailyBarNHParams struct {
	// TSCode is the TS index code, for example NHCI.NH.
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
func (p *FuturesIndexDailyBarNHParams) validate() error {
	if err := validateDate(FuturesIndexDailyBarNHAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(FuturesIndexDailyBarNHAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FuturesIndexDailyBarNHAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FuturesIndexDailyBarNHFields, field) {
			return fmt.Errorf("fut_index_daily: unknown field %q", field)
		}
	}

	return nil
}

// FuturesIndexDailyBarNHItem is one row of the fut_index_daily response.
type FuturesIndexDailyBarNHItem struct {
	TSCode    string  `json:"ts_code"`
	TradeDate string  `json:"trade_date"`
	Close     float64 `json:"close"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	PreClose  float64 `json:"pre_close"`
	Change    float64 `json:"change"`
	PctChg    float64 `json:"pct_chg"`
	Vol       float64 `json:"vol"`
	Amount    float64 `json:"amount"`
}

// FuturesIndexDailyBarNHList is a list of fut_index_daily rows.
type FuturesIndexDailyBarNHList []*FuturesIndexDailyBarNHItem

// FuturesIndexDailyBarNH returns the daily quotes of the Nanhua futures
// indexes, the code of an index ends with .NH.
//
// API: fut_index_daily, see https://tushare.pro/document/2?doc_id=468.
// The API requires 2000 points and documents neither a row limit nor a
// frequency limit. It documents no limit and offset, so the request is not
// paginated, and it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesIndexDailyBarNH(ctx context.Context, params *FuturesIndexDailyBarNHParams, opts ...*RequestOption) (FuturesIndexDailyBarNHList, error) {
	if params == nil {
		params = &FuturesIndexDailyBarNHParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FuturesIndexDailyBarNHAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesIndexDailyBarNHList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
