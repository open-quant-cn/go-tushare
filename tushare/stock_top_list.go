package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the top_list response.
const (
	StockTopListFieldTradeDate    = "trade_date"
	StockTopListFieldTSCode       = "ts_code"
	StockTopListFieldName         = "name"
	StockTopListFieldClose        = "close"
	StockTopListFieldPctChange    = "pct_change"
	StockTopListFieldTurnoverRate = "turnover_rate"
	StockTopListFieldAmount       = "amount"
	StockTopListFieldLSell        = "l_sell"
	StockTopListFieldLBuy         = "l_buy"
	StockTopListFieldLAmount      = "l_amount"
	StockTopListFieldNetAmount    = "net_amount"
	StockTopListFieldNetRate      = "net_rate"
	StockTopListFieldAmountRate   = "amount_rate"
	StockTopListFieldFloatValues  = "float_values"
	StockTopListFieldReason       = "reason"
)

// Values accepted by the top_list API.
var StockTopListFields = []string{
	StockTopListFieldTradeDate,
	StockTopListFieldTSCode,
	StockTopListFieldName,
	StockTopListFieldClose,
	StockTopListFieldPctChange,
	StockTopListFieldTurnoverRate,
	StockTopListFieldAmount,
	StockTopListFieldLSell,
	StockTopListFieldLBuy,
	StockTopListFieldLAmount,
	StockTopListFieldNetAmount,
	StockTopListFieldNetRate,
	StockTopListFieldAmountRate,
	StockTopListFieldFloatValues,
	StockTopListFieldReason,
}

// StockTopListAPIName is the name of the top_list API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockTopListAPIName = "top_list"

// StockTopListParams holds the input parameters of the top_list API.
// TradeDate is required.
type StockTopListParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD, it is required.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockTopListParams) validate() error {
	if p.TradeDate == "" {
		return fmt.Errorf("top_list: trade_date is required")
	}
	if err := validateDate(StockTopListAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("top_list: invalid ts_code %q", p.TSCode)
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockTopListFields, field) {
			return fmt.Errorf("top_list: unknown field %q", field)
		}
	}

	return nil
}

// StockTopListItem is one row of the top_list response.
type StockTopListItem struct {
	TradeDate    string  `json:"trade_date"`
	TSCode       string  `json:"ts_code"`
	Name         string  `json:"name"`
	Close        float64 `json:"close"`
	PctChange    float64 `json:"pct_change"`
	TurnoverRate float64 `json:"turnover_rate"`
	Amount       float64 `json:"amount"`
	LSell        float64 `json:"l_sell"`
	LBuy         float64 `json:"l_buy"`
	LAmount      float64 `json:"l_amount"`
	NetAmount    float64 `json:"net_amount"`
	NetRate      float64 `json:"net_rate"`
	AmountRate   float64 `json:"amount_rate"`
	FloatValues  float64 `json:"float_values"`
	Reason       string  `json:"reason"`
}

// StockTopListList is a list of top_list rows.
type StockTopListList []*StockTopListItem

// TopList returns the daily trading details of the dragon and tiger list,
// the data starts in 2005.
//
// API: top_list, see https://tushare.pro/document/2?doc_id=106.
// The API requires 2000 points and returns at most 10000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) TopList(ctx context.Context, params *StockTopListParams, opts ...*RequestOption) (StockTopListList, error) {
	if params == nil {
		params = &StockTopListParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockTopListAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockTopListList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
