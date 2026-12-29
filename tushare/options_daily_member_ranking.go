package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the opt_rank_org response.
const (
	OptionDailyMemberRankingFieldTSCode         = "ts_code"
	OptionDailyMemberRankingFieldTradeDate      = "trade_date"
	OptionDailyMemberRankingFieldExchange       = "exchange"
	OptionDailyMemberRankingFieldStatDim        = "stat_dim"
	OptionDailyMemberRankingFieldOptCode        = "opt_code"
	OptionDailyMemberRankingFieldUndlCode       = "undl_code"
	OptionDailyMemberRankingFieldContractType   = "contract_type"
	OptionDailyMemberRankingFieldIndicatorCode  = "indicator_code"
	OptionDailyMemberRankingFieldRankNo         = "rank_no"
	OptionDailyMemberRankingFieldMemberName     = "member_name"
	OptionDailyMemberRankingFieldIndicatorValue = "indicator_value"
	OptionDailyMemberRankingFieldChangeValue    = "change_value"
)

// Values accepted by the opt_rank_org API.
var (
	optionDailyMemberRankingFields = []string{
		OptionDailyMemberRankingFieldTSCode,
		OptionDailyMemberRankingFieldTradeDate,
		OptionDailyMemberRankingFieldExchange,
		OptionDailyMemberRankingFieldStatDim,
		OptionDailyMemberRankingFieldOptCode,
		OptionDailyMemberRankingFieldUndlCode,
		OptionDailyMemberRankingFieldContractType,
		OptionDailyMemberRankingFieldIndicatorCode,
		OptionDailyMemberRankingFieldRankNo,
		OptionDailyMemberRankingFieldMemberName,
		OptionDailyMemberRankingFieldIndicatorValue,
		OptionDailyMemberRankingFieldChangeValue,
	}
)

// optionDailyMemberRankingAPIName is the name of the opt_rank_org API, it also keys the
// rate limit declared by the API in apiRateLimits.
const optionDailyMemberRankingAPIName = "opt_rank_org"

// OptionDailyMemberRankingParams holds the input parameters of the
// opt_rank_org API. Every parameter is optional.
type OptionDailyMemberRankingParams struct {
	// TSCode is the TS option contract code.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// UndlCode is the code of the option product, for example MO.
	UndlCode string `json:"undl_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *OptionDailyMemberRankingParams) validate() error {
	if err := validateDate(optionDailyMemberRankingAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(optionDailyMemberRankingAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(optionDailyMemberRankingAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(optionDailyMemberRankingFields, field) {
			return fmt.Errorf("opt_rank_org: unknown field %q", field)
		}
	}

	return nil
}

// OptionDailyMemberRankingItem is one row of the opt_rank_org response.
type OptionDailyMemberRankingItem struct {
	TSCode         string   `json:"ts_code"`
	TradeDate      string   `json:"trade_date"`
	Exchange       Exchange `json:"exchange"`
	StatDim        string   `json:"stat_dim"`
	OptCode        string   `json:"opt_code"`
	UndlCode       string   `json:"undl_code"`
	ContractType   string   `json:"contract_type"`
	IndicatorCode  string   `json:"indicator_code"`
	RankNo         string   `json:"rank_no"`
	MemberName     string   `json:"member_name"`
	IndicatorValue float64  `json:"indicator_value"`
	ChangeValue    float64  `json:"change_value"`
}

// OptionDailyMemberRankingList is a list of opt_rank_org rows.
type OptionDailyMemberRankingList []*OptionDailyMemberRankingItem

// OptionDailyMemberRanking returns the daily ranking of the option members by
// trading volume and open interest published by the exchange.
//
// API: opt_rank_org, see https://tushare.pro/document/2?doc_id=548.
// The API requires 6000 points and returns at most 3000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *OptionsAPI) OptionDailyMemberRanking(ctx context.Context, params *OptionDailyMemberRankingParams, opts ...*RequestOption) (OptionDailyMemberRankingList, error) {
	if params == nil {
		params = &OptionDailyMemberRankingParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: optionDailyMemberRankingAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(OptionDailyMemberRankingList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
