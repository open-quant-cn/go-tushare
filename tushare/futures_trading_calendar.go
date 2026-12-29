package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_trade_cal response.
const (
	FuturesTradingCalendarFieldExchange     = "exchange"
	FuturesTradingCalendarFieldCalDate      = "cal_date"
	FuturesTradingCalendarFieldIsOpen       = "is_open"
	FuturesTradingCalendarFieldPretradeDate = "pretrade_date"
)

// Values accepted by the fut_trade_cal API.
var (
	futuresTradingCalendarExchanges    = []Exchange{ExchangeSHFE, ExchangeDCE, ExchangeCFFEX, ExchangeCZCE, ExchangeINE}
	futuresTradingCalendarIsOpenValues = []FuturesTradingCalendarIsOpen{
		FuturesTradingCalendarIsOpenClosed,
		FuturesTradingCalendarIsOpenTrading,
	}
	futuresTradingCalendarFields = []string{
		FuturesTradingCalendarFieldExchange,
		FuturesTradingCalendarFieldCalDate,
		FuturesTradingCalendarFieldIsOpen,
		FuturesTradingCalendarFieldPretradeDate,
	}
)

// futuresTradingCalendarAPIName is the name of the fut_trade_cal API, it also keys the
// rate limit declared by the API in apiRateLimits.
const futuresTradingCalendarAPIName = "fut_trade_cal"

// FuturesTradingCalendarIsOpen tells whether a day is a trading day, the API
// documents it as an integer.
type FuturesTradingCalendarIsOpen int

// Values accepted by FuturesTradingCalendarIsOpen.
const (
	// FuturesTradingCalendarIsOpenClosed is a day the exchange is closed.
	FuturesTradingCalendarIsOpenClosed FuturesTradingCalendarIsOpen = 0
	// FuturesTradingCalendarIsOpenTrading is a trading day.
	FuturesTradingCalendarIsOpenTrading FuturesTradingCalendarIsOpen = 1
)

// FuturesTradingCalendarParams holds the input parameters of the
// fut_trade_cal API. Every parameter is optional.
type FuturesTradingCalendarParams struct {
	// Exchange is the exchange code of the calendar.
	Exchange Exchange `json:"exchange,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// IsOpen filters the days on their trading status, a nil value sends no
	// filter.
	IsOpen *FuturesTradingCalendarIsOpen `json:"is_open,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FuturesTradingCalendarParams) validate() error {
	if p.Exchange != "" && !slices.Contains(futuresTradingCalendarExchanges, p.Exchange) {
		return fmt.Errorf("fut_trade_cal: invalid exchange %q", p.Exchange)
	}
	if err := validateDate(futuresTradingCalendarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(futuresTradingCalendarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.IsOpen != nil && !slices.Contains(futuresTradingCalendarIsOpenValues, *p.IsOpen) {
		return fmt.Errorf("fut_trade_cal: invalid is_open %d", *p.IsOpen)
	}
	for _, field := range p.Fields {
		if !slices.Contains(futuresTradingCalendarFields, field) {
			return fmt.Errorf("fut_trade_cal: unknown field %q", field)
		}
	}

	return nil
}

// FuturesTradingCalendarItem is one row of the fut_trade_cal response.
type FuturesTradingCalendarItem struct {
	Exchange     Exchange                     `json:"exchange"`
	CalDate      string                       `json:"cal_date"`
	IsOpen       FuturesTradingCalendarIsOpen `json:"is_open"`
	PretradeDate string                       `json:"pretrade_date"`
}

// FuturesTradingCalendarList is a list of fut_trade_cal rows.
type FuturesTradingCalendarList []*FuturesTradingCalendarItem

// FuturesTradingCalendar returns the trading calendar of the futures
// exchanges.
//
// API: fut_trade_cal, see https://tushare.pro/document/2?doc_id=467.
// The API requires 2000 points and documents neither a row limit nor a
// frequency limit. It documents no limit and offset, so the request is not
// paginated, and it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesTradingCalendar(ctx context.Context, params *FuturesTradingCalendarParams, opts ...*RequestOption) (FuturesTradingCalendarList, error) {
	if params == nil {
		params = &FuturesTradingCalendarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: futuresTradingCalendarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesTradingCalendarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
