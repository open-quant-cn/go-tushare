package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the hk_tradecal response.
const (
	HKTradingCalendarFieldCalDate      = "cal_date"
	HKTradingCalendarFieldIsOpen       = "is_open"
	HKTradingCalendarFieldPretradeDate = "pretrade_date"
)

// Values accepted by the hk_tradecal API.
var hkTradingCalendarFields = []string{
	HKTradingCalendarFieldCalDate,
	HKTradingCalendarFieldIsOpen,
	HKTradingCalendarFieldPretradeDate,
}

// hkTradingCalendarAPIName is the name of the hk_tradecal API, it also keys the
// rate limit declared by the API in apiRateLimits.
const hkTradingCalendarAPIName = "hk_tradecal"

// HKTradingCalendarIsOpen tells whether a day is a trading day of the Hong Kong market.
type HKTradingCalendarIsOpen string

// Values accepted by HKTradingCalendarIsOpen.
const (
	HKTradingCalendarIsOpenClosed  HKTradingCalendarIsOpen = "0"
	HKTradingCalendarIsOpenTrading HKTradingCalendarIsOpen = "1"
)

// hkTradingCalendarIsOpen are the trading statuses accepted by the hk_tradecal API.
var hkTradingCalendarIsOpen = []HKTradingCalendarIsOpen{
	HKTradingCalendarIsOpenClosed,
	HKTradingCalendarIsOpenTrading,
}

// HKTradingCalendarParams holds the input parameters of the hk_tradecal API.
// Every parameter is optional.
type HKTradingCalendarParams struct {
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// IsOpen filters the days on their trading status.
	IsOpen HKTradingCalendarIsOpen `json:"is_open,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *HKTradingCalendarParams) validate() error {
	if err := validateDate(hkTradingCalendarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(hkTradingCalendarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.IsOpen != "" && !slices.Contains(hkTradingCalendarIsOpen, p.IsOpen) {
		return fmt.Errorf("hk_tradecal: invalid is_open %q", p.IsOpen)
	}
	for _, field := range p.Fields {
		if !slices.Contains(hkTradingCalendarFields, field) {
			return fmt.Errorf("hk_tradecal: unknown field %q", field)
		}
	}

	return nil
}

// HKTradingCalendarItem is one row of the hk_tradecal response.
type HKTradingCalendarItem struct {
	CalDate      string `json:"cal_date"`
	IsOpen       int    `json:"is_open"`
	PretradeDate string `json:"pretrade_date"`
}

// HKTradingCalendarList is a list of hk_tradecal rows.
type HKTradingCalendarList []*HKTradingCalendarItem

// HKTradingCalendar returns the trading calendar of the Hong Kong market.
//
// API: hk_tradecal, see https://tushare.pro/document/2?doc_id=250.
// The API requires 2000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HKTradingCalendar(ctx context.Context, params *HKTradingCalendarParams, opts ...*RequestOption) (HKTradingCalendarList, error) {
	if params == nil {
		params = &HKTradingCalendarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: hkTradingCalendarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(HKTradingCalendarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
