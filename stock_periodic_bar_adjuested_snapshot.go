package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// StockPeriodicBarAdjuestedSnapshotFreq is the frequency of the periodic bars.
type StockPeriodicBarAdjuestedSnapshotFreq string

const (
	// StockPeriodicBarAdjuestedSnapshotFreqWeek is a weekly bar.
	StockPeriodicBarAdjuestedSnapshotFreqWeek StockPeriodicBarAdjuestedSnapshotFreq = "week"
	// StockPeriodicBarAdjuestedSnapshotFreqMonth is a monthly bar.
	StockPeriodicBarAdjuestedSnapshotFreqMonth StockPeriodicBarAdjuestedSnapshotFreq = "month"
)

// Fields of the stk_week_month_adj response.
const (
	StockPeriodicBarAdjuestedSnapshotFieldTSCode    = "ts_code"
	StockPeriodicBarAdjuestedSnapshotFieldTradeDate = "trade_date"
	StockPeriodicBarAdjuestedSnapshotFieldEndDate   = "end_date"
	StockPeriodicBarAdjuestedSnapshotFieldFreq      = "freq"
	StockPeriodicBarAdjuestedSnapshotFieldOpen      = "open"
	StockPeriodicBarAdjuestedSnapshotFieldHigh      = "high"
	StockPeriodicBarAdjuestedSnapshotFieldLow       = "low"
	StockPeriodicBarAdjuestedSnapshotFieldClose     = "close"
	StockPeriodicBarAdjuestedSnapshotFieldPreClose  = "pre_close"
	StockPeriodicBarAdjuestedSnapshotFieldOpenQFQ   = "open_qfq"
	StockPeriodicBarAdjuestedSnapshotFieldHighQFQ   = "high_qfq"
	StockPeriodicBarAdjuestedSnapshotFieldLowQFQ    = "low_qfq"
	StockPeriodicBarAdjuestedSnapshotFieldCloseQFQ  = "close_qfq"
	StockPeriodicBarAdjuestedSnapshotFieldOpenHFQ   = "open_hfq"
	StockPeriodicBarAdjuestedSnapshotFieldHighHFQ   = "high_hfq"
	StockPeriodicBarAdjuestedSnapshotFieldLowHFQ    = "low_hfq"
	StockPeriodicBarAdjuestedSnapshotFieldCloseHFQ  = "close_hfq"
	StockPeriodicBarAdjuestedSnapshotFieldVol       = "vol"
	StockPeriodicBarAdjuestedSnapshotFieldAmount    = "amount"
	StockPeriodicBarAdjuestedSnapshotFieldChange    = "change"
	StockPeriodicBarAdjuestedSnapshotFieldPctChg    = "pct_chg"
)

// Frequencies accepted by the stk_week_month_adj API.
var stockPeriodicBarAdjuestedSnapshotFreqs = []StockPeriodicBarAdjuestedSnapshotFreq{
	StockPeriodicBarAdjuestedSnapshotFreqWeek,
	StockPeriodicBarAdjuestedSnapshotFreqMonth,
}

// Values accepted by the stk_week_month_adj API.
var stockPeriodicBarAdjuestedSnapshotFields = []string{
	StockPeriodicBarAdjuestedSnapshotFieldTSCode,
	StockPeriodicBarAdjuestedSnapshotFieldTradeDate,
	StockPeriodicBarAdjuestedSnapshotFieldEndDate,
	StockPeriodicBarAdjuestedSnapshotFieldFreq,
	StockPeriodicBarAdjuestedSnapshotFieldOpen,
	StockPeriodicBarAdjuestedSnapshotFieldHigh,
	StockPeriodicBarAdjuestedSnapshotFieldLow,
	StockPeriodicBarAdjuestedSnapshotFieldClose,
	StockPeriodicBarAdjuestedSnapshotFieldPreClose,
	StockPeriodicBarAdjuestedSnapshotFieldOpenQFQ,
	StockPeriodicBarAdjuestedSnapshotFieldHighQFQ,
	StockPeriodicBarAdjuestedSnapshotFieldLowQFQ,
	StockPeriodicBarAdjuestedSnapshotFieldCloseQFQ,
	StockPeriodicBarAdjuestedSnapshotFieldOpenHFQ,
	StockPeriodicBarAdjuestedSnapshotFieldHighHFQ,
	StockPeriodicBarAdjuestedSnapshotFieldLowHFQ,
	StockPeriodicBarAdjuestedSnapshotFieldCloseHFQ,
	StockPeriodicBarAdjuestedSnapshotFieldVol,
	StockPeriodicBarAdjuestedSnapshotFieldAmount,
	StockPeriodicBarAdjuestedSnapshotFieldChange,
	StockPeriodicBarAdjuestedSnapshotFieldPctChg,
}

