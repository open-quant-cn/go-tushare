package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the hk_mins response.
const (
	HKMinuteBarFieldTSCode    = "ts_code"
	HKMinuteBarFieldTradeTime = "trade_time"
	HKMinuteBarFieldOpen      = "open"
	HKMinuteBarFieldClose     = "close"
	HKMinuteBarFieldHigh      = "high"
	HKMinuteBarFieldLow       = "low"
	HKMinuteBarFieldVol       = "vol"
	HKMinuteBarFieldAmount    = "amount"
)

// Values accepted by the hk_mins API.
var (
	HkMinuteBarFields = []string{
		HKMinuteBarFieldTSCode,
		HKMinuteBarFieldTradeTime,
		HKMinuteBarFieldOpen,
		HKMinuteBarFieldClose,
		HKMinuteBarFieldHigh,
		HKMinuteBarFieldLow,
		HKMinuteBarFieldVol,
		HKMinuteBarFieldAmount,
	}
)

// HkMinuteBarAPIName is the name of the hk_mins API, it also keys the
// rate limit declared by the API in apiRateLimits.
const HkMinuteBarAPIName = "hk_mins"

// HKMinuteBarParams holds the input parameters of the hk_mins API. TSCode and
// Freq are required.
type HKMinuteBarParams struct {
	// TSCode is the TS code of the Hong Kong stock.
	TSCode string `json:"ts_code,omitempty"`
	// Freq is the frequency of the bars.
	Freq MinuteBarFreq `json:"freq,omitempty"`
	// StartDate is the first moment of the range, formatted as YYYY-MM-DD
	// HH:MM:SS.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last moment of the range, formatted as YYYY-MM-DD HH:MM:SS.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *HKMinuteBarParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("hk_mins: ts_code is required")
	}
	if p.Freq == "" {
		return fmt.Errorf("hk_mins: freq is required")
	}
	if !slices.Contains(MinuteBarFreqs, p.Freq) {
		return fmt.Errorf("hk_mins: invalid freq %q", p.Freq)
	}
	if err := validateDateTime(HkMinuteBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDateTime(HkMinuteBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(HkMinuteBarFields, field) {
			return fmt.Errorf("hk_mins: unknown field %q", field)
		}
	}

	return nil
}

// HKMinuteBarItem is one row of the hk_mins response.
type HKMinuteBarItem struct {
	TSCode    string  `json:"ts_code"`
	TradeTime string  `json:"trade_time"`
	Open      float64 `json:"open"`
	Close     float64 `json:"close"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Vol       int     `json:"vol"`
	Amount    float64 `json:"amount"`
}

// HKMinuteBarList is a list of hk_mins rows.
type HKMinuteBarList []*HKMinuteBarItem

// HKMinuteBar returns the historical minute bars of a Hong Kong stock.
//
// API: hk_mins, see https://tushare.pro/document/2?doc_id=304.
// The API requires a separately granted permission and returns at most 8000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HKMinuteBar(ctx context.Context, params *HKMinuteBarParams, opts ...*RequestOption) (HKMinuteBarList, error) {
	if params == nil {
		params = &HKMinuteBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: HkMinuteBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(HKMinuteBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
