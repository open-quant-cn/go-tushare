package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the weekly response.
const (
	StockWeeklyBarFieldTSCode    = "ts_code"
	StockWeeklyBarFieldTradeDate = "trade_date"
	StockWeeklyBarFieldClose     = "close"
	StockWeeklyBarFieldOpen      = "open"
	StockWeeklyBarFieldHigh      = "high"
	StockWeeklyBarFieldLow       = "low"
	StockWeeklyBarFieldPreClose  = "pre_close"
	StockWeeklyBarFieldChange    = "change"
	StockWeeklyBarFieldPctChg    = "pct_chg"
	StockWeeklyBarFieldVol       = "vol"
	StockWeeklyBarFieldAmount    = "amount"
)

// Values accepted by the weekly API.
var StockWeeklyBarFields = []string{
	StockWeeklyBarFieldTSCode,
	StockWeeklyBarFieldTradeDate,
	StockWeeklyBarFieldClose,
	StockWeeklyBarFieldOpen,
	StockWeeklyBarFieldHigh,
	StockWeeklyBarFieldLow,
	StockWeeklyBarFieldPreClose,
	StockWeeklyBarFieldChange,
	StockWeeklyBarFieldPctChg,
	StockWeeklyBarFieldVol,
	StockWeeklyBarFieldAmount,
}

// StockWeeklyBarAPIName is the name of the weekly API, it also keys the rate
// limit declared by the API in apiRateLimits.
const StockWeeklyBarAPIName = "weekly"

// StockWeeklyBarParams holds the input parameters of the weekly API. One of
// TSCode and TradeDate is required.
type StockWeeklyBarParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the last trading day of the week, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockWeeklyBarParams) validate() error {
	if p.TSCode == "" && p.TradeDate == "" {
		return fmt.Errorf("weekly: ts_code or trade_date is required")
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("weekly: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockWeeklyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockWeeklyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockWeeklyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockWeeklyBarFields, field) {
			return fmt.Errorf("weekly: unknown field %q", field)
		}
	}

	return nil
}

// StockWeeklyBarItem is one row of the weekly response.
type StockWeeklyBarItem struct {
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

// StockWeeklyBarList is a list of weekly rows.
type StockWeeklyBarList []*StockWeeklyBarItem

// WeeklyBar returns the unadjusted weekly quotes of the A shares, updated on
// the last trading day of every week. The parameters select the stocks and the
// trading days to fetch, one of ts_code and trade_date is required.
//
// API: weekly, see https://tushare.pro/document/2?doc_id=144.
// The API requires 2000 points and returns at most 6000 rows per call. It
// documents no limit and offset, so the request is not paginated: the quotes
// of the whole market are fetched by calling it once per trade_date, as the
// API documentation recommends. It documents no frequency limit and falls back
// to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) WeeklyBar(ctx context.Context, params *StockWeeklyBarParams, opts ...*RequestOption) (StockWeeklyBarList, error) {
	if params == nil {
		params = &StockWeeklyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockWeeklyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockWeeklyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
