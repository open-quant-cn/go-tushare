package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the etf_share_size response.
const (
	FundETFDailyShareSizeFieldTradeDate  = "trade_date"
	FundETFDailyShareSizeFieldTSCode     = "ts_code"
	FundETFDailyShareSizeFieldEtfName    = "etf_name"
	FundETFDailyShareSizeFieldTotalShare = "total_share"
	FundETFDailyShareSizeFieldTotalSize  = "total_size"
	FundETFDailyShareSizeFieldNav        = "nav"
	FundETFDailyShareSizeFieldClose      = "close"
	FundETFDailyShareSizeFieldExchange   = "exchange"
)

// Values accepted by the etf_share_size API.
var FundETFDailyShareSizeFields = []string{
	FundETFDailyShareSizeFieldTradeDate,
	FundETFDailyShareSizeFieldTSCode,
	FundETFDailyShareSizeFieldEtfName,
	FundETFDailyShareSizeFieldTotalShare,
	FundETFDailyShareSizeFieldTotalSize,
	FundETFDailyShareSizeFieldNav,
	FundETFDailyShareSizeFieldClose,
	FundETFDailyShareSizeFieldExchange,
}

// FundETFDailyShareSizeAPIName is the name of the etf_share_size API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FundETFDailyShareSizeAPIName = "etf_share_size"

// FundETFDailyShareSizeExchanges are the exchanges accepted by the etf_share_size API.
var FundETFDailyShareSizeExchanges = []Exchange{
	ExchangeSSE,
	ExchangeSZSE,
	ExchangeBSE,
}

// FundETFDailyShareSizeParams holds the input parameters of the etf_share_size API.
// Every parameter is optional.
type FundETFDailyShareSizeParams struct {
	// TSCode is the TS fund code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Exchange selects the exchange the ETFs are listed on.
	Exchange Exchange `json:"exchange,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundETFDailyShareSizeParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("etf_share_size: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(FundETFDailyShareSizeAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(FundETFDailyShareSizeAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FundETFDailyShareSizeAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(FundETFDailyShareSizeExchanges, p.Exchange) {
		return fmt.Errorf("etf_share_size: invalid exchange %q", p.Exchange)
	}
	for _, field := range p.Fields {
		if !slices.Contains(FundETFDailyShareSizeFields, field) {
			return fmt.Errorf("etf_share_size: unknown field %q", field)
		}
	}

	return nil
}

// FundETFDailyShareSizeItem is one row of the etf_share_size response.
type FundETFDailyShareSizeItem struct {
	TradeDate  string  `json:"trade_date"`
	TSCode     string  `json:"ts_code"`
	EtfName    string  `json:"etf_name"`
	TotalShare float64 `json:"total_share"`
	TotalSize  float64 `json:"total_size"`
	Nav        float64 `json:"nav"`
	Close      float64 `json:"close"`
	Exchange   string  `json:"exchange"`
}

// FundETFDailyShareSizeList is a list of etf_share_size rows.
type FundETFDailyShareSizeList []*FundETFDailyShareSizeItem

// ETFDailyShareSize returns the daily shares and the daily size of the ETFs
// of Shanghai and Shenzhen, the data of a trading day is updated around 8:30
// on the next day.
//
// API: etf_share_size, see https://tushare.pro/document/2?doc_id=408.
// The API requires 8000 points and returns at most 5000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFDailyShareSize(ctx context.Context, params *FundETFDailyShareSizeParams, opts ...*RequestOption) (FundETFDailyShareSizeList, error) {
	if params == nil {
		params = &FundETFDailyShareSizeParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FundETFDailyShareSizeAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFDailyShareSizeList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
