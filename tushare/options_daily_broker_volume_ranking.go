package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the opt_vol_org response.
const (
	OptionDailyBrokerVolumeRankingFieldTSCode         = "ts_code"
	OptionDailyBrokerVolumeRankingFieldTradeDate      = "trade_date"
	OptionDailyBrokerVolumeRankingFieldUnderlyingName = "underlying_name"
	OptionDailyBrokerVolumeRankingFieldExchange       = "exchange"
	OptionDailyBrokerVolumeRankingFieldCallPut        = "call_put"
	OptionDailyBrokerVolumeRankingFieldTotalTradeVol  = "total_trade_vol"
	OptionDailyBrokerVolumeRankingFieldRankNo         = "rank_no"
	OptionDailyBrokerVolumeRankingFieldOrgName        = "org_name"
	OptionDailyBrokerVolumeRankingFieldTradeVol       = "trade_vol"
	OptionDailyBrokerVolumeRankingFieldVolRatio       = "vol_ratio"
)

// Values accepted by the opt_vol_org API.
var (
	OptionDailyBrokerVolumeRankingExchanges = []Exchange{ExchangeSSE, ExchangeSZSE}
	OptionDailyBrokerVolumeRankingFields    = []string{
		OptionDailyBrokerVolumeRankingFieldTSCode,
		OptionDailyBrokerVolumeRankingFieldTradeDate,
		OptionDailyBrokerVolumeRankingFieldUnderlyingName,
		OptionDailyBrokerVolumeRankingFieldExchange,
		OptionDailyBrokerVolumeRankingFieldCallPut,
		OptionDailyBrokerVolumeRankingFieldTotalTradeVol,
		OptionDailyBrokerVolumeRankingFieldRankNo,
		OptionDailyBrokerVolumeRankingFieldOrgName,
		OptionDailyBrokerVolumeRankingFieldTradeVol,
		OptionDailyBrokerVolumeRankingFieldVolRatio,
	}
)

// OptionDailyBrokerVolumeRankingAPIName is the name of the opt_vol_org API, it also keys the
// rate limit declared by the API in apiRateLimits.
const OptionDailyBrokerVolumeRankingAPIName = "opt_vol_org"

// OptionDailyBrokerVolumeRankingParams holds the input parameters of the
// opt_vol_org API. Every parameter is optional.
type OptionDailyBrokerVolumeRankingParams struct {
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
func (p *OptionDailyBrokerVolumeRankingParams) validate() error {
	if p.Exchange != "" && !slices.Contains(OptionDailyBrokerVolumeRankingExchanges, p.Exchange) {
		return fmt.Errorf("opt_vol_org: invalid exchange %q", p.Exchange)
	}
	if err := validateDate(OptionDailyBrokerVolumeRankingAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(OptionDailyBrokerVolumeRankingAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(OptionDailyBrokerVolumeRankingAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(OptionDailyBrokerVolumeRankingFields, field) {
			return fmt.Errorf("opt_vol_org: unknown field %q", field)
		}
	}

	return nil
}

// OptionDailyBrokerVolumeRankingItem is one row of the opt_vol_org response.
type OptionDailyBrokerVolumeRankingItem struct {
	TSCode         string   `json:"ts_code"`
	TradeDate      string   `json:"trade_date"`
	UnderlyingName string   `json:"underlying_name"`
	Exchange       Exchange `json:"exchange"`
	CallPut        string   `json:"call_put"`
	TotalTradeVol  float64  `json:"total_trade_vol"`
	RankNo         string   `json:"rank_no"`
	OrgName        string   `json:"org_name"`
	TradeVol       float64  `json:"trade_vol"`
	VolRatio       float64  `json:"vol_ratio"`
}

// OptionDailyBrokerVolumeRankingList is a list of opt_vol_org rows.
type OptionDailyBrokerVolumeRankingList []*OptionDailyBrokerVolumeRankingItem

// OptionDailyBrokerVolumeRanking returns the daily trading volume of the top
// five option brokers of the three most active option underlyings of the
// Shanghai and Shenzhen markets, the data starts on 2022-09-19.
//
// API: opt_vol_org, see https://tushare.pro/document/2?doc_id=546.
// The API requires 6000 points and returns at most 3000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *OptionsAPI) OptionDailyBrokerVolumeRanking(ctx context.Context, params *OptionDailyBrokerVolumeRankingParams, opts ...*RequestOption) (OptionDailyBrokerVolumeRankingList, error) {
	if params == nil {
		params = &OptionDailyBrokerVolumeRankingParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: OptionDailyBrokerVolumeRankingAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(OptionDailyBrokerVolumeRankingList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
