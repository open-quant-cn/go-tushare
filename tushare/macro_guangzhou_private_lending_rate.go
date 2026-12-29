package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the gz_index response.
const (
	GuangzhouPrivateLendingRateFieldDate     = "date"
	GuangzhouPrivateLendingRateFieldD10Rate  = "d10_rate"
	GuangzhouPrivateLendingRateFieldM1Rate   = "m1_rate"
	GuangzhouPrivateLendingRateFieldM3Rate   = "m3_rate"
	GuangzhouPrivateLendingRateFieldM6Rate   = "m6_rate"
	GuangzhouPrivateLendingRateFieldM12Rate  = "m12_rate"
	GuangzhouPrivateLendingRateFieldLongRate = "long_rate"
)

// Values accepted by the gz_index API.
var guangzhouPrivateLendingRateFields = []string{
	GuangzhouPrivateLendingRateFieldDate,
	GuangzhouPrivateLendingRateFieldD10Rate,
	GuangzhouPrivateLendingRateFieldM1Rate,
	GuangzhouPrivateLendingRateFieldM3Rate,
	GuangzhouPrivateLendingRateFieldM6Rate,
	GuangzhouPrivateLendingRateFieldM12Rate,
	GuangzhouPrivateLendingRateFieldLongRate,
}

// guangzhouPrivateLendingRateAPIName is the name of the gz_index API, it also keys the
// rate limit declared by the API in apiRateLimits.
const guangzhouPrivateLendingRateAPIName = "gz_index"

// GuangzhouPrivateLendingRateParams holds the input parameters of the gz_index API.
// Every parameter is optional.
type GuangzhouPrivateLendingRateParams struct {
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
func (p *GuangzhouPrivateLendingRateParams) validate() error {
	if err := validateDate(guangzhouPrivateLendingRateAPIName, "date", p.Date); err != nil {
		return err
	}
	if err := validateDate(guangzhouPrivateLendingRateAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(guangzhouPrivateLendingRateAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(guangzhouPrivateLendingRateFields, field) {
			return fmt.Errorf("gz_index: unknown field %q", field)
		}
	}

	return nil
}

// GuangzhouPrivateLendingRateItem is one row of the gz_index response.
type GuangzhouPrivateLendingRateItem struct {
	Date     string  `json:"date"`
	D10Rate  float64 `json:"d10_rate"`
	M1Rate   float64 `json:"m1_rate"`
	M3Rate   float64 `json:"m3_rate"`
	M6Rate   float64 `json:"m6_rate"`
	M12Rate  float64 `json:"m12_rate"`
	LongRate float64 `json:"long_rate"`
}

// GuangzhouPrivateLendingRateList is a list of gz_index rows.
type GuangzhouPrivateLendingRateList []*GuangzhouPrivateLendingRateItem

// GuangzhouPrivateLendingRate returns the private lending rates of Guangzhou,
// the data covers the whole history.
//
// API: gz_index, see https://tushare.pro/document/2?doc_id=174.
// The API requires 2000 points and returns every row in a single request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) GuangzhouPrivateLendingRate(ctx context.Context, params *GuangzhouPrivateLendingRateParams, opts ...*RequestOption) (GuangzhouPrivateLendingRateList, error) {
	if params == nil {
		params = &GuangzhouPrivateLendingRateParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: guangzhouPrivateLendingRateAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(GuangzhouPrivateLendingRateList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
