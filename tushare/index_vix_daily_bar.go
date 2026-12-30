package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the vix_index response.
const (
	IndexVIXDailyBarFieldTradeDate = "trade_date"
	IndexVIXDailyBarFieldHigh      = "high"
	IndexVIXDailyBarFieldLow       = "low"
	IndexVIXDailyBarFieldOpen      = "open"
	IndexVIXDailyBarFieldClose     = "close"
	IndexVIXDailyBarFieldPctChange = "pct_change"
)

// Values accepted by the vix_index API.
var IndexVIXDailyBarFields = []string{
	IndexVIXDailyBarFieldTradeDate,
	IndexVIXDailyBarFieldHigh,
	IndexVIXDailyBarFieldLow,
	IndexVIXDailyBarFieldOpen,
	IndexVIXDailyBarFieldClose,
	IndexVIXDailyBarFieldPctChange,
}

// IndexVIXDailyBarAPIName is the name of the vix_index API, it also keys the
// rate limit declared by the API in apiRateLimits.
const IndexVIXDailyBarAPIName = "vix_index"

// IndexVIXDailyBarParams holds the input parameters of the vix_index API.
// Every parameter is optional.
type IndexVIXDailyBarParams struct {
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
func (p *IndexVIXDailyBarParams) validate() error {
	if err := validateDate(IndexVIXDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(IndexVIXDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(IndexVIXDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(IndexVIXDailyBarFields, field) {
			return fmt.Errorf("vix_index: unknown field %q", field)
		}
	}

	return nil
}

// IndexVIXDailyBarItem is one row of the vix_index response.
type IndexVIXDailyBarItem struct {
	TradeDate string `json:"trade_date"`
	High      string `json:"high"`
	Low       string `json:"low"`
	Open      string `json:"open"`
	Close     string `json:"close"`
	PctChange string `json:"pct_change"`
}

// IndexVIXDailyBarList is a list of vix_index rows.
type IndexVIXDailyBarList []*IndexVIXDailyBarItem

// VIXDailyBar returns the daily quotes of the VIX, the volatility index of
// the CBOE that measures the fear of the US market.
//
// API: vix_index, see https://tushare.pro/document/2?doc_id=498.
// The API requires 5000 points and returns at most 300 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) VIXDailyBar(ctx context.Context, params *IndexVIXDailyBarParams, opts ...*RequestOption) (IndexVIXDailyBarList, error) {
	if params == nil {
		params = &IndexVIXDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: IndexVIXDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexVIXDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
