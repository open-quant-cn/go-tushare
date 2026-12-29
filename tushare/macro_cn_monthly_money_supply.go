package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cn_m response.
const (
	CNMonthlyMoneySupplyFieldMonth = "month"
	CNMonthlyMoneySupplyFieldM0    = "m0"
	CNMonthlyMoneySupplyFieldM0Yoy = "m0_yoy"
	CNMonthlyMoneySupplyFieldM0Mom = "m0_mom"
	CNMonthlyMoneySupplyFieldM1    = "m1"
	CNMonthlyMoneySupplyFieldM1Yoy = "m1_yoy"
	CNMonthlyMoneySupplyFieldM1Mom = "m1_mom"
	CNMonthlyMoneySupplyFieldM2    = "m2"
	CNMonthlyMoneySupplyFieldM2Yoy = "m2_yoy"
	CNMonthlyMoneySupplyFieldM2Mom = "m2_mom"
)

// Values accepted by the cn_m API.
var cnMonthlyMoneySupplyFields = []string{
	CNMonthlyMoneySupplyFieldMonth,
	CNMonthlyMoneySupplyFieldM0,
	CNMonthlyMoneySupplyFieldM0Yoy,
	CNMonthlyMoneySupplyFieldM0Mom,
	CNMonthlyMoneySupplyFieldM1,
	CNMonthlyMoneySupplyFieldM1Yoy,
	CNMonthlyMoneySupplyFieldM1Mom,
	CNMonthlyMoneySupplyFieldM2,
	CNMonthlyMoneySupplyFieldM2Yoy,
	CNMonthlyMoneySupplyFieldM2Mom,
}

// cnMonthlyMoneySupplyAPIName is the name of the cn_m API, it also keys the
// rate limit declared by the API in apiRateLimits.
const cnMonthlyMoneySupplyAPIName = "cn_m"

// CNMonthlyMoneySupplyParams holds the input parameters of the cn_m API.
// Every parameter is optional.
type CNMonthlyMoneySupplyParams struct {
	// Month is the month of the data, formatted as YYYYMM, several months separated by commas are accepted.
	Month string `json:"m,omitempty"`
	// StartMonth is the first month of the range, formatted as YYYYMM.
	StartMonth string `json:"start_m,omitempty"`
	// EndMonth is the last month of the range, formatted as YYYYMM.
	EndMonth string `json:"end_m,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *CNMonthlyMoneySupplyParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(cnMonthlyMoneySupplyFields, field) {
			return fmt.Errorf("cn_m: unknown field %q", field)
		}
	}

	return nil
}

// CNMonthlyMoneySupplyItem is one row of the cn_m response.
type CNMonthlyMoneySupplyItem struct {
	Month string  `json:"month"`
	M0    float64 `json:"m0"`
	M0Yoy float64 `json:"m0_yoy"`
	M0Mom float64 `json:"m0_mom"`
	M1    float64 `json:"m1"`
	M1Yoy float64 `json:"m1_yoy"`
	M1Mom float64 `json:"m1_mom"`
	M2    float64 `json:"m2"`
	M2Yoy float64 `json:"m2_yoy"`
	M2Mom float64 `json:"m2_mom"`
}

// CNMonthlyMoneySupplyList is a list of cn_m rows.
type CNMonthlyMoneySupplyList []*CNMonthlyMoneySupplyItem

// CNMonthlyMoneySupply returns the monthly money supply of China.
//
// API: cn_m, see https://tushare.pro/document/2?doc_id=242.
// The API requires 600 points and returns at most 5000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) CNMonthlyMoneySupply(ctx context.Context, params *CNMonthlyMoneySupplyParams, opts ...*RequestOption) (CNMonthlyMoneySupplyList, error) {
	if params == nil {
		params = &CNMonthlyMoneySupplyParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: cnMonthlyMoneySupplyAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CNMonthlyMoneySupplyList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
