package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_tbr response.
const (
	USTreasuryBillRateFieldDate  = "date"
	USTreasuryBillRateFieldW4Bd  = "w4_bd"
	USTreasuryBillRateFieldW4Ce  = "w4_ce"
	USTreasuryBillRateFieldW8Bd  = "w8_bd"
	USTreasuryBillRateFieldW8Ce  = "w8_ce"
	USTreasuryBillRateFieldW13Bd = "w13_bd"
	USTreasuryBillRateFieldW13Ce = "w13_ce"
	USTreasuryBillRateFieldW17Bd = "w17_bd"
	USTreasuryBillRateFieldW17Ce = "w17_ce"
	USTreasuryBillRateFieldW26Bd = "w26_bd"
	USTreasuryBillRateFieldW26Ce = "w26_ce"
	USTreasuryBillRateFieldW52Bd = "w52_bd"
	USTreasuryBillRateFieldW52Ce = "w52_ce"
)

// Values accepted by the us_tbr API.
var usTreasuryBillRateFields = []string{
	USTreasuryBillRateFieldDate,
	USTreasuryBillRateFieldW4Bd,
	USTreasuryBillRateFieldW4Ce,
	USTreasuryBillRateFieldW8Bd,
	USTreasuryBillRateFieldW8Ce,
	USTreasuryBillRateFieldW13Bd,
	USTreasuryBillRateFieldW13Ce,
	USTreasuryBillRateFieldW17Bd,
	USTreasuryBillRateFieldW17Ce,
	USTreasuryBillRateFieldW26Bd,
	USTreasuryBillRateFieldW26Ce,
	USTreasuryBillRateFieldW52Bd,
	USTreasuryBillRateFieldW52Ce,
}

// usTreasuryBillRateAPIName is the name of the us_tbr API, it also keys the
// rate limit declared by the API in apiRateLimits.
const usTreasuryBillRateAPIName = "us_tbr"

// USTreasuryBillRateParams holds the input parameters of the us_tbr API.
// Every parameter is optional.
type USTreasuryBillRateParams struct {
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
func (p *USTreasuryBillRateParams) validate() error {
	if err := validateDate(usTreasuryBillRateAPIName, "date", p.Date); err != nil {
		return err
	}
	if err := validateDate(usTreasuryBillRateAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(usTreasuryBillRateAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(usTreasuryBillRateFields, field) {
			return fmt.Errorf("us_tbr: unknown field %q", field)
		}
	}

	return nil
}

// USTreasuryBillRateItem is one row of the us_tbr response.
type USTreasuryBillRateItem struct {
	Date  string  `json:"date"`
	W4Bd  float64 `json:"w4_bd"`
	W4Ce  float64 `json:"w4_ce"`
	W8Bd  float64 `json:"w8_bd"`
	W8Ce  float64 `json:"w8_ce"`
	W13Bd float64 `json:"w13_bd"`
	W13Ce float64 `json:"w13_ce"`
	W17Bd float64 `json:"w17_bd"`
	W17Ce float64 `json:"w17_ce"`
	W26Bd float64 `json:"w26_bd"`
	W26Ce float64 `json:"w26_ce"`
	W52Bd float64 `json:"w52_bd"`
	W52Ce float64 `json:"w52_ce"`
}

// USTreasuryBillRateList is a list of us_tbr rows.
type USTreasuryBillRateList []*USTreasuryBillRateItem

// USTreasuryBillRate returns the rates of the short term US treasury bills, both
// the bank discount yield and the coupon equivalent are returned.
//
// API: us_tbr, see https://tushare.pro/document/2?doc_id=221.
// The API requires 120 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) USTreasuryBillRate(ctx context.Context, params *USTreasuryBillRateParams, opts ...*RequestOption) (USTreasuryBillRateList, error) {
	if params == nil {
		params = &USTreasuryBillRateParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: usTreasuryBillRateAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USTreasuryBillRateList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
