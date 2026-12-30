package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_tradecal response.
const (
	USTradingCalendarFieldCalDate      = "cal_date"
	USTradingCalendarFieldIsOpen       = "is_open"
	USTradingCalendarFieldPretradeDate = "pretrade_date"
)

// Values accepted by the us_tradecal API.
var UsTradingCalendarFields = []string{
	USTradingCalendarFieldCalDate,
	USTradingCalendarFieldIsOpen,
	USTradingCalendarFieldPretradeDate,
}

// UsTradingCalendarAPIName is the name of the us_tradecal API, it also keys the
// rate limit declared by the API in apiRateLimits.
const UsTradingCalendarAPIName = "us_tradecal"

// USTradingCalendarIsOpen tells whether a day is a trading day of the US market.
type USTradingCalendarIsOpen string

// Values accepted by USTradingCalendarIsOpen.
const (
	USTradingCalendarIsOpenClosed  USTradingCalendarIsOpen = "0"
	USTradingCalendarIsOpenTrading USTradingCalendarIsOpen = "1"
)

// UsTradingCalendarIsOpen are the trading statuses accepted by the us_tradecal API.
var UsTradingCalendarIsOpen = []USTradingCalendarIsOpen{
	USTradingCalendarIsOpenClosed,
	USTradingCalendarIsOpenTrading,
}

// USTradingCalendarParams holds the input parameters of the us_tradecal API.
// Every parameter is optional.
type USTradingCalendarParams struct {
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// IsOpen filters the days on their trading status.
	IsOpen USTradingCalendarIsOpen `json:"is_open,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *USTradingCalendarParams) validate() error {
	if err := validateDate(UsTradingCalendarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(UsTradingCalendarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.IsOpen != "" && !slices.Contains(UsTradingCalendarIsOpen, p.IsOpen) {
		return fmt.Errorf("us_tradecal: invalid is_open %q", p.IsOpen)
	}
	for _, field := range p.Fields {
		if !slices.Contains(UsTradingCalendarFields, field) {
			return fmt.Errorf("us_tradecal: unknown field %q", field)
		}
	}

	return nil
}

// USTradingCalendarItem is one row of the us_tradecal response.
type USTradingCalendarItem struct {
	CalDate      string `json:"cal_date"`
	IsOpen       int    `json:"is_open"`
	PretradeDate string `json:"pretrade_date"`
}

// USTradingCalendarList is a list of us_tradecal rows.
type USTradingCalendarList []*USTradingCalendarItem

// USTradingCalendar returns the trading calendar of the US market.
//
// API: us_tradecal, see https://tushare.pro/document/2?doc_id=253.
// The API requires 5000 points and returns at most 6000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) USTradingCalendar(ctx context.Context, params *USTradingCalendarParams, opts ...*RequestOption) (USTradingCalendarList, error) {
	if params == nil {
		params = &USTradingCalendarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: UsTradingCalendarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USTradingCalendarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
