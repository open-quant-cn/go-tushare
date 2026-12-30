package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the index_weekly response.
const (
	IndexWeeklyBarFieldTSCode    = "ts_code"
	IndexWeeklyBarFieldTradeDate = "trade_date"
	IndexWeeklyBarFieldClose     = "close"
	IndexWeeklyBarFieldOpen      = "open"
	IndexWeeklyBarFieldHigh      = "high"
	IndexWeeklyBarFieldLow       = "low"
	IndexWeeklyBarFieldPreClose  = "pre_close"
	IndexWeeklyBarFieldChange    = "change"
	IndexWeeklyBarFieldPctChg    = "pct_chg"
	IndexWeeklyBarFieldVol       = "vol"
	IndexWeeklyBarFieldAmount    = "amount"
)

// Values accepted by the index_weekly API.
var IndexWeeklyBarFields = []string{
	IndexWeeklyBarFieldTSCode,
	IndexWeeklyBarFieldTradeDate,
	IndexWeeklyBarFieldClose,
	IndexWeeklyBarFieldOpen,
	IndexWeeklyBarFieldHigh,
	IndexWeeklyBarFieldLow,
	IndexWeeklyBarFieldPreClose,
	IndexWeeklyBarFieldChange,
	IndexWeeklyBarFieldPctChg,
	IndexWeeklyBarFieldVol,
	IndexWeeklyBarFieldAmount,
}

// IndexWeeklyBarAPIName is the name of the index_weekly API, it also keys the
// rate limit declared by the API in apiRateLimits.
const IndexWeeklyBarAPIName = "index_weekly"

// IndexWeeklyBarParams holds the input parameters of the index_weekly API.
// Every parameter is optional.
type IndexWeeklyBarParams struct {
	// TSCode is the TS index code, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the last trading day of the week, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexWeeklyBarParams) validate() error {
	if err := validateDate(IndexWeeklyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(IndexWeeklyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(IndexWeeklyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(IndexWeeklyBarFields, field) {
			return fmt.Errorf("index_weekly: unknown field %q", field)
		}
	}

	return nil
}

// IndexWeeklyBarItem is one row of the index_weekly response.
type IndexWeeklyBarItem struct {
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

// IndexWeeklyBarList is a list of index_weekly rows.
type IndexWeeklyBarList []*IndexWeeklyBarItem

// WeeklyBar returns the weekly quotes of the indexes.
//
// API: index_weekly, see https://tushare.pro/document/2?doc_id=171.
// The API requires 600 points and returns at most 1000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) WeeklyBar(ctx context.Context, params *IndexWeeklyBarParams, opts ...*RequestOption) (IndexWeeklyBarList, error) {
	if params == nil {
		params = &IndexWeeklyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: IndexWeeklyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexWeeklyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
