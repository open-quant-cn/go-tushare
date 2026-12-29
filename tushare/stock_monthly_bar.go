package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the monthly response.
const (
	StockMonthlyBarFieldTSCode    = "ts_code"
	StockMonthlyBarFieldTradeDate = "trade_date"
	StockMonthlyBarFieldClose     = "close"
	StockMonthlyBarFieldOpen      = "open"
	StockMonthlyBarFieldHigh      = "high"
	StockMonthlyBarFieldLow       = "low"
	StockMonthlyBarFieldPreClose  = "pre_close"
	StockMonthlyBarFieldChange    = "change"
	StockMonthlyBarFieldPctChg    = "pct_chg"
	StockMonthlyBarFieldVol       = "vol"
	StockMonthlyBarFieldAmount    = "amount"
)

// Values accepted by the monthly API.
var stockMonthlyBarFields = []string{
	StockMonthlyBarFieldTSCode,
	StockMonthlyBarFieldTradeDate,
	StockMonthlyBarFieldClose,
	StockMonthlyBarFieldOpen,
	StockMonthlyBarFieldHigh,
	StockMonthlyBarFieldLow,
	StockMonthlyBarFieldPreClose,
	StockMonthlyBarFieldChange,
	StockMonthlyBarFieldPctChg,
	StockMonthlyBarFieldVol,
	StockMonthlyBarFieldAmount,
}

// stockMonthlyBarAPIName is the name of the monthly API, it also keys the rate
// limit declared by the API in apiRateLimits.
const stockMonthlyBarAPIName = "monthly"

// StockMonthlyBarParams holds the input parameters of the monthly API. One of
// TSCode and TradeDate is required.
type StockMonthlyBarParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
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
func (p *StockMonthlyBarParams) validate() error {
	if p.TSCode == "" && p.TradeDate == "" {
		return fmt.Errorf("monthly: ts_code or trade_date is required")
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("monthly: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockMonthlyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockMonthlyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockMonthlyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockMonthlyBarFields, field) {
			return fmt.Errorf("monthly: unknown field %q", field)
		}
	}

	return nil
}

// StockMonthlyBarItem is one row of the monthly response.
type StockMonthlyBarItem struct {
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

// StockMonthlyBarList is a list of monthly rows.
type StockMonthlyBarList []*StockMonthlyBarItem

// MonthlyBar returns the unadjusted monthly quotes of the A shares. The
// parameters select the stocks and the trading days to fetch, one of ts_code
// and trade_date is required.
//
// API: monthly, see https://tushare.pro/document/2?doc_id=145.
// The API requires 2000 points and returns at most 4500 rows per call. It
// documents no limit and offset, so the request is not paginated: the quotes
// of the whole market are fetched by calling it once per trade_date. It
// documents no frequency limit and falls back to the base rate limit of the
// client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) MonthlyBar(ctx context.Context, params *StockMonthlyBarParams, opts ...*RequestOption) (StockMonthlyBarList, error) {
	if params == nil {
		params = &StockMonthlyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockMonthlyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockMonthlyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
