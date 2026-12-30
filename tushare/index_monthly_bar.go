package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the index_monthly response.
const (
	IndexMonthlyBarFieldTSCode    = "ts_code"
	IndexMonthlyBarFieldTradeDate = "trade_date"
	IndexMonthlyBarFieldClose     = "close"
	IndexMonthlyBarFieldOpen      = "open"
	IndexMonthlyBarFieldHigh      = "high"
	IndexMonthlyBarFieldLow       = "low"
	IndexMonthlyBarFieldPreClose  = "pre_close"
	IndexMonthlyBarFieldChange    = "change"
	IndexMonthlyBarFieldPctChg    = "pct_chg"
	IndexMonthlyBarFieldVol       = "vol"
	IndexMonthlyBarFieldAmount    = "amount"
)

// Values accepted by the index_monthly API.
var IndexMonthlyBarFields = []string{
	IndexMonthlyBarFieldTSCode,
	IndexMonthlyBarFieldTradeDate,
	IndexMonthlyBarFieldClose,
	IndexMonthlyBarFieldOpen,
	IndexMonthlyBarFieldHigh,
	IndexMonthlyBarFieldLow,
	IndexMonthlyBarFieldPreClose,
	IndexMonthlyBarFieldChange,
	IndexMonthlyBarFieldPctChg,
	IndexMonthlyBarFieldVol,
	IndexMonthlyBarFieldAmount,
}

// IndexMonthlyBarAPIName is the name of the index_monthly API, it also keys the
// rate limit declared by the API in apiRateLimits.
const IndexMonthlyBarAPIName = "index_monthly"

// IndexMonthlyBarParams holds the input parameters of the index_monthly API.
// Every parameter is optional.
type IndexMonthlyBarParams struct {
	// TSCode is the TS index code, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the last trading day of the month, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexMonthlyBarParams) validate() error {
	if err := validateDate(IndexMonthlyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(IndexMonthlyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(IndexMonthlyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(IndexMonthlyBarFields, field) {
			return fmt.Errorf("index_monthly: unknown field %q", field)
		}
	}

	return nil
}

// IndexMonthlyBarItem is one row of the index_monthly response.
type IndexMonthlyBarItem struct {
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

// IndexMonthlyBarList is a list of index_monthly rows.
type IndexMonthlyBarList []*IndexMonthlyBarItem

// MonthlyBar returns the monthly quotes of the indexes, the data is updated
// once a month.
//
// API: index_monthly, see https://tushare.pro/document/2?doc_id=172.
// The API requires 600 points and returns at most 1000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) MonthlyBar(ctx context.Context, params *IndexMonthlyBarParams, opts ...*RequestOption) (IndexMonthlyBarList, error) {
	if params == nil {
		params = &IndexMonthlyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: IndexMonthlyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexMonthlyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
