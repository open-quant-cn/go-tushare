package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_trycr response.
const (
	USTreasuryRealYieldCurveFieldDate = "date"
	USTreasuryRealYieldCurveFieldY5   = "y5"
	USTreasuryRealYieldCurveFieldY7   = "y7"
	USTreasuryRealYieldCurveFieldY10  = "y10"
	USTreasuryRealYieldCurveFieldY20  = "y20"
	USTreasuryRealYieldCurveFieldY30  = "y30"
)

// Values accepted by the us_trycr API.
var UsTreasuryRealYieldCurveFields = []string{
	USTreasuryRealYieldCurveFieldDate,
	USTreasuryRealYieldCurveFieldY5,
	USTreasuryRealYieldCurveFieldY7,
	USTreasuryRealYieldCurveFieldY10,
	USTreasuryRealYieldCurveFieldY20,
	USTreasuryRealYieldCurveFieldY30,
}

// UsTreasuryRealYieldCurveAPIName is the name of the us_trycr API, it also keys the
// rate limit declared by the API in apiRateLimits.
const UsTreasuryRealYieldCurveAPIName = "us_trycr"

// USTreasuryRealYieldCurveParams holds the input parameters of the us_trycr API.
// Every parameter is optional.
type USTreasuryRealYieldCurveParams struct {
	// Date is the day of the data, formatted as YYYYMMDD.
	Date string `json:"date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *USTreasuryRealYieldCurveParams) validate() error {
	if err := validateDate(UsTreasuryRealYieldCurveAPIName, "date", p.Date); err != nil {
		return err
	}
	if err := validateDate(UsTreasuryRealYieldCurveAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(UsTreasuryRealYieldCurveAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(UsTreasuryRealYieldCurveFields, field) {
			return fmt.Errorf("us_trycr: unknown field %q", field)
		}
	}

	return nil
}

// USTreasuryRealYieldCurveItem is one row of the us_trycr response.
type USTreasuryRealYieldCurveItem struct {
	Date string  `json:"date"`
	Y5   float64 `json:"y5"`
	Y7   float64 `json:"y7"`
	Y10  float64 `json:"y10"`
	Y20  float64 `json:"y20"`
	Y30  float64 `json:"y30"`
}

// USTreasuryRealYieldCurveList is a list of us_trycr rows.
type USTreasuryRealYieldCurveList []*USTreasuryRealYieldCurveItem

// USTreasuryRealYieldCurve returns the daily real yield curve of the US
// treasury bonds.
//
// API: us_trycr, see https://tushare.pro/document/2?doc_id=220.
// The API requires 120 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) USTreasuryRealYieldCurve(ctx context.Context, params *USTreasuryRealYieldCurveParams, opts ...*RequestOption) (USTreasuryRealYieldCurveList, error) {
	if params == nil {
		params = &USTreasuryRealYieldCurveParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: UsTreasuryRealYieldCurveAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USTreasuryRealYieldCurveList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
