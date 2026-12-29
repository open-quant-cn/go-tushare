package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the opt_oi_org response.
const (
	OptionDailyBrokerOpenInterestRankingFieldTSCode         = "ts_code"
	OptionDailyBrokerOpenInterestRankingFieldTradeDate      = "trade_date"
	OptionDailyBrokerOpenInterestRankingFieldUnderlyingName = "underlying_name"
	OptionDailyBrokerOpenInterestRankingFieldExchange       = "exchange"
	OptionDailyBrokerOpenInterestRankingFieldCallPut        = "call_put"
	OptionDailyBrokerOpenInterestRankingFieldTotalHoldVol   = "total_hold_vol"
	OptionDailyBrokerOpenInterestRankingFieldRankNo         = "rank_no"
	OptionDailyBrokerOpenInterestRankingFieldOrgName        = "org_name"
	OptionDailyBrokerOpenInterestRankingFieldHoldVol        = "hold_vol"
	OptionDailyBrokerOpenInterestRankingFieldVolRatio       = "vol_ratio"
)

// Values accepted by the opt_oi_org API.
var (
	optionDailyBrokerOpenInterestRankingExchanges = []Exchange{ExchangeSSE, ExchangeSZSE}
	optionDailyBrokerOpenInterestRankingFields    = []string{
		OptionDailyBrokerOpenInterestRankingFieldTSCode,
		OptionDailyBrokerOpenInterestRankingFieldTradeDate,
		OptionDailyBrokerOpenInterestRankingFieldUnderlyingName,
		OptionDailyBrokerOpenInterestRankingFieldExchange,
		OptionDailyBrokerOpenInterestRankingFieldCallPut,
		OptionDailyBrokerOpenInterestRankingFieldTotalHoldVol,
		OptionDailyBrokerOpenInterestRankingFieldRankNo,
		OptionDailyBrokerOpenInterestRankingFieldOrgName,
		OptionDailyBrokerOpenInterestRankingFieldHoldVol,
		OptionDailyBrokerOpenInterestRankingFieldVolRatio,
	}
)

// optionDailyBrokerOpenInterestRankingAPIName is the name of the opt_oi_org API, it also keys the
// rate limit declared by the API in apiRateLimits.
const optionDailyBrokerOpenInterestRankingAPIName = "opt_oi_org"

// OptionDailyBrokerOpenInterestRankingParams holds the input parameters of
// the opt_oi_org API. Every parameter is optional.
type OptionDailyBrokerOpenInterestRankingParams struct {
	// TSCode is the code of the underlying.
	TSCode string `json:"ts_code,omitempty"`
	// Exchange is the exchange code of the underlyings.
	Exchange Exchange `json:"exchange,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *OptionDailyBrokerOpenInterestRankingParams) validate() error {
	if p.Exchange != "" && !slices.Contains(optionDailyBrokerOpenInterestRankingExchanges, p.Exchange) {
		return fmt.Errorf("opt_oi_org: invalid exchange %q", p.Exchange)
	}
	if err := validateDate(optionDailyBrokerOpenInterestRankingAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(optionDailyBrokerOpenInterestRankingAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(optionDailyBrokerOpenInterestRankingAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(optionDailyBrokerOpenInterestRankingFields, field) {
			return fmt.Errorf("opt_oi_org: unknown field %q", field)
		}
	}

	return nil
}

// OptionDailyBrokerOpenInterestRankingItem is one row of the opt_oi_org response.
type OptionDailyBrokerOpenInterestRankingItem struct {
	TSCode         string   `json:"ts_code"`
	TradeDate      string   `json:"trade_date"`
	UnderlyingName string   `json:"underlying_name"`
	Exchange       Exchange `json:"exchange"`
	CallPut        string   `json:"call_put"`
	TotalHoldVol   float64  `json:"total_hold_vol"`
	RankNo         string   `json:"rank_no"`
	OrgName        string   `json:"org_name"`
	HoldVol        float64  `json:"hold_vol"`
	VolRatio       float64  `json:"vol_ratio"`
}

// OptionDailyBrokerOpenInterestRankingList is a list of opt_oi_org rows.
type OptionDailyBrokerOpenInterestRankingList []*OptionDailyBrokerOpenInterestRankingItem

// OptionDailyBrokerOpenInterestRanking returns the daily open interest of the
// top five option brokers of the three most active option underlyings of the
// Shanghai and Shenzhen markets, the data starts on 2015-02-09.
//
// API: opt_oi_org, see https://tushare.pro/document/2?doc_id=547.
// The API requires 6000 points and returns at most 3000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *OptionsAPI) OptionDailyBrokerOpenInterestRanking(ctx context.Context, params *OptionDailyBrokerOpenInterestRankingParams, opts ...*RequestOption) (OptionDailyBrokerOpenInterestRankingList, error) {
	if params == nil {
		params = &OptionDailyBrokerOpenInterestRankingParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: optionDailyBrokerOpenInterestRankingAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(OptionDailyBrokerOpenInterestRankingList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
