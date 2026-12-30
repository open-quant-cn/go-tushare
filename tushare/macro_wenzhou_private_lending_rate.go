package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the wz_index response.
const (
	WenzhouPrivateLendingRateFieldDate       = "date"
	WenzhouPrivateLendingRateFieldCompRate   = "comp_rate"
	WenzhouPrivateLendingRateFieldCenterRate = "center_rate"
	WenzhouPrivateLendingRateFieldMicroRate  = "micro_rate"
	WenzhouPrivateLendingRateFieldCmRate     = "cm_rate"
	WenzhouPrivateLendingRateFieldSdbRate    = "sdb_rate"
	WenzhouPrivateLendingRateFieldOmRate     = "om_rate"
	WenzhouPrivateLendingRateFieldAaRate     = "aa_rate"
	WenzhouPrivateLendingRateFieldM1Rate     = "m1_rate"
	WenzhouPrivateLendingRateFieldM3Rate     = "m3_rate"
	WenzhouPrivateLendingRateFieldM6Rate     = "m6_rate"
	WenzhouPrivateLendingRateFieldM12Rate    = "m12_rate"
	WenzhouPrivateLendingRateFieldLongRate   = "long_rate"
)

// Values accepted by the wz_index API.
var WenzhouPrivateLendingRateFields = []string{
	WenzhouPrivateLendingRateFieldDate,
	WenzhouPrivateLendingRateFieldCompRate,
	WenzhouPrivateLendingRateFieldCenterRate,
	WenzhouPrivateLendingRateFieldMicroRate,
	WenzhouPrivateLendingRateFieldCmRate,
	WenzhouPrivateLendingRateFieldSdbRate,
	WenzhouPrivateLendingRateFieldOmRate,
	WenzhouPrivateLendingRateFieldAaRate,
	WenzhouPrivateLendingRateFieldM1Rate,
	WenzhouPrivateLendingRateFieldM3Rate,
	WenzhouPrivateLendingRateFieldM6Rate,
	WenzhouPrivateLendingRateFieldM12Rate,
	WenzhouPrivateLendingRateFieldLongRate,
}

// WenzhouPrivateLendingRateAPIName is the name of the wz_index API, it also keys the
// rate limit declared by the API in apiRateLimits.
const WenzhouPrivateLendingRateAPIName = "wz_index"

// WenzhouPrivateLendingRateParams holds the input parameters of the wz_index API.
// Every parameter is optional.
type WenzhouPrivateLendingRateParams struct {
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
func (p *WenzhouPrivateLendingRateParams) validate() error {
	if err := validateDate(WenzhouPrivateLendingRateAPIName, "date", p.Date); err != nil {
		return err
	}
	if err := validateDate(WenzhouPrivateLendingRateAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(WenzhouPrivateLendingRateAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(WenzhouPrivateLendingRateFields, field) {
			return fmt.Errorf("wz_index: unknown field %q", field)
		}
	}

	return nil
}

// WenzhouPrivateLendingRateItem is one row of the wz_index response.
type WenzhouPrivateLendingRateItem struct {
	Date       string  `json:"date"`
	CompRate   float64 `json:"comp_rate"`
	CenterRate float64 `json:"center_rate"`
	MicroRate  float64 `json:"micro_rate"`
	CmRate     float64 `json:"cm_rate"`
	SdbRate    float64 `json:"sdb_rate"`
	OmRate     float64 `json:"om_rate"`
	AaRate     float64 `json:"aa_rate"`
	M1Rate     float64 `json:"m1_rate"`
	M3Rate     float64 `json:"m3_rate"`
	M6Rate     float64 `json:"m6_rate"`
	M12Rate    float64 `json:"m12_rate"`
	LongRate   float64 `json:"long_rate"`
}

// WenzhouPrivateLendingRateList is a list of wz_index rows.
type WenzhouPrivateLendingRateList []*WenzhouPrivateLendingRateItem

// WenzhouPrivateLendingRate returns the private lending rates of Wenzhou, the
// data covers the whole history.
//
// API: wz_index, see https://tushare.pro/document/2?doc_id=173.
// The API requires 2000 points and returns every row in a single request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) WenzhouPrivateLendingRate(ctx context.Context, params *WenzhouPrivateLendingRateParams, opts ...*RequestOption) (WenzhouPrivateLendingRateList, error) {
	if params == nil {
		params = &WenzhouPrivateLendingRateParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: WenzhouPrivateLendingRateAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(WenzhouPrivateLendingRateList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
