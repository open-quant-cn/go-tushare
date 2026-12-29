package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the repo_daily response.
const (
	BondRepoDailyBarFieldTSCode       = "ts_code"
	BondRepoDailyBarFieldTradeDate    = "trade_date"
	BondRepoDailyBarFieldRepoMaturity = "repo_maturity"
	BondRepoDailyBarFieldPreClose     = "pre_close"
	BondRepoDailyBarFieldOpen         = "open"
	BondRepoDailyBarFieldHigh         = "high"
	BondRepoDailyBarFieldLow          = "low"
	BondRepoDailyBarFieldClose        = "close"
	BondRepoDailyBarFieldWeight       = "weight"
	BondRepoDailyBarFieldWeightR      = "weight_r"
	BondRepoDailyBarFieldAmount       = "amount"
	BondRepoDailyBarFieldNum          = "num"
)

// Values accepted by the repo_daily API.
var bondRepoDailyBarFields = []string{
	BondRepoDailyBarFieldTSCode,
	BondRepoDailyBarFieldTradeDate,
	BondRepoDailyBarFieldRepoMaturity,
	BondRepoDailyBarFieldPreClose,
	BondRepoDailyBarFieldOpen,
	BondRepoDailyBarFieldHigh,
	BondRepoDailyBarFieldLow,
	BondRepoDailyBarFieldClose,
	BondRepoDailyBarFieldWeight,
	BondRepoDailyBarFieldWeightR,
	BondRepoDailyBarFieldAmount,
	BondRepoDailyBarFieldNum,
}

// bondRepoDailyBarAPIName is the name of the repo_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const bondRepoDailyBarAPIName = "repo_daily"

// BondRepoDailyBarParams holds the input parameters of the repo_daily API.
// Every parameter is optional.
type BondRepoDailyBarParams struct {
	// TSCode is the TS code of a repo, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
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
func (p *BondRepoDailyBarParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("repo_daily: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(bondRepoDailyBarAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(bondRepoDailyBarAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(bondRepoDailyBarAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(bondRepoDailyBarFields, field) {
			return fmt.Errorf("repo_daily: unknown field %q", field)
		}
	}

	return nil
}

// BondRepoDailyBarItem is one row of the repo_daily response.
type BondRepoDailyBarItem struct {
	TSCode       string  `json:"ts_code"`
	TradeDate    string  `json:"trade_date"`
	RepoMaturity string  `json:"repo_maturity"`
	PreClose     float64 `json:"pre_close"`
	Open         float64 `json:"open"`
	High         float64 `json:"high"`
	Low          float64 `json:"low"`
	Close        float64 `json:"close"`
	Weight       float64 `json:"weight"`
	WeightR      float64 `json:"weight_r"`
	Amount       float64 `json:"amount"`
	Num          int     `json:"num"`
}

// BondRepoDailyBarList is a list of repo_daily rows.
type BondRepoDailyBarList []*BondRepoDailyBarItem

// BondRepoDailyBar returns the daily quotes of the bond repos.
//
// API: repo_daily, see https://tushare.pro/document/2?doc_id=256.
// The API requires 2000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) BondRepoDailyBar(ctx context.Context, params *BondRepoDailyBarParams, opts ...*RequestOption) (BondRepoDailyBarList, error) {
	if params == nil {
		params = &BondRepoDailyBarParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: bondRepoDailyBarAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(BondRepoDailyBarList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
