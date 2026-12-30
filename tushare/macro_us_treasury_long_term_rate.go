package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_tltr response.
const (
	USTreasuryLongTermRateFieldDate    = "date"
	USTreasuryLongTermRateFieldLtc     = "ltc"
	USTreasuryLongTermRateFieldCmt     = "cmt"
	USTreasuryLongTermRateFieldEFactor = "e_factor"
)

// Values accepted by the us_tltr API.
var UsTreasuryLongTermRateFields = []string{
	USTreasuryLongTermRateFieldDate,
	USTreasuryLongTermRateFieldLtc,
	USTreasuryLongTermRateFieldCmt,
	USTreasuryLongTermRateFieldEFactor,
}

// UsTreasuryLongTermRateAPIName is the name of the us_tltr API, it also keys the
// rate limit declared by the API in apiRateLimits.
const UsTreasuryLongTermRateAPIName = "us_tltr"

// USTreasuryLongTermRateParams holds the input parameters of the us_tltr API.
// Every parameter is optional.
type USTreasuryLongTermRateParams struct {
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
func (p *USTreasuryLongTermRateParams) validate() error {
	if err := validateDate(UsTreasuryLongTermRateAPIName, "date", p.Date); err != nil {
		return err
	}
	if err := validateDate(UsTreasuryLongTermRateAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(UsTreasuryLongTermRateAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(UsTreasuryLongTermRateFields, field) {
			return fmt.Errorf("us_tltr: unknown field %q", field)
		}
	}

	return nil
}

// USTreasuryLongTermRateItem is one row of the us_tltr response.
type USTreasuryLongTermRateItem struct {
	Date    string  `json:"date"`
	Ltc     float64 `json:"ltc"`
	Cmt     float64 `json:"cmt"`
	EFactor float64 `json:"e_factor"`
}

// USTreasuryLongTermRateList is a list of us_tltr rows.
type USTreasuryLongTermRateList []*USTreasuryLongTermRateItem

// USTreasuryLongTermRate returns the long term rates of the US treasury bonds.
//
// API: us_tltr, see https://tushare.pro/document/2?doc_id=222.
// The API requires 120 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) USTreasuryLongTermRate(ctx context.Context, params *USTreasuryLongTermRateParams, opts ...*RequestOption) (USTreasuryLongTermRateList, error) {
	if params == nil {
		params = &USTreasuryLongTermRateParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: UsTreasuryLongTermRateAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USTreasuryLongTermRateList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
