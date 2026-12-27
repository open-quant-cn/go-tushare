package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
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
	tradeCalenderExchanges = []Exchange{
		ExchangeSSE,
		ExchangeSZSE,
		ExchangeCFFEX,
		ExchangeSHFE,
		ExchangeCZCE,
		ExchangeDCE,
		ExchangeINE,
	}
	tradeCalenderIsOpen = []TradeCalenderIsOpen{
		TradeCalenderIsOpenClosed,
		TradeCalenderIsOpenTrading,
	}
	tradeCalenderFields = []string{
		TradeCalenderFieldExchange,
		TradeCalenderFieldCalDate,
		TradeCalenderFieldIsOpen,
		TradeCalenderFieldPretradeDate,
	}
)

// tradeCalAPIName is the name of the trade_cal API, it also keys the rate
// limit declared by the API in apiRateLimits.
const tradeCalAPIName = "trade_cal"

// tradeCalDateLayout is the date layout of the trade_cal API.
const tradeCalDateLayout = "20060102"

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
	Fields []string `json:"fields,omitempty"`
}

// validate checks the parameters against the values accepted by the API.
func (p *TradeCalenderParams) validate() error {
	if p.Exchange != "" && !slices.Contains(tradeCalenderExchanges, p.Exchange) {
		return fmt.Errorf("trade_cal: invalid exchange %q", p.Exchange)
	}
	if err := validateTradeCalDate("start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateTradeCalDate("end_date", p.EndDate); err != nil {
		return err
	}
	if p.IsOpen != "" && !slices.Contains(tradeCalenderIsOpen, p.IsOpen) {
		return fmt.Errorf("trade_cal: invalid is_open %q", p.IsOpen)
	}
	for _, field := range p.Fields {
		if !slices.Contains(tradeCalenderFields, field) {
			return fmt.Errorf("trade_cal: unknown field %q", field)
		}
	}

	return nil
}

// validateTradeCalDate checks that a date parameter of the trade_cal API is
// empty or a real date formatted as YYYYMMDD.
func validateTradeCalDate(name, value string) error {
	if value == "" {
		return nil
	}
	if _, err := time.Parse(tradeCalDateLayout, value); err != nil {
		return fmt.Errorf("trade_cal: invalid %s %q, expected YYYYMMDD", name, value)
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

// TradeCalender returns the trading calendar of the exchanges, the API
// defaults to the calendar of the Shanghai Stock Exchange.
//
// API: trade_cal, see https://tushare.pro/document/2?doc_id=26.
// The API requires 2000 points and documents neither a row limit nor a
// frequency limit, so the request is not paginated and falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) TradeCalender(ctx context.Context, params *TradeCalenderParams, opts ...*RequestOption) (TradeCalenderList, error) {
	reqParams := make(map[string]any)
	var fields []string

	if params != nil {
		if err := params.validate(); err != nil {
			return nil, err
		}
		if params.Exchange != "" {
			reqParams["exchange"] = string(params.Exchange)
		}
		if params.StartDate != "" {
			reqParams["start_date"] = params.StartDate
		}
		if params.EndDate != "" {
			reqParams["end_date"] = params.EndDate
		}
		if params.IsOpen != "" {
			reqParams["is_open"] = string(params.IsOpen)
		}
		fields = params.Fields
	}

	res, err := s.c.query(ctx, Request{
		APIName: tradeCalAPIName,
		Params:  reqParams,
		Fields:  strings.Join(fields, ","),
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
