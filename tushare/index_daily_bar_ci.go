package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the ci_daily response.
const (
	IndexDailyBarCIFieldTSCode    = "ts_code"
	IndexDailyBarCIFieldTradeDate = "trade_date"
	IndexDailyBarCIFieldOpen      = "open"
	IndexDailyBarCIFieldLow       = "low"
	IndexDailyBarCIFieldHigh      = "high"
	IndexDailyBarCIFieldClose     = "close"
	IndexDailyBarCIFieldPreClose  = "pre_close"
	IndexDailyBarCIFieldChange    = "change"
	IndexDailyBarCIFieldPctChange = "pct_change"
	IndexDailyBarCIFieldVol       = "vol"
	IndexDailyBarCIFieldAmount    = "amount"
)

// Values accepted by the ci_daily API.
var IndexDailyBarCIFields = []string{
	IndexDailyBarCIFieldTSCode,
	IndexDailyBarCIFieldTradeDate,
	IndexDailyBarCIFieldOpen,
	IndexDailyBarCIFieldLow,
	IndexDailyBarCIFieldHigh,
	IndexDailyBarCIFieldClose,
	IndexDailyBarCIFieldPreClose,
	IndexDailyBarCIFieldChange,
	IndexDailyBarCIFieldPctChange,
	IndexDailyBarCIFieldVol,
	IndexDailyBarCIFieldAmount,
}

// IndexDailyBarCIAPIName is the name of the ci_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const IndexDailyBarCIAPIName = "ci_daily"

// IndexDailyBarCIParams holds the input parameters of the ci_daily API.
// Every parameter is optional.
type IndexDailyBarCIParams struct {
	// TSCode is the code of the industry index of CITIC, the API does not document its format, so it is sent as is.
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
func (p *IndexDailyBarCIParams) validate() error {
	if err := validateDate(IndexDailyBarCIAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(IndexDailyBarCIAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(IndexDailyBarCIAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(IndexDailyBarCIFields, field) {
			return fmt.Errorf("ci_daily: unknown field %q", field)
		}
	}

	return nil
}

// IndexDailyBarCIItem is one row of the ci_daily response.
type IndexDailyBarCIItem struct {
	TSCode    string  `json:"ts_code"`
	TradeDate string  `json:"trade_date"`
	Open      float64 `json:"open"`
	Low       float64 `json:"low"`
	High      float64 `json:"high"`
	Close     float64 `json:"close"`
	PreClose  float64 `json:"pre_close"`
	Change    float64 `json:"change"`
	PctChange float64 `json:"pct_change"`
	Vol       float64 `json:"vol"`
	Amount    float64 `json:"amount"`
}

// IndexDailyBarCIList is a list of ci_daily rows.
type IndexDailyBarCIList []*IndexDailyBarCIItem

// DailyBarCI returns the daily quotes of the industry indexes of CITIC.
//
// API: ci_daily, see https://tushare.pro/document/2?doc_id=308.
// The API requires 5000 points and returns at most 4000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) DailyBarCI(ctx context.Context, params *IndexDailyBarCIParams, opts ...*RequestOption) (IndexDailyBarCIList, error) {
	if params == nil {
		params = &IndexDailyBarCIParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: IndexDailyBarCIAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexDailyBarCIList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
