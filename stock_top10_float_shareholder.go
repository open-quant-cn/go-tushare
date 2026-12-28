package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the top10_floatholders response.
const (
	StockTop10FloatShareholderFieldTSCode         = "ts_code"
	StockTop10FloatShareholderFieldAnnDate        = "ann_date"
	StockTop10FloatShareholderFieldEndDate        = "end_date"
	StockTop10FloatShareholderFieldHolderName     = "holder_name"
	StockTop10FloatShareholderFieldHoldAmount     = "hold_amount"
	StockTop10FloatShareholderFieldHoldRatio      = "hold_ratio"
	StockTop10FloatShareholderFieldHoldFloatRatio = "hold_float_ratio"
	StockTop10FloatShareholderFieldHoldChange     = "hold_change"
	StockTop10FloatShareholderFieldHolderType     = "holder_type"
)

// Values accepted by the top10_floatholders API.
var stockTop10FloatShareholderFields = []string{
	StockTop10FloatShareholderFieldTSCode,
	StockTop10FloatShareholderFieldAnnDate,
	StockTop10FloatShareholderFieldEndDate,
	StockTop10FloatShareholderFieldHolderName,
	StockTop10FloatShareholderFieldHoldAmount,
	StockTop10FloatShareholderFieldHoldRatio,
	StockTop10FloatShareholderFieldHoldFloatRatio,
	StockTop10FloatShareholderFieldHoldChange,
	StockTop10FloatShareholderFieldHolderType,
}

// stockTop10FloatShareholderAPIName is the name of the top10_floatholders API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockTop10FloatShareholderAPIName = "top10_floatholders"

// StockTop10FloatShareholderParams holds the input parameters of the top10_floatholders API.
// TSCode is required.
type StockTop10FloatShareholderParams struct {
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
func (p *StockTop10FloatShareholderParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("top10_floatholders: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("top10_floatholders: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockTop10FloatShareholderAPIName, "period", p.Period); err != nil {
		return err
	}
	if err := validateDate(stockTop10FloatShareholderAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(stockTop10FloatShareholderAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockTop10FloatShareholderAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockTop10FloatShareholderFields, field) {
			return fmt.Errorf("top10_floatholders: unknown field %q", field)
		}
	}

	return nil
}

// StockTop10FloatShareholderItem is one row of the top10_floatholders response.
type StockTop10FloatShareholderItem struct {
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

// StockTop10FloatShareholderList is a list of top10_floatholders rows.
type StockTop10FloatShareholderList []*StockTop10FloatShareholderItem

// Top10FloatShareholder returns the top ten float shareholders of a listed
// company. The parameters select the stock, the announcement dates and the
// report periods to fetch, ts_code is required.
//
// API: top10_floatholders, see https://tushare.pro/document/2?doc_id=62.
// The API requires 2000 points, an account with 5000 points is allowed a higher
// frequency. It documents no limit and offset, so the request is not paginated,
// and no number of requests per minute, so it falls back to the base rate limit
// of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) Top10FloatShareholder(ctx context.Context, params *StockTop10FloatShareholderParams, opts ...*RequestOption) (StockTop10FloatShareholderList, error) {
	if params == nil {
		params = &StockTop10FloatShareholderParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockTop10FloatShareholderAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockTop10FloatShareholderList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
