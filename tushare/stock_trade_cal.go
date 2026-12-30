package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// TradeCalenderIsOpen tells whether a day is a trading day.
type TradeCalenderIsOpen string

const (
	// TradeCalenderIsOpenClosed is a day the exchange is closed.
	TradeCalenderIsOpenClosed TradeCalenderIsOpen = "0"
	// TradeCalenderIsOpenTrading is a trading day.
	TradeCalenderIsOpenTrading TradeCalenderIsOpen = "1"
)

// Fields of the trade_cal response.
const (
	TradeCalenderFieldExchange     = "exchange"
	TradeCalenderFieldCalDate      = "cal_date"
	TradeCalenderFieldIsOpen       = "is_open"
	TradeCalenderFieldPretradeDate = "pretrade_date"
)

// Values accepted by the trade_cal API.
var (
	TradeCalenderExchanges = []Exchange{
		ExchangeSSE,
		ExchangeSZSE,
		ExchangeCFFEX,
		ExchangeSHFE,
		ExchangeCZCE,
		ExchangeDCE,
		ExchangeINE,
	}
	TradeCalenderIsOpenValues = []TradeCalenderIsOpen{
		TradeCalenderIsOpenClosed,
		TradeCalenderIsOpenTrading,
	}
	TradeCalenderFields = []string{
		TradeCalenderFieldExchange,
		TradeCalenderFieldCalDate,
		TradeCalenderFieldIsOpen,
		TradeCalenderFieldPretradeDate,
	}
)

// TradeCalAPIName is the name of the trade_cal API, it also keys the rate
// limit declared by the API in apiRateLimits.
const TradeCalAPIName = "trade_cal"

// tradeCalenderPageSize is the number of rows of a page. The API documents no
// row limit, the client asks for 2000 rows per page.
const tradeCalenderPageSize = 2000

// TradeCalenderParams holds the input parameters of the trade_cal API.
type TradeCalenderParams struct {
	// Exchange is the exchange code, the API defaults to ExchangeSSE.
	Exchange Exchange `json:"exchange,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// IsOpen filters the days on their trading status.
	IsOpen TradeCalenderIsOpen `json:"is_open,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *TradeCalenderParams) validate() error {
	if p.Exchange != "" && !slices.Contains(TradeCalenderExchanges, p.Exchange) {
		return fmt.Errorf("trade_cal: invalid exchange %q", p.Exchange)
	}
	if err := validateDate(TradeCalAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(TradeCalAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.IsOpen != "" && !slices.Contains(TradeCalenderIsOpenValues, p.IsOpen) {
		return fmt.Errorf("trade_cal: invalid is_open %q", p.IsOpen)
	}
	for _, field := range p.Fields {
		if !slices.Contains(TradeCalenderFields, field) {
			return fmt.Errorf("trade_cal: unknown field %q", field)
		}
	}

	return nil
}

// TradeCalenderItem is one row of the trade_cal response.
type TradeCalenderItem struct {
	Exchange     Exchange            `json:"exchange"`
	CalDate      string              `json:"cal_date"`
	IsOpen       TradeCalenderIsOpen `json:"is_open"`
	PretradeDate string              `json:"pretrade_date"`
}

// TradeCalenderList is a list of trade_cal rows.
type TradeCalenderList []*TradeCalenderItem

// tradeCalenderRequestParams are the params of a trade_cal page.
type tradeCalenderRequestParams struct {
	*TradeCalenderParams
	page
}

// TradeCalender returns the trading calendar of the exchanges, the API
// defaults to the calendar of the Shanghai Stock Exchange.
//
// API: trade_cal, see https://tushare.pro/document/2?doc_id=26.
// The API requires 2000 points and documents neither a row limit nor a
// frequency limit, so the request is paginated with 2000 rows per page and
// every page falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) TradeCalender(ctx context.Context, params *TradeCalenderParams, opts ...*RequestOption) (TradeCalenderList, error) {
	if params == nil {
		params = &TradeCalenderParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName:  TradeCalAPIName,
		Params:   &tradeCalenderRequestParams{TradeCalenderParams: params},
		Fields:   strings.Join(params.Fields, ","),
		Paginate: true,
		PageSize: tradeCalenderPageSize,
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(TradeCalenderList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