// stockPeriodicBarAdjuestedSnapshotAPIName is the name of the
// stk_week_month_adj API, it also keys the rate limit declared by the API in
// apiRateLimits.
const stockPeriodicBarAdjuestedSnapshotAPIName = "stk_week_month_adj"

// StockPeriodicBarAdjuestedSnapshotParams holds the input parameters of the
// stk_week_month_adj API. Freq is required.
type StockPeriodicBarAdjuestedSnapshotParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the last trading day of the week or the month, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Freq is the frequency of the bars, it is required.
	Freq StockPeriodicBarAdjuestedSnapshotFreq `json:"freq,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockPeriodicBarAdjuestedSnapshotParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stk_week_month_adj: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockPeriodicBarAdjuestedSnapshotAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockPeriodicBarAdjuestedSnapshotAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockPeriodicBarAdjuestedSnapshotAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.Freq == "" {
		return fmt.Errorf("stk_week_month_adj: freq is required")
	}
	if !slices.Contains(stockPeriodicBarAdjuestedSnapshotFreqs, p.Freq) {
		return fmt.Errorf("stk_week_month_adj: invalid freq %q", p.Freq)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockPeriodicBarAdjuestedSnapshotFields, field) {
			return fmt.Errorf("stk_week_month_adj: unknown field %q", field)
		}
	}

	return nil
}

// StockPeriodicBarAdjuestedSnapshotItem is one row of the stk_week_month_adj
// response.
type StockPeriodicBarAdjuestedSnapshotItem struct {
	TSCode    string                                `json:"ts_code"`
	TradeDate string                                `json:"trade_date"`
	EndDate   string                                `json:"end_date"`
	Freq      StockPeriodicBarAdjuestedSnapshotFreq `json:"freq"`
	Open      float64                               `json:"open"`
	High      float64                               `json:"high"`
	Low       float64                               `json:"low"`
	Close     float64                               `json:"close"`
	PreClose  float64                               `json:"pre_close"`
	OpenQFQ   float64                               `json:"open_qfq"`
	HighQFQ   float64                               `json:"high_qfq"`
	LowQFQ    float64                               `json:"low_qfq"`
	CloseQFQ  float64                               `json:"close_qfq"`
	OpenHFQ   float64                               `json:"open_hfq"`
	HighHFQ   float64                               `json:"high_hfq"`
	LowHFQ    float64                               `json:"low_hfq"`
	CloseHFQ  float64                               `json:"close_hfq"`
	Vol       float64                               `json:"vol"`
	Amount    float64                               `json:"amount"`
	Change    float64                               `json:"change"`
	PctChg    float64                               `json:"pct_chg"`
}

// StockPeriodicBarAdjuestedSnapshotList is a list of stk_week_month_adj rows.
type StockPeriodicBarAdjuestedSnapshotList []*StockPeriodicBarAdjuestedSnapshotItem

// PeriodicBarAdjuestedSnapshot returns the adjusted weekly and monthly quotes
// of the stocks, updated every day. The parameters select the stocks and the
// trading days to fetch, the frequency is required.
//
// API: stk_week_month_adj, see https://tushare.pro/document/2?doc_id=365.
// The API requires 2000 points and returns at most 6000 rows per call with no
// limit on the total. It documents no limit and offset, so the request is not
// paginated: the whole history is fetched by calling it once per trade_date.
// It documents no frequency limit and falls back to the base rate limit of
// the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) PeriodicBarAdjuestedSnapshot(ctx context.Context, params *StockPeriodicBarAdjuestedSnapshotParams, opts ...*RequestOption) (StockPeriodicBarAdjuestedSnapshotList, error) {
	if params == nil {
		params = &StockPeriodicBarAdjuestedSnapshotParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockPeriodicBarAdjuestedSnapshotAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockPeriodicBarAdjuestedSnapshotList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
