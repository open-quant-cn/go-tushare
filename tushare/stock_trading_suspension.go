package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// StockTradingSuspensionType is the type of a trading suspension.
type StockTradingSuspensionType string

const (
	// StockTradingSuspensionTypeSuspend is a suspended stock.
	StockTradingSuspensionTypeSuspend StockTradingSuspensionType = "S"
	// StockTradingSuspensionTypeResume is a resumed stock.
	StockTradingSuspensionTypeResume StockTradingSuspensionType = "R"
)

// Fields of the suspend_d response.
const (
	StockTradingSuspensionFieldTSCode        = "ts_code"
	StockTradingSuspensionFieldTradeDate     = "trade_date"
	StockTradingSuspensionFieldSuspendTiming = "suspend_timing"
	StockTradingSuspensionFieldSuspendType   = "suspend_type"
)

// Values accepted by the suspend_d API.
var (
	StockTradingSuspensionTypes = []StockTradingSuspensionType{
		StockTradingSuspensionTypeSuspend,
		StockTradingSuspensionTypeResume,
	}
	StockTradingSuspensionFields = []string{
		StockTradingSuspensionFieldTSCode,
		StockTradingSuspensionFieldTradeDate,
		StockTradingSuspensionFieldSuspendTiming,
		StockTradingSuspensionFieldSuspendType,
	}
)

// StockTradingSuspensionAPIName is the name of the suspend_d API, it also keys
// the rate limit declared by the API in apiRateLimits.
const StockTradingSuspensionAPIName = "suspend_d"

// stockTradingSuspensionMinDate is the first date the API has data for, earlier
// history cannot be fetched.
const stockTradingSuspensionMinDate = "20000103"

// StockTradingSuspensionParams holds the input parameters of the suspend_d
// API.
type StockTradingSuspensionParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// SuspendType selects the suspended or the resumed stocks, both are
	// returned when empty.
	SuspendType StockTradingSuspensionType `json:"suspend_type,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validateTradingSuspensionDate checks that a date parameter of the API is
// empty, a real date formatted as YYYYMMDD and not earlier than the first
// date the API has data for.
func validateTradingSuspensionDate(name, value string) error {
	if err := validateDate(StockTradingSuspensionAPIName, name, value); err != nil {
		return err
	}
	if value != "" && value < stockTradingSuspensionMinDate {
		return fmt.Errorf("suspend_d: %s %q is earlier than %s", name, value, stockTradingSuspensionMinDate)
	}

	return nil
}

// validate checks the parameters against the values accepted by the API.
func (p *StockTradingSuspensionParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("suspend_d: invalid ts_code %q", p.TSCode)
	}
	if err := validateTradingSuspensionDate("trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateTradingSuspensionDate("start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateTradingSuspensionDate("end_date", p.EndDate); err != nil {
		return err
	}
	if p.SuspendType != "" && !slices.Contains(StockTradingSuspensionTypes, p.SuspendType) {
		return fmt.Errorf("suspend_d: invalid suspend_type %q", p.SuspendType)
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockTradingSuspensionFields, field) {
			return fmt.Errorf("suspend_d: unknown field %q", field)
		}
	}

	return nil
}

// StockTradingSuspensionItem is one row of the suspend_d response.
type StockTradingSuspensionItem struct {
	TSCode        string                     `json:"ts_code"`
	TradeDate     string                     `json:"trade_date"`
	SuspendTiming string                     `json:"suspend_timing"`
	SuspendType   StockTradingSuspensionType `json:"suspend_type"`
}

// StockTradingSuspensionList is a list of suspend_d rows.
type StockTradingSuspensionList []*StockTradingSuspensionItem

// TradingSuspension returns the daily suspension and resumption information of
// the stocks. The parameters select the stocks and the trading days to fetch.
//
// API: suspend_d, see https://tushare.pro/document/2?doc_id=214.
// The API requires 2000 points, returns at most 5000 rows per call and has no
// data before 20000103. It documents no limit and offset, so the request is
// not paginated: the rows beyond that limit are fetched by calling it once per
// trade_date. It documents a higher frequency with 5000 points but no number,
// so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) TradingSuspension(ctx context.Context, params *StockTradingSuspensionParams, opts ...*RequestOption) (StockTradingSuspensionList, error) {
	if params == nil {
		params = &StockTradingSuspensionParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockTradingSuspensionAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockTradingSuspensionList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
