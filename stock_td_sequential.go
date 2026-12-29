package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Fields of the stk_nineturn response.
const (
	StockTDSequentialFieldTSCode       = "ts_code"
	StockTDSequentialFieldTradeDate    = "trade_date"
	StockTDSequentialFieldFreq         = "freq"
	StockTDSequentialFieldOpen         = "open"
	StockTDSequentialFieldHigh         = "high"
	StockTDSequentialFieldLow          = "low"
	StockTDSequentialFieldClose        = "close"
	StockTDSequentialFieldVol          = "vol"
	StockTDSequentialFieldAmount       = "amount"
	StockTDSequentialFieldUpCount      = "up_count"
	StockTDSequentialFieldDownCount    = "down_count"
	StockTDSequentialFieldNineUpTurn   = "nine_up_turn"
	StockTDSequentialFieldNineDownTurn = "nine_down_turn"
)

// Values accepted by the stk_nineturn API.
var stockTDSequentialFields = []string{
	StockTDSequentialFieldTSCode,
	StockTDSequentialFieldTradeDate,
	StockTDSequentialFieldFreq,
	StockTDSequentialFieldOpen,
	StockTDSequentialFieldHigh,
	StockTDSequentialFieldLow,
	StockTDSequentialFieldClose,
	StockTDSequentialFieldVol,
	StockTDSequentialFieldAmount,
	StockTDSequentialFieldUpCount,
	StockTDSequentialFieldDownCount,
	StockTDSequentialFieldNineUpTurn,
	StockTDSequentialFieldNineDownTurn,
}

// stockTDSequentialAPIName is the name of the stk_nineturn API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockTDSequentialAPIName = "stk_nineturn"

// stockTDSequentialDateTimeLayouts are the layouts accepted by the date and
// time parameters of the stk_nineturn API.
var stockTDSequentialDateTimeLayouts = []string{"2006-01-02 15:04:05", "2006-01-02"}

// validateTDSequentialDateTime checks that a date and time parameter of the
// stk_nineturn API is empty or a real date and time, formatted as
// YYYY-MM-DD HH:MM:SS, a date without the time is accepted too.
func validateTDSequentialDateTime(name, value string) error {
	if value == "" {
		return nil
	}
	for _, layout := range stockTDSequentialDateTimeLayouts {
		if _, err := time.Parse(layout, value); err == nil {
			return nil
		}
	}

	return fmt.Errorf("%s: invalid %s %q, expected YYYY-MM-DD HH:MM:SS", stockTDSequentialAPIName, name, value)
}

// StockTDSequentialFreq is the frequency of the nine turn indicator.
type StockTDSequentialFreq string

// Values accepted by the freq parameter of the stk_nineturn API.
const (
	StockTDSequentialFreqDaily StockTDSequentialFreq = "daily"
)

// stockTDSequentialFreqs are the frequencies accepted by the stk_nineturn API.
var stockTDSequentialFreqs = []StockTDSequentialFreq{
	StockTDSequentialFreqDaily,
}

// StockTDSequentialParams holds the input parameters of the stk_nineturn API.
// Every parameter is optional.
type StockTDSequentialParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYY-MM-DD HH:MM:SS.
	TradeDate string `json:"trade_date,omitempty"`
	// Freq selects the frequency of the indicator.
	Freq StockTDSequentialFreq `json:"freq,omitempty"`
	// StartDate is the first day and time of the range, formatted as YYYY-MM-DD HH:MM:SS.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day and time of the range, formatted as YYYY-MM-DD HH:MM:SS.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockTDSequentialParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stk_nineturn: invalid ts_code %q", p.TSCode)
	}
	if err := validateTDSequentialDateTime("trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.Freq != "" && !slices.Contains(stockTDSequentialFreqs, p.Freq) {
		return fmt.Errorf("stk_nineturn: invalid freq %q", p.Freq)
	}
	if err := validateTDSequentialDateTime("start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateTDSequentialDateTime("end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockTDSequentialFields, field) {
			return fmt.Errorf("stk_nineturn: unknown field %q", field)
		}
	}

	return nil
}

// StockTDSequentialItem is one row of the stk_nineturn response.
type StockTDSequentialItem struct {
	TSCode       string                `json:"ts_code"`
	TradeDate    string                `json:"trade_date"`
	Freq         StockTDSequentialFreq `json:"freq"`
	Open         float64               `json:"open"`
	High         float64               `json:"high"`
	Low          float64               `json:"low"`
	Close        float64               `json:"close"`
	Vol          float64               `json:"vol"`
	Amount       float64               `json:"amount"`
	UpCount      float64               `json:"up_count"`
	DownCount    float64               `json:"down_count"`
	NineUpTurn   string                `json:"nine_up_turn"`
	NineDownTurn string                `json:"nine_down_turn"`
}

// StockTDSequentialList is a list of stk_nineturn rows.
type StockTDSequentialList []*StockTDSequentialItem

// TDSequential returns the TD sequential indicator, also known as the nine
// turn, which counts the consecutive days of a trend to spot a reversal. The
// data starts on 20230101 and is updated at 21:00 every day.
//
// API: stk_nineturn, see https://tushare.pro/document/2?doc_id=364.
// The API requires 6000 points and returns at most 10000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) TDSequential(ctx context.Context, params *StockTDSequentialParams, opts ...*RequestOption) (StockTDSequentialList, error) {
	if params == nil {
		params = &StockTDSequentialParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockTDSequentialAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockTDSequentialList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
