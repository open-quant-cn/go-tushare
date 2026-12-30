package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fx_midrate response.
const (
	CNYCentralParityRateFieldTradeDate = "trade_date"
	CNYCentralParityRateFieldTSCode    = "ts_code"
	CNYCentralParityRateFieldMidRate   = "mid_rate"
)

// Values accepted by the fx_midrate API.
var CnyCentralParityRateFields = []string{
	CNYCentralParityRateFieldTradeDate,
	CNYCentralParityRateFieldTSCode,
	CNYCentralParityRateFieldMidRate,
}

// CnyCentralParityRateAPIName is the name of the fx_midrate API, it also keys the
// rate limit declared by the API in apiRateLimits.
const CnyCentralParityRateAPIName = "fx_midrate"

// CNYCentralParityRateParams holds the input parameters of the fx_midrate API.
// Every parameter is optional.
type CNYCentralParityRateParams struct {
	// TradeDate is the day of the rates, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the currency pair, for example CNYUSD for the US dollar.
	TSCode string `json:"ts_code,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *CNYCentralParityRateParams) validate() error {
	if err := validateDate(CnyCentralParityRateAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(CnyCentralParityRateAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(CnyCentralParityRateAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(CnyCentralParityRateFields, field) {
			return fmt.Errorf("fx_midrate: unknown field %q", field)
		}
	}

	return nil
}

// CNYCentralParityRateItem is one row of the fx_midrate response.
type CNYCentralParityRateItem struct {
	TradeDate string  `json:"trade_date"`
	TSCode    string  `json:"ts_code"`
	MidRate   float64 `json:"mid_rate"`
}

// CNYCentralParityRateList is a list of fx_midrate rows.
type CNYCentralParityRateList []*CNYCentralParityRateItem

// CNYCentralParityRate returns the central parity rate of the RMB against the
// foreign currencies, the data starts on 1994-01-01.
//
// API: fx_midrate, see https://tushare.pro/document/2?doc_id=517.
// The API requires 2000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated. It documents
// no requests per minute, so the request falls back to the base rate limit of
// the client.
//
// A direct quote is the foreign currency plus CNY, for example USDCNY in RMB
// per 100 units of the foreign currency, an indirect quote is CNY plus the
// foreign currency, for example CNYMYR.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *ForexAPI) CNYCentralParityRate(ctx context.Context, params *CNYCentralParityRateParams, opts ...*RequestOption) (CNYCentralParityRateList, error) {
	if params == nil {
		params = &CNYCentralParityRateParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: CnyCentralParityRateAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CNYCentralParityRateList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
