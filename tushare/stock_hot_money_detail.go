package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the hm_detail response.
const (
	StockHotMoneyDetailFieldTradeDate  = "trade_date"
	StockHotMoneyDetailFieldTSCode     = "ts_code"
	StockHotMoneyDetailFieldTSName     = "ts_name"
	StockHotMoneyDetailFieldBuyAmount  = "buy_amount"
	StockHotMoneyDetailFieldSellAmount = "sell_amount"
	StockHotMoneyDetailFieldNetAmount  = "net_amount"
	StockHotMoneyDetailFieldHmName     = "hm_name"
	StockHotMoneyDetailFieldHmOrgs     = "hm_orgs"
	StockHotMoneyDetailFieldTag        = "tag"
)

// Values accepted by the hm_detail API.
var StockHotMoneyDetailFields = []string{
	StockHotMoneyDetailFieldTradeDate,
	StockHotMoneyDetailFieldTSCode,
	StockHotMoneyDetailFieldTSName,
	StockHotMoneyDetailFieldBuyAmount,
	StockHotMoneyDetailFieldSellAmount,
	StockHotMoneyDetailFieldNetAmount,
	StockHotMoneyDetailFieldHmName,
	StockHotMoneyDetailFieldHmOrgs,
	StockHotMoneyDetailFieldTag,
}

// StockHotMoneyDetailAPIName is the name of the hm_detail API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockHotMoneyDetailAPIName = "hm_detail"

// StockHotMoneyDetailParams holds the input parameters of the hm_detail API.
// Every parameter is optional.
type StockHotMoneyDetailParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// HMName is the name of the hot money trader.
	HMName string `json:"hm_name,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockHotMoneyDetailParams) validate() error {
	if err := validateDate(StockHotMoneyDetailAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("hm_detail: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockHotMoneyDetailAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockHotMoneyDetailAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockHotMoneyDetailFields, field) {
			return fmt.Errorf("hm_detail: unknown field %q", field)
		}
	}

	return nil
}

// StockHotMoneyDetailItem is one row of the hm_detail response.
type StockHotMoneyDetailItem struct {
	TradeDate  string  `json:"trade_date"`
	TSCode     string  `json:"ts_code"`
	TSName     string  `json:"ts_name"`
	BuyAmount  float64 `json:"buy_amount"`
	SellAmount float64 `json:"sell_amount"`
	NetAmount  float64 `json:"net_amount"`
	HmName     string  `json:"hm_name"`
	HmOrgs     string  `json:"hm_orgs"`
	Tag        string  `json:"tag"`
}

// StockHotMoneyDetailList is a list of hm_detail rows.
type StockHotMoneyDetailList []*StockHotMoneyDetailItem

// HotMoneyDetail returns the daily trading details of the hot money traders, the
// data starts in August 2022.
//
// API: hm_detail, see https://tushare.pro/document/2?doc_id=312.
// The API requires 10000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) HotMoneyDetail(ctx context.Context, params *StockHotMoneyDetailParams, opts ...*RequestOption) (StockHotMoneyDetailList, error) {
	if params == nil {
		params = &StockHotMoneyDetailParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockHotMoneyDetailAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockHotMoneyDetailList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
