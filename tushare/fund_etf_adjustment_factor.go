package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_adj response.
const (
	FundETFAdjustmentFactorFieldTSCode    = "ts_code"
	FundETFAdjustmentFactorFieldTradeDate = "trade_date"
	FundETFAdjustmentFactorFieldAdjFactor = "adj_factor"
)

// Values accepted by the fund_adj API.
var FundETFAdjustmentFactorFields = []string{
	FundETFAdjustmentFactorFieldTSCode,
	FundETFAdjustmentFactorFieldTradeDate,
	FundETFAdjustmentFactorFieldAdjFactor,
}

// FundETFAdjustmentFactorAPIName is the name of the fund_adj API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FundETFAdjustmentFactorAPIName = "fund_adj"

// fundETFAdjustmentFactorPageSize is the number of rows of a page, the API returns at most
// 2000 rows per call.
const fundETFAdjustmentFactorPageSize = 2000

// FundETFAdjustmentFactorParams holds the input parameters of the fund_adj API.
// Every parameter is optional.
type FundETFAdjustmentFactorParams struct {
	// TSCode is the TS fund code, a single code or several codes separated by commas.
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
func (p *FundETFAdjustmentFactorParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("fund_adj: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(FundETFAdjustmentFactorAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(FundETFAdjustmentFactorAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FundETFAdjustmentFactorAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FundETFAdjustmentFactorFields, field) {
			return fmt.Errorf("fund_adj: unknown field %q", field)
		}
	}

	return nil
}

// FundETFAdjustmentFactorItem is one row of the fund_adj response.
type FundETFAdjustmentFactorItem struct {
	TSCode    string  `json:"ts_code"`
	TradeDate string  `json:"trade_date"`
	AdjFactor float64 `json:"adj_factor"`
}

// FundETFAdjustmentFactorList is a list of fund_adj rows.
type FundETFAdjustmentFactorList []*FundETFAdjustmentFactorItem

// fundETFAdjustmentFactorRequestParams are the params of a fund_adj page.
type fundETFAdjustmentFactorRequestParams struct {
	*FundETFAdjustmentFactorParams
	page
}

// ETFAdjustmentFactor returns the adjustment factors of the funds, they
// are used to compute the adjusted quotes of a fund.
//
// API: fund_adj, see https://tushare.pro/document/2?doc_id=199.
// The API requires 2000 points and returns at most 2000 rows per request. It
// documents limit and offset, so the request is paginated with 2000 rows per
// page. It documents no requests per minute, so every page falls back to the
// base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFAdjustmentFactor(ctx context.Context, params *FundETFAdjustmentFactorParams, opts ...*RequestOption) (FundETFAdjustmentFactorList, error) {
	if params == nil {
		params = &FundETFAdjustmentFactorParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName:  FundETFAdjustmentFactorAPIName,
		Params:   &fundETFAdjustmentFactorRequestParams{FundETFAdjustmentFactorParams: params},
		Fields:   strings.Join(params.Fields, ","),
		Paginate: true,
		PageSize: fundETFAdjustmentFactorPageSize,
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFAdjustmentFactorList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
