package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_tycr response.
const (
	USTreasuryYieldCurveFieldDate = "date"
	USTreasuryYieldCurveFieldM1   = "m1"
	USTreasuryYieldCurveFieldM2   = "m2"
	USTreasuryYieldCurveFieldM3   = "m3"
	USTreasuryYieldCurveFieldM4   = "m4"
	USTreasuryYieldCurveFieldM6   = "m6"
	USTreasuryYieldCurveFieldY1   = "y1"
	USTreasuryYieldCurveFieldY2   = "y2"
	USTreasuryYieldCurveFieldY3   = "y3"
	USTreasuryYieldCurveFieldY5   = "y5"
	USTreasuryYieldCurveFieldY7   = "y7"
	USTreasuryYieldCurveFieldY10  = "y10"
	USTreasuryYieldCurveFieldY20  = "y20"
	USTreasuryYieldCurveFieldY30  = "y30"
)

// Values accepted by the us_tycr API.
var usTreasuryYieldCurveFields = []string{
	USTreasuryYieldCurveFieldDate,
	USTreasuryYieldCurveFieldM1,
	USTreasuryYieldCurveFieldM2,
	USTreasuryYieldCurveFieldM3,
	USTreasuryYieldCurveFieldM4,
	USTreasuryYieldCurveFieldM6,
	USTreasuryYieldCurveFieldY1,
	USTreasuryYieldCurveFieldY2,
	USTreasuryYieldCurveFieldY3,
	USTreasuryYieldCurveFieldY5,
	USTreasuryYieldCurveFieldY7,
	USTreasuryYieldCurveFieldY10,
	USTreasuryYieldCurveFieldY20,
	USTreasuryYieldCurveFieldY30,
}

// usTreasuryYieldCurveAPIName is the name of the us_tycr API, it also keys the
// rate limit declared by the API in apiRateLimits.
const usTreasuryYieldCurveAPIName = "us_tycr"

// USTreasuryYieldCurveParams holds the input parameters of the us_tycr API.
// Every parameter is optional.
type USTreasuryYieldCurveParams struct {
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
func (p *USTreasuryYieldCurveParams) validate() error {
	if err := validateDate(usTreasuryYieldCurveAPIName, "date", p.Date); err != nil {
		return err
	}
	if err := validateDate(usTreasuryYieldCurveAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(usTreasuryYieldCurveAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(usTreasuryYieldCurveFields, field) {
			return fmt.Errorf("us_tycr: unknown field %q", field)
		}
	}

	return nil
}

// USTreasuryYieldCurveItem is one row of the us_tycr response.
type USTreasuryYieldCurveItem struct {
	Date string  `json:"date"`
	M1   float64 `json:"m1"`
	M2   float64 `json:"m2"`
	M3   float64 `json:"m3"`
	M4   float64 `json:"m4"`
	M6   float64 `json:"m6"`
	Y1   float64 `json:"y1"`
	Y2   float64 `json:"y2"`
	Y3   float64 `json:"y3"`
	Y5   float64 `json:"y5"`
	Y7   float64 `json:"y7"`
	Y10  float64 `json:"y10"`
	Y20  float64 `json:"y20"`
	Y30  float64 `json:"y30"`
}

// USTreasuryYieldCurveList is a list of us_tycr rows.
type USTreasuryYieldCurveList []*USTreasuryYieldCurveItem

// USTreasuryYieldCurve returns the daily yield curve of the US treasury bonds.
//
// API: us_tycr, see https://tushare.pro/document/2?doc_id=219.
// The API requires 120 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) USTreasuryYieldCurve(ctx context.Context, params *USTreasuryYieldCurveParams, opts ...*RequestOption) (USTreasuryYieldCurveList, error) {
	if params == nil {
		params = &USTreasuryYieldCurveParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: usTreasuryYieldCurveAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USTreasuryYieldCurveList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
