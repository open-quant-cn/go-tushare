package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the top10_holders response.
const (
	StockTop10ShareholderFieldTSCode         = "ts_code"
	StockTop10ShareholderFieldAnnDate        = "ann_date"
	StockTop10ShareholderFieldEndDate        = "end_date"
	StockTop10ShareholderFieldHolderName     = "holder_name"
	StockTop10ShareholderFieldHoldAmount     = "hold_amount"
	StockTop10ShareholderFieldHoldRatio      = "hold_ratio"
	StockTop10ShareholderFieldHoldFloatRatio = "hold_float_ratio"
	StockTop10ShareholderFieldHoldChange     = "hold_change"
	StockTop10ShareholderFieldHolderType     = "holder_type"
)

// Values accepted by the top10_holders API.
var stockTop10ShareholderFields = []string{
	StockTop10ShareholderFieldTSCode,
	StockTop10ShareholderFieldAnnDate,
	StockTop10ShareholderFieldEndDate,
	StockTop10ShareholderFieldHolderName,
	StockTop10ShareholderFieldHoldAmount,
	StockTop10ShareholderFieldHoldRatio,
	StockTop10ShareholderFieldHoldFloatRatio,
	StockTop10ShareholderFieldHoldChange,
	StockTop10ShareholderFieldHolderType,
}

// stockTop10ShareholderAPIName is the name of the top10_holders API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockTop10ShareholderAPIName = "top10_holders"

// StockTop10ShareholderParams holds the input parameters of the top10_holders API.
// TSCode is required.
type StockTop10ShareholderParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Period is the report period, the last day of a quarter, formatted as YYYYMMDD.
	Period string `json:"period,omitempty"`
	// AnnDate is the announcement date, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// StartDate is the first report period of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last report period of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockTop10ShareholderParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("top10_holders: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("top10_holders: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockTop10ShareholderAPIName, "period", p.Period); err != nil {
		return err
	}
	if err := validateDate(stockTop10ShareholderAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(stockTop10ShareholderAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockTop10ShareholderAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockTop10ShareholderFields, field) {
			return fmt.Errorf("top10_holders: unknown field %q", field)
		}
	}

	return nil
}

// StockTop10ShareholderItem is one row of the top10_holders response.
type StockTop10ShareholderItem struct {
	TSCode         string  `json:"ts_code"`
	AnnDate        string  `json:"ann_date"`
	EndDate        string  `json:"end_date"`
	HolderName     string  `json:"holder_name"`
	HoldAmount     float64 `json:"hold_amount"`
	HoldRatio      float64 `json:"hold_ratio"`
	HoldFloatRatio float64 `json:"hold_float_ratio"`
	HoldChange     float64 `json:"hold_change"`
	HolderType     string  `json:"holder_type"`
}

// StockTop10ShareholderList is a list of top10_holders rows.
type StockTop10ShareholderList []*StockTop10ShareholderItem

// Top10Shareholder returns the top ten shareholders of a listed company. The
// parameters select the stock, the announcement dates and the report periods to
// fetch, ts_code is required.
//
// API: top10_holders, see https://tushare.pro/document/2?doc_id=61.
// The API requires 2000 points, an account with 5000 points is allowed a higher
// frequency. It documents no limit and offset, so the request is not paginated,
// and no number of requests per minute, so it falls back to the base rate limit
// of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) Top10Shareholder(ctx context.Context, params *StockTop10ShareholderParams, opts ...*RequestOption) (StockTop10ShareholderList, error) {
	if params == nil {
		params = &StockTop10ShareholderParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockTop10ShareholderAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockTop10ShareholderList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
