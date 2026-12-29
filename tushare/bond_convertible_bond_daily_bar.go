package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cb_daily response.
const (
	ConvertibleBondDailyBarFieldTSCode       = "ts_code"
	ConvertibleBondDailyBarFieldTradeDate    = "trade_date"
	ConvertibleBondDailyBarFieldPreClose     = "pre_close"
	ConvertibleBondDailyBarFieldOpen         = "open"
	ConvertibleBondDailyBarFieldHigh         = "high"
	ConvertibleBondDailyBarFieldLow          = "low"
	ConvertibleBondDailyBarFieldClose        = "close"
	ConvertibleBondDailyBarFieldChange       = "change"
	ConvertibleBondDailyBarFieldPctChg       = "pct_chg"
	ConvertibleBondDailyBarFieldVol          = "vol"
	ConvertibleBondDailyBarFieldAmount       = "amount"
	ConvertibleBondDailyBarFieldBondValue    = "bond_value"
	ConvertibleBondDailyBarFieldBondOverRate = "bond_over_rate"
	ConvertibleBondDailyBarFieldCbValue      = "cb_value"
	ConvertibleBondDailyBarFieldCbOverRate   = "cb_over_rate"
)

// Values accepted by the cb_daily API.
var convertibleBondDailyBarFields = []string{
	ConvertibleBondDailyBarFieldTSCode,
	ConvertibleBondDailyBarFieldTradeDate,
	ConvertibleBondDailyBarFieldPreClose,
	ConvertibleBondDailyBarFieldOpen,
	ConvertibleBondDailyBarFieldHigh,
	ConvertibleBondDailyBarFieldLow,
	ConvertibleBondDailyBarFieldClose,
	ConvertibleBondDailyBarFieldChange,
	ConvertibleBondDailyBarFieldPctChg,
	ConvertibleBondDailyBarFieldVol,
	ConvertibleBondDailyBarFieldAmount,
	ConvertibleBondDailyBarFieldBondValue,
	ConvertibleBondDailyBarFieldBondOverRate,
	ConvertibleBondDailyBarFieldCbValue,
	ConvertibleBondDailyBarFieldCbOverRate,
}

// convertibleBondDailyBarAPIName is the name of the cb_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const convertibleBondDailyBarAPIName = "cb_daily"

// ConvertibleBondDailyBarParams holds the input parameters of the cb_daily API.
// Every parameter is optional.
type ConvertibleBondDailyBarParams struct {
	// TSCode is the TS code of a convertible bond, a single code or several codes separated by commas.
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
func (p *ConvertibleBondDailyBarParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("cb_daily: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(convertibleBondDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(convertibleBondDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(convertibleBondDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(convertibleBondDailyBarFields, field) {
			return fmt.Errorf("cb_daily: unknown field %q", field)
		}
	}

	return nil
}

// ConvertibleBondDailyBarItem is one row of the cb_daily response.
type ConvertibleBondDailyBarItem struct {
	TSCode       string  `json:"ts_code"`
	TradeDate    string  `json:"trade_date"`
	PreClose     float64 `json:"pre_close"`
	Open         float64 `json:"open"`
	High         float64 `json:"high"`
	Low          float64 `json:"low"`
	Close        float64 `json:"close"`
	Change       float64 `json:"change"`
	PctChg       float64 `json:"pct_chg"`
	Vol          float64 `json:"vol"`
	Amount       float64 `json:"amount"`
	BondValue    float64 `json:"bond_value"`
	BondOverRate float64 `json:"bond_over_rate"`
	CbValue      float64 `json:"cb_value"`
	CbOverRate   float64 `json:"cb_over_rate"`
}

// ConvertibleBondDailyBarList is a list of cb_daily rows.
type ConvertibleBondDailyBarList []*ConvertibleBondDailyBarItem

// ConvertibleBondDailyBar returns the daily quotes of the convertible bonds.
//
// API: cb_daily, see https://tushare.pro/document/2?doc_id=187.
// The API requires 2000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) ConvertibleBondDailyBar(ctx context.Context, params *ConvertibleBondDailyBarParams, opts ...*RequestOption) (ConvertibleBondDailyBarList, error) {
	if params == nil {
		params = &ConvertibleBondDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: convertibleBondDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(ConvertibleBondDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
