package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cb_rate response.
const (
	ConvertibleBondCouponRateFieldTSCode        = "ts_code"
	ConvertibleBondCouponRateFieldRateFreq      = "rate_freq"
	ConvertibleBondCouponRateFieldRateStartDate = "rate_start_date"
	ConvertibleBondCouponRateFieldRateEndDate   = "rate_end_date"
	ConvertibleBondCouponRateFieldCouponRate    = "coupon_rate"
)

// Values accepted by the cb_rate API.
var ConvertibleBondCouponRateFields = []string{
	ConvertibleBondCouponRateFieldTSCode,
	ConvertibleBondCouponRateFieldRateFreq,
	ConvertibleBondCouponRateFieldRateStartDate,
	ConvertibleBondCouponRateFieldRateEndDate,
	ConvertibleBondCouponRateFieldCouponRate,
}

// ConvertibleBondCouponRateAPIName is the name of the cb_rate API, it also keys the
// rate limit declared by the API in apiRateLimits.
const ConvertibleBondCouponRateAPIName = "cb_rate"

// ConvertibleBondCouponRateParams holds the input parameters of the cb_rate API.
// TSCode is required.
type ConvertibleBondCouponRateParams struct {
	// TSCode is the TS code of a convertible bond, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *ConvertibleBondCouponRateParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("cb_rate: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("cb_rate: invalid ts_code %q", p.TSCode)
	}
	for _, field := range p.Fields {
		if !slices.Contains(ConvertibleBondCouponRateFields, field) {
			return fmt.Errorf("cb_rate: unknown field %q", field)
		}
	}

	return nil
}

// ConvertibleBondCouponRateItem is one row of the cb_rate response.
type ConvertibleBondCouponRateItem struct {
	TSCode        string  `json:"ts_code"`
	RateFreq      int     `json:"rate_freq"`
	RateStartDate string  `json:"rate_start_date"`
	RateEndDate   string  `json:"rate_end_date"`
	CouponRate    float64 `json:"coupon_rate"`
}

// ConvertibleBondCouponRateList is a list of cb_rate rows.
type ConvertibleBondCouponRateList []*ConvertibleBondCouponRateItem

// ConvertibleBondCouponRate returns the coupon rates of the convertible bonds.
//
// API: cb_rate, see https://tushare.pro/document/2?doc_id=305.
// The API requires 5000 points, requires ts_code and returns at most 2000 rows
// per request. It documents no limit and offset, so the request is not
// paginated, and no frequency limit, so it falls back to the base rate limit
// of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) ConvertibleBondCouponRate(ctx context.Context, params *ConvertibleBondCouponRateParams, opts ...*RequestOption) (ConvertibleBondCouponRateList, error) {
	if params == nil {
		params = &ConvertibleBondCouponRateParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: ConvertibleBondCouponRateAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(ConvertibleBondCouponRateList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
