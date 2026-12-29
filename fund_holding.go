package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_portfolio response.
const (
	FundHoldingFieldTSCode        = "ts_code"
	FundHoldingFieldAnnDate       = "ann_date"
	FundHoldingFieldEndDate       = "end_date"
	FundHoldingFieldSymbol        = "symbol"
	FundHoldingFieldMkv           = "mkv"
	FundHoldingFieldAmount        = "amount"
	FundHoldingFieldStkMkvRatio   = "stk_mkv_ratio"
	FundHoldingFieldStkFloatRatio = "stk_float_ratio"
)

// Values accepted by the fund_portfolio API.
var fundHoldingFields = []string{
	FundHoldingFieldTSCode,
	FundHoldingFieldAnnDate,
	FundHoldingFieldEndDate,
	FundHoldingFieldSymbol,
	FundHoldingFieldMkv,
	FundHoldingFieldAmount,
	FundHoldingFieldStkMkvRatio,
	FundHoldingFieldStkFloatRatio,
}

// fundHoldingAPIName is the name of the fund_portfolio API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundHoldingAPIName = "fund_portfolio"

// FundHoldingParams holds the input parameters of the fund_portfolio API.
// One of TSCode, AnnDate and Period is required.
type FundHoldingParams struct {
	// TSCode is the TS fund code, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// Symbol is the TS stock code of a holding, a single code or several codes separated by commas.
	Symbol string `json:"symbol,omitempty"`
	// AnnDate is the day of the announcement, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// Period is the last day of the quarter of the report, formatted as YYYYMMDD.
	Period string `json:"period,omitempty"`
	// StartDate is the first day of the report period, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the report period, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundHoldingParams) validate() error {
	if p.TSCode == "" && p.AnnDate == "" && p.Period == "" {
		return fmt.Errorf("fund_portfolio: ts_code, ann_date or period is required")
	}
	if p.Symbol != "" && !tsCodePattern.MatchString(p.Symbol) {
		return fmt.Errorf("fund_portfolio: invalid symbol %q", p.Symbol)
	}
	if err := validateDate(fundHoldingAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(fundHoldingAPIName, "period", p.Period); err != nil {
		return err
	}
	if err := validateDate(fundHoldingAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(fundHoldingAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundHoldingFields, field) {
			return fmt.Errorf("fund_portfolio: unknown field %q", field)
		}
	}

	return nil
}

// FundHoldingItem is one row of the fund_portfolio response.
type FundHoldingItem struct {
	TSCode        string  `json:"ts_code"`
	AnnDate       string  `json:"ann_date"`
	EndDate       string  `json:"end_date"`
	Symbol        string  `json:"symbol"`
	Mkv           float64 `json:"mkv"`
	Amount        float64 `json:"amount"`
	StkMkvRatio   float64 `json:"stk_mkv_ratio"`
	StkFloatRatio float64 `json:"stk_float_ratio"`
}

// FundHoldingList is a list of fund_portfolio rows.
type FundHoldingList []*FundHoldingItem

// Holding returns the holdings of the public funds, the data is updated every
// quarter.
//
// API: fund_portfolio, see https://tushare.pro/document/2?doc_id=121.
// The API requires 5000 points, which allows 200 requests per minute, 8000
// points allow 500 requests per minute. It requires one of ts_code, ann_date
// and period, and documents no limit and offset, so the request is not
// paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) Holding(ctx context.Context, params *FundHoldingParams, opts ...*RequestOption) (FundHoldingList, error) {
	if params == nil {
		params = &FundHoldingParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fundHoldingAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundHoldingList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
