package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_daily_adj response.
const (
	USAdjustedDailyBarFieldTSCode        = "ts_code"
	USAdjustedDailyBarFieldTradeDate     = "trade_date"
	USAdjustedDailyBarFieldClose         = "close"
	USAdjustedDailyBarFieldOpen          = "open"
	USAdjustedDailyBarFieldHigh          = "high"
	USAdjustedDailyBarFieldLow           = "low"
	USAdjustedDailyBarFieldPreClose      = "pre_close"
	USAdjustedDailyBarFieldChange        = "change"
	USAdjustedDailyBarFieldPctChange     = "pct_change"
	USAdjustedDailyBarFieldVol           = "vol"
	USAdjustedDailyBarFieldAmount        = "amount"
	USAdjustedDailyBarFieldVwap          = "vwap"
	USAdjustedDailyBarFieldAdjFactor     = "adj_factor"
	USAdjustedDailyBarFieldTurnoverRatio = "turnover_ratio"
	USAdjustedDailyBarFieldFreeShare     = "free_share"
	USAdjustedDailyBarFieldTotalShare    = "total_share"
	USAdjustedDailyBarFieldFreeMv        = "free_mv"
	USAdjustedDailyBarFieldTotalMv       = "total_mv"
	USAdjustedDailyBarFieldExchange      = "exchange"
)

// Values accepted by the us_daily_adj API.
var (
	UsAdjustedDailyBarExchanges = []USAdjustedDailyBarExchange{USAdjustedDailyBarExchangeNASDAQ, USAdjustedDailyBarExchangeNYSE, USAdjustedDailyBarExchangeOTC}
	UsAdjustedDailyBarFields    = []string{
		USAdjustedDailyBarFieldTSCode,
		USAdjustedDailyBarFieldTradeDate,
		USAdjustedDailyBarFieldClose,
		USAdjustedDailyBarFieldOpen,
		USAdjustedDailyBarFieldHigh,
		USAdjustedDailyBarFieldLow,
		USAdjustedDailyBarFieldPreClose,
		USAdjustedDailyBarFieldChange,
		USAdjustedDailyBarFieldPctChange,
		USAdjustedDailyBarFieldVol,
		USAdjustedDailyBarFieldAmount,
		USAdjustedDailyBarFieldVwap,
		USAdjustedDailyBarFieldAdjFactor,
		USAdjustedDailyBarFieldTurnoverRatio,
		USAdjustedDailyBarFieldFreeShare,
		USAdjustedDailyBarFieldTotalShare,
		USAdjustedDailyBarFieldFreeMv,
		USAdjustedDailyBarFieldTotalMv,
		USAdjustedDailyBarFieldExchange,
	}
)

// UsAdjustedDailyBarAPIName is the name of the us_daily_adj API, it also keys the
// rate limit declared by the API in apiRateLimits.
const UsAdjustedDailyBarAPIName = "us_daily_adj"

// usAdjustedDailyBarPageSize is the number of rows of a page, the API returns at
// most 8000 rows per call.
const usAdjustedDailyBarPageSize = 8000

// USAdjustedDailyBarExchange is the exchange of a US stock.
type USAdjustedDailyBarExchange string

// Values accepted by USAdjustedDailyBarExchange.
const (
	// USAdjustedDailyBarExchangeNASDAQ is the Nasdaq Stock Market.
	USAdjustedDailyBarExchangeNASDAQ USAdjustedDailyBarExchange = "NAS"
	// USAdjustedDailyBarExchangeNYSE is the New York Stock Exchange.
	USAdjustedDailyBarExchangeNYSE USAdjustedDailyBarExchange = "NYS"
	// USAdjustedDailyBarExchangeOTC is the over the counter market.
	USAdjustedDailyBarExchangeOTC USAdjustedDailyBarExchange = "OTC"
)

// USAdjustedDailyBarParams holds the input parameters of the us_daily_adj
// API. Every parameter is optional.
type USAdjustedDailyBarParams struct {
	// TSCode is the ticker of the US stock.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Exchange filters the rows by the exchange of the stocks.
	Exchange USAdjustedDailyBarExchange `json:"exchange,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *USAdjustedDailyBarParams) validate() error {
	if err := validateDate(UsAdjustedDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(UsAdjustedDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(UsAdjustedDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(UsAdjustedDailyBarExchanges, p.Exchange) {
		return fmt.Errorf("us_daily_adj: invalid exchange %q", p.Exchange)
	}
	for _, field := range p.Fields {
		if !slices.Contains(UsAdjustedDailyBarFields, field) {
			return fmt.Errorf("us_daily_adj: unknown field %q", field)
		}
	}

	return nil
}

// USAdjustedDailyBarItem is one row of the us_daily_adj response.
type USAdjustedDailyBarItem struct {
	TSCode        string  `json:"ts_code"`
	TradeDate     string  `json:"trade_date"`
	Close         float64 `json:"close"`
	Open          float64 `json:"open"`
	High          float64 `json:"high"`
	Low           float64 `json:"low"`
	PreClose      float64 `json:"pre_close"`
	Change        float64 `json:"change"`
	PctChange     float64 `json:"pct_change"`
	Vol           int     `json:"vol"`
	Amount        float64 `json:"amount"`
	Vwap          float64 `json:"vwap"`
	AdjFactor     float64 `json:"adj_factor"`
	TurnoverRatio float64 `json:"turnover_ratio"`
	FreeShare     int     `json:"free_share"`
	TotalShare    int     `json:"total_share"`
	FreeMv        float64 `json:"free_mv"`
	TotalMv       float64 `json:"total_mv"`
	Exchange      string  `json:"exchange"`
}

// USAdjustedDailyBarList is a list of us_daily_adj rows.
type USAdjustedDailyBarList []*USAdjustedDailyBarItem

// usAdjustedDailyBarRequestParams are the params of a us_daily_adj page.
type usAdjustedDailyBarRequestParams struct {
	*USAdjustedDailyBarParams
	page
}

// USAdjustedDailyBar returns the adjusted daily quotes of the US stocks,
// including the share capital, the market value and the adjustment factor.
//
// API: us_daily_adj, see https://tushare.pro/document/2?doc_id=338.
// The API requires a separately granted permission and returns at most 8000
// rows per request. The request is paginated with 8000 rows per page. It
// documents no frequency limit, so every page falls back to the base rate
// limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) USAdjustedDailyBar(ctx context.Context, params *USAdjustedDailyBarParams, opts ...*RequestOption) (USAdjustedDailyBarList, error) {
	if params == nil {
		params = &USAdjustedDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName:  UsAdjustedDailyBarAPIName,
		Params:   &usAdjustedDailyBarRequestParams{USAdjustedDailyBarParams: params},
		Fields:   strings.Join(params.Fields, ","),
		Paginate: true,
		PageSize: usAdjustedDailyBarPageSize,
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USAdjustedDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
