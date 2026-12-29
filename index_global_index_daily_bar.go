package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the index_global response.
const (
	IndexGlobalIndexDailyBarFieldTSCode    = "ts_code"
	IndexGlobalIndexDailyBarFieldTradeDate = "trade_date"
	IndexGlobalIndexDailyBarFieldOpen      = "open"
	IndexGlobalIndexDailyBarFieldClose     = "close"
	IndexGlobalIndexDailyBarFieldHigh      = "high"
	IndexGlobalIndexDailyBarFieldLow       = "low"
	IndexGlobalIndexDailyBarFieldPreClose  = "pre_close"
	IndexGlobalIndexDailyBarFieldChange    = "change"
	IndexGlobalIndexDailyBarFieldPctChg    = "pct_chg"
	IndexGlobalIndexDailyBarFieldSwing     = "swing"
	IndexGlobalIndexDailyBarFieldVol       = "vol"
	IndexGlobalIndexDailyBarFieldAmount    = "amount"
)

// Values accepted by the index_global API.
var indexGlobalIndexDailyBarFields = []string{
	IndexGlobalIndexDailyBarFieldTSCode,
	IndexGlobalIndexDailyBarFieldTradeDate,
	IndexGlobalIndexDailyBarFieldOpen,
	IndexGlobalIndexDailyBarFieldClose,
	IndexGlobalIndexDailyBarFieldHigh,
	IndexGlobalIndexDailyBarFieldLow,
	IndexGlobalIndexDailyBarFieldPreClose,
	IndexGlobalIndexDailyBarFieldChange,
	IndexGlobalIndexDailyBarFieldPctChg,
	IndexGlobalIndexDailyBarFieldSwing,
	IndexGlobalIndexDailyBarFieldVol,
	IndexGlobalIndexDailyBarFieldAmount,
}

// indexGlobalIndexDailyBarAPIName is the name of the index_global API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexGlobalIndexDailyBarAPIName = "index_global"

// IndexGlobalIndexDailyBarParams holds the input parameters of the index_global API.
// Every parameter is optional.
type IndexGlobalIndexDailyBarParams struct {
	// TSCode is the code of an international index, for example XIN9, the API does not document its format, so it is sent as is.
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
func (p *IndexGlobalIndexDailyBarParams) validate() error {
	if err := validateDate(indexGlobalIndexDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(indexGlobalIndexDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(indexGlobalIndexDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexGlobalIndexDailyBarFields, field) {
			return fmt.Errorf("index_global: unknown field %q", field)
		}
	}

	return nil
}

// IndexGlobalIndexDailyBarItem is one row of the index_global response.
type IndexGlobalIndexDailyBarItem struct {
	TSCode    string  `json:"ts_code"`
	TradeDate string  `json:"trade_date"`
	Open      float64 `json:"open"`
	Close     float64 `json:"close"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	PreClose  float64 `json:"pre_close"`
	Change    float64 `json:"change"`
	PctChg    float64 `json:"pct_chg"`
	Swing     float64 `json:"swing"`
	Vol       float64 `json:"vol"`
	Amount    float64 `json:"amount"`
}

// IndexGlobalIndexDailyBarList is a list of index_global rows.
type IndexGlobalIndexDailyBarList []*IndexGlobalIndexDailyBarItem

// GlobalIndexDailyBar returns the daily quotes of the main international
// indexes.
//
// API: index_global, see https://tushare.pro/document/2?doc_id=211.
// The API requires 6000 points and returns at most 4000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) GlobalIndexDailyBar(ctx context.Context, params *IndexGlobalIndexDailyBarParams, opts ...*RequestOption) (IndexGlobalIndexDailyBarList, error) {
	if params == nil {
		params = &IndexGlobalIndexDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexGlobalIndexDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexGlobalIndexDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
