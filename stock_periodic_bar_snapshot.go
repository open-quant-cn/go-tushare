package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// StockPeriodicBarSnapshotFreq is the frequency of the periodic bars.
type StockPeriodicBarSnapshotFreq string

const (
	// StockPeriodicBarSnapshotFreqWeek is a weekly bar.
	StockPeriodicBarSnapshotFreqWeek StockPeriodicBarSnapshotFreq = "week"
	// StockPeriodicBarSnapshotFreqMonth is a monthly bar.
	StockPeriodicBarSnapshotFreqMonth StockPeriodicBarSnapshotFreq = "month"
)

// Fields of the stk_weekly_monthly response.
const (
	StockPeriodicBarSnapshotFieldTSCode    = "ts_code"
	StockPeriodicBarSnapshotFieldTradeDate = "trade_date"
	StockPeriodicBarSnapshotFieldEndDate   = "end_date"
	StockPeriodicBarSnapshotFieldFreq      = "freq"
	StockPeriodicBarSnapshotFieldOpen      = "open"
	StockPeriodicBarSnapshotFieldHigh      = "high"
	StockPeriodicBarSnapshotFieldLow       = "low"
	StockPeriodicBarSnapshotFieldClose     = "close"
	StockPeriodicBarSnapshotFieldPreClose  = "pre_close"
	StockPeriodicBarSnapshotFieldVol       = "vol"
	StockPeriodicBarSnapshotFieldAmount    = "amount"
	StockPeriodicBarSnapshotFieldChange    = "change"
	StockPeriodicBarSnapshotFieldPctChg    = "pct_chg"
)

// Frequencies accepted by the stk_weekly_monthly API.
var stockPeriodicBarSnapshotFreqs = []StockPeriodicBarSnapshotFreq{
	StockPeriodicBarSnapshotFreqWeek,
	StockPeriodicBarSnapshotFreqMonth,
}

// Values accepted by the stk_weekly_monthly API.
var stockPeriodicBarSnapshotFields = []string{
	StockPeriodicBarSnapshotFieldTSCode,
	StockPeriodicBarSnapshotFieldTradeDate,
	StockPeriodicBarSnapshotFieldEndDate,
	StockPeriodicBarSnapshotFieldFreq,
	StockPeriodicBarSnapshotFieldOpen,
	StockPeriodicBarSnapshotFieldHigh,
	StockPeriodicBarSnapshotFieldLow,
	StockPeriodicBarSnapshotFieldClose,
	StockPeriodicBarSnapshotFieldPreClose,
	StockPeriodicBarSnapshotFieldVol,
	StockPeriodicBarSnapshotFieldAmount,
	StockPeriodicBarSnapshotFieldChange,
	StockPeriodicBarSnapshotFieldPctChg,
}

// stockPeriodicBarSnapshotAPIName is the name of the stk_weekly_monthly API,
// it also keys the rate limit declared by the API in apiRateLimits.
const stockPeriodicBarSnapshotAPIName = "stk_weekly_monthly"

// StockPeriodicBarSnapshotParams holds the input parameters of the
// stk_weekly_monthly API. Freq is required.
type StockPeriodicBarSnapshotParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the last trading day of the week or the month, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Freq is the frequency of the bars, it is required.
	Freq StockPeriodicBarSnapshotFreq `json:"freq,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockPeriodicBarSnapshotParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stk_weekly_monthly: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockPeriodicBarSnapshotAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockPeriodicBarSnapshotAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockPeriodicBarSnapshotAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.Freq == "" {
		return fmt.Errorf("stk_weekly_monthly: freq is required")
	}
	if !slices.Contains(stockPeriodicBarSnapshotFreqs, p.Freq) {
		return fmt.Errorf("stk_weekly_monthly: invalid freq %q", p.Freq)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockPeriodicBarSnapshotFields, field) {
			return fmt.Errorf("stk_weekly_monthly: unknown field %q", field)
		}
	}

	return nil
}

// StockPeriodicBarSnapshotItem is one row of the stk_weekly_monthly response.
type StockPeriodicBarSnapshotItem struct {
	TSCode    string                       `json:"ts_code"`
	TradeDate string                       `json:"trade_date"`
	EndDate   string                       `json:"end_date"`
	Freq      StockPeriodicBarSnapshotFreq `json:"freq"`
	Open      float64                      `json:"open"`
	High      float64                      `json:"high"`
	Low       float64                      `json:"low"`
	Close     float64                      `json:"close"`
	PreClose  float64                      `json:"pre_close"`
	Vol       float64                      `json:"vol"`
	Amount    float64                      `json:"amount"`
	Change    float64                      `json:"change"`
	PctChg    float64                      `json:"pct_chg"`
}

// StockPeriodicBarSnapshotList is a list of stk_weekly_monthly rows.
type StockPeriodicBarSnapshotList []*StockPeriodicBarSnapshotItem

// PeriodicBarSnapshot returns the unadjusted weekly and monthly quotes of the
// stocks, updated every day. The parameters select the stocks and the trading
// days to fetch, the frequency is required.
//
// API: stk_weekly_monthly, see https://tushare.pro/document/2?doc_id=336.
// The API requires 2000 points and returns at most 6000 rows per call with no
// limit on the total. It documents no limit and offset, so the request is not
// paginated: the whole history is fetched by calling it once per trade_date.
// It documents no frequency limit and falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) PeriodicBarSnapshot(ctx context.Context, params *StockPeriodicBarSnapshotParams, opts ...*RequestOption) (StockPeriodicBarSnapshotList, error) {
	if params == nil {
		params = &StockPeriodicBarSnapshotParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockPeriodicBarSnapshotAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockPeriodicBarSnapshotList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
