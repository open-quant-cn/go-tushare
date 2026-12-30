package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the index_daily response.
const (
	IndexDailyBarFieldTSCode    = "ts_code"
	IndexDailyBarFieldTradeDate = "trade_date"
	IndexDailyBarFieldClose     = "close"
	IndexDailyBarFieldOpen      = "open"
	IndexDailyBarFieldHigh      = "high"
	IndexDailyBarFieldLow       = "low"
	IndexDailyBarFieldPreClose  = "pre_close"
	IndexDailyBarFieldChange    = "change"
	IndexDailyBarFieldPctChg    = "pct_chg"
	IndexDailyBarFieldVol       = "vol"
	IndexDailyBarFieldAmount    = "amount"
)

// Values accepted by the index_daily API.
var IndexDailyBarFields = []string{
	IndexDailyBarFieldTSCode,
	IndexDailyBarFieldTradeDate,
	IndexDailyBarFieldClose,
	IndexDailyBarFieldOpen,
	IndexDailyBarFieldHigh,
	IndexDailyBarFieldLow,
	IndexDailyBarFieldPreClose,
	IndexDailyBarFieldChange,
	IndexDailyBarFieldPctChg,
	IndexDailyBarFieldVol,
	IndexDailyBarFieldAmount,
}

// IndexDailyBarAPIName is the name of the index_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const IndexDailyBarAPIName = "index_daily"

// IndexDailyBarParams holds the input parameters of the index_daily API.
// TSCode is required.
type IndexDailyBarParams struct {
	// TSCode is the TS index code, the API does not document its format, so it is sent as is.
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
func (p *IndexDailyBarParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("index_daily: ts_code is required")
	}
	if err := validateDate(IndexDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(IndexDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(IndexDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(IndexDailyBarFields, field) {
			return fmt.Errorf("index_daily: unknown field %q", field)
		}
	}

	return nil
}

// IndexDailyBarItem is one row of the index_daily response.
type IndexDailyBarItem struct {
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

// IndexDailyBarList is a list of index_daily rows.
type IndexDailyBarList []*IndexDailyBarItem

// DailyBar returns the daily quotes of the indexes, the quotes of the
// industry indexes of Shenwan are not included and the data is updated
// around 18:00 every trading day.
//
// API: index_daily, see https://tushare.pro/document/2?doc_id=95.
// The API requires 2000 points, 5000 points allow a higher frequency it does
// not document. It documents no limit and offset, so the request is not
// paginated, and no requests per minute, so it falls back to the base rate
// limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) DailyBar(ctx context.Context, params *IndexDailyBarParams, opts ...*RequestOption) (IndexDailyBarList, error) {
	if params == nil {
		params = &IndexDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: IndexDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
