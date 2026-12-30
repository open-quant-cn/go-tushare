package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the factor_value response.
const (
	StockFactorValueFieldFactorName  = "factor_name"
	StockFactorValueFieldTSCode      = "ts_code"
	StockFactorValueFieldTradeDate   = "trade_date"
	StockFactorValueFieldFactorValue = "factor_value"
)

// Values accepted by the factor_value API.
var (
	StockFactorValueFields = []string{
		StockFactorValueFieldFactorName,
		StockFactorValueFieldTSCode,
		StockFactorValueFieldTradeDate,
		StockFactorValueFieldFactorValue,
	}
)

// StockFactorValueAPIName is the name of the factor_value API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockFactorValueAPIName = "factor_value"

// StockFactorValueParams holds the input parameters of the factor_value API.
// TSCode or FactorName is required.
type StockFactorValueParams struct {
	// TSCode is the TS stock code.
	TSCode string `json:"ts_code,omitempty"`
	// FactorName is the name of the factor.
	FactorName string `json:"factor_name,omitempty"`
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
func (p *StockFactorValueParams) validate() error {
	if p.TSCode == "" && p.FactorName == "" {
		return fmt.Errorf("factor_value: ts_code or factor_name is required")
	}
	if err := validateDate(StockFactorValueAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockFactorValueAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockFactorValueAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockFactorValueFields, field) {
			return fmt.Errorf("factor_value: unknown field %q", field)
		}
	}

	return nil
}

// StockFactorValueItem is one row of the factor_value response.
type StockFactorValueItem struct {
	FactorName  string  `json:"factor_name"`
	TSCode      string  `json:"ts_code"`
	TradeDate   string  `json:"trade_date"`
	FactorValue float64 `json:"factor_value"`
}

// StockFactorValueList is a list of factor_value rows.
type StockFactorValueList []*StockFactorValueItem

// FactorValue returns the daily values of the factors of the Tushare factor
// library.
//
// API: factor_value, see https://tushare.pro/document/2?doc_id=490.
// The API requires a separately granted permission and returns at most 6000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// An account with 5000 points can call the API without applying for the
// permission.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) FactorValue(ctx context.Context, params *StockFactorValueParams, opts ...*RequestOption) (StockFactorValueList, error) {
	if params == nil {
		params = &StockFactorValueParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockFactorValueAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockFactorValueList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
