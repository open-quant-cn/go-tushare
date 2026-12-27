package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_rewards response.
const (
	StockRewardsFieldTSCode  = "ts_code"
	StockRewardsFieldAnnDate = "ann_date"
	StockRewardsFieldEndDate = "end_date"
	StockRewardsFieldName    = "name"
	StockRewardsFieldTitle   = "title"
	StockRewardsFieldReward  = "reward"
	StockRewardsFieldHoldVol = "hold_vol"
)

// Values accepted by the stk_rewards API.
var stockRewardsFields = []string{
	StockRewardsFieldTSCode,
	StockRewardsFieldAnnDate,
	StockRewardsFieldEndDate,
	StockRewardsFieldName,
	StockRewardsFieldTitle,
	StockRewardsFieldReward,
	StockRewardsFieldHoldVol,
}

// stockRewardsAPIName is the name of the stk_rewards API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockRewardsAPIName = "stk_rewards"

// StockRewardsParams holds the input parameters of the stk_rewards API.
type StockRewardsParams struct {
	// TSCode is the TS stock code, a single code or several codes separated
	// by commas. The API requires it.
	TSCode string `json:"ts_code,omitempty"`
	// EndDate is the report period, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockRewardsParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("stk_rewards: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stk_rewards: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockRewardsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockRewardsFields, field) {
			return fmt.Errorf("stk_rewards: unknown field %q", field)
		}
	}

	return nil
}

// StockRewardsItem is one row of the stk_rewards response.
type StockRewardsItem struct {
	TSCode  string  `json:"ts_code"`
	AnnDate string  `json:"ann_date"`
	EndDate string  `json:"end_date"`
	Name    string  `json:"name"`
	Title   string  `json:"title"`
	Reward  float64 `json:"reward"`
	HoldVol float64 `json:"hold_vol"`
}

// StockRewardsList is a list of stk_rewards rows.
type StockRewardsList []*StockRewardsItem

// Rewards returns the remuneration and the shareholding of the management of
// the listed companies, the stock code is required.
//
// API: stk_rewards, see https://tushare.pro/document/2?doc_id=194.
// The API requires 2000 points, 5000 points raise its frequency, and it
// documents no row limit, so the request is not paginated and falls back to
// the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) Rewards(ctx context.Context, params *StockRewardsParams, opts ...*RequestOption) (StockRewardsList, error) {
	if params == nil {
		params = &StockRewardsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockRewardsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockRewardsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
