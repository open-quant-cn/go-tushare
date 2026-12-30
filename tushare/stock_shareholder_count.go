package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_holdernumber response.
const (
	StockShareholderCountFieldTSCode    = "ts_code"
	StockShareholderCountFieldAnnDate   = "ann_date"
	StockShareholderCountFieldEndDate   = "end_date"
	StockShareholderCountFieldHolderNum = "holder_num"
)

// Values accepted by the stk_holdernumber API.
var StockShareholderCountFields = []string{
	StockShareholderCountFieldTSCode,
	StockShareholderCountFieldAnnDate,
	StockShareholderCountFieldEndDate,
	StockShareholderCountFieldHolderNum,
}

// StockShareholderCountAPIName is the name of the stk_holdernumber API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockShareholderCountAPIName = "stk_holdernumber"

// StockShareholderCountParams holds the input parameters of the stk_holdernumber API.
// Every parameter is optional.
type StockShareholderCountParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the announcement date, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// CutoffDate is the cutoff date of the shareholder count, the API names the parameter enddate, formatted as YYYYMMDD.
	CutoffDate string `json:"enddate,omitempty"`
	// StartDate is the first announcement date of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last announcement date of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockShareholderCountParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stk_holdernumber: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockShareholderCountAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(StockShareholderCountAPIName, "enddate", p.CutoffDate); err != nil {
		return err
	}
	if err := validateDate(StockShareholderCountAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockShareholderCountAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockShareholderCountFields, field) {
			return fmt.Errorf("stk_holdernumber: unknown field %q", field)
		}
	}

	return nil
}

// StockShareholderCountItem is one row of the stk_holdernumber response.
type StockShareholderCountItem struct {
	TSCode    string `json:"ts_code"`
	AnnDate   string `json:"ann_date"`
	EndDate   string `json:"end_date"`
	HolderNum int    `json:"holder_num"`
}

// StockShareholderCountList is a list of stk_holdernumber rows.
type StockShareholderCountList []*StockShareholderCountItem

// ShareholderCount returns the number of shareholders of the listed companies.
// The parameters select the stocks, the announcement dates and the cutoff dates
// to fetch, every parameter is optional.
//
// API: stk_holdernumber, see https://tushare.pro/document/2?doc_id=166.
// The API requires 2000 points, allows 200 requests per minute with the base
// points, declared in apiRateLimits, and returns at most 3000 rows per request
// with no limit on the total. It documents no limit and offset, so the request is
// not paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) ShareholderCount(ctx context.Context, params *StockShareholderCountParams, opts ...*RequestOption) (StockShareholderCountList, error) {
	if params == nil {
		params = &StockShareholderCountParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockShareholderCountAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockShareholderCountList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
