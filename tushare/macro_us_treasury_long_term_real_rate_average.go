package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_trltr response.
const (
	USTreasuryLongTermRealRateAverageFieldDate   = "date"
	USTreasuryLongTermRealRateAverageFieldLtrAvg = "ltr_avg"
)

// Values accepted by the us_trltr API.
var UsTreasuryLongTermRealRateAverageFields = []string{
	USTreasuryLongTermRealRateAverageFieldDate,
	USTreasuryLongTermRealRateAverageFieldLtrAvg,
}

// UsTreasuryLongTermRealRateAverageAPIName is the name of the us_trltr API, it also keys the
// rate limit declared by the API in apiRateLimits.
const UsTreasuryLongTermRealRateAverageAPIName = "us_trltr"

// USTreasuryLongTermRealRateAverageParams holds the input parameters of the us_trltr API.
// Every parameter is optional.
type USTreasuryLongTermRealRateAverageParams struct {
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
func (p *USTreasuryLongTermRealRateAverageParams) validate() error {
	if err := validateDate(UsTreasuryLongTermRealRateAverageAPIName, "date", p.Date); err != nil {
		return err
	}
	if err := validateDate(UsTreasuryLongTermRealRateAverageAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(UsTreasuryLongTermRealRateAverageAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(UsTreasuryLongTermRealRateAverageFields, field) {
			return fmt.Errorf("us_trltr: unknown field %q", field)
		}
	}

	return nil
}

// USTreasuryLongTermRealRateAverageItem is one row of the us_trltr response.
type USTreasuryLongTermRealRateAverageItem struct {
	Date   string  `json:"date"`
	LtrAvg float64 `json:"ltr_avg"`
}

// USTreasuryLongTermRealRateAverageList is a list of us_trltr rows.
type USTreasuryLongTermRealRateAverageList []*USTreasuryLongTermRealRateAverageItem

// USTreasuryLongTermRealRateAverage returns the average of the real long term
// rates of the US treasury bonds.
//
// API: us_trltr, see https://tushare.pro/document/2?doc_id=223.
// The API requires 120 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) USTreasuryLongTermRealRateAverage(ctx context.Context, params *USTreasuryLongTermRealRateAverageParams, opts ...*RequestOption) (USTreasuryLongTermRealRateAverageList, error) {
	if params == nil {
		params = &USTreasuryLongTermRealRateAverageParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: UsTreasuryLongTermRealRateAverageAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USTreasuryLongTermRealRateAverageList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
