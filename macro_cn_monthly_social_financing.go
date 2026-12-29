package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the sf_month response.
const (
	CNMonthlySocialFinancingFieldMonth     = "month"
	CNMonthlySocialFinancingFieldIncMonth  = "inc_month"
	CNMonthlySocialFinancingFieldIncCumval = "inc_cumval"
	CNMonthlySocialFinancingFieldStkEndval = "stk_endval"
)

// Values accepted by the sf_month API.
var cnMonthlySocialFinancingFields = []string{
	CNMonthlySocialFinancingFieldMonth,
	CNMonthlySocialFinancingFieldIncMonth,
	CNMonthlySocialFinancingFieldIncCumval,
	CNMonthlySocialFinancingFieldStkEndval,
}

// cnMonthlySocialFinancingAPIName is the name of the sf_month API, it also keys the
// rate limit declared by the API in apiRateLimits.
const cnMonthlySocialFinancingAPIName = "sf_month"

// CNMonthlySocialFinancingParams holds the input parameters of the sf_month API.
// Every parameter is optional.
type CNMonthlySocialFinancingParams struct {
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
func (p *CNMonthlySocialFinancingParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(cnMonthlySocialFinancingFields, field) {
			return fmt.Errorf("sf_month: unknown field %q", field)
		}
	}

	return nil
}

// CNMonthlySocialFinancingItem is one row of the sf_month response.
type CNMonthlySocialFinancingItem struct {
	Month     string  `json:"month"`
	IncMonth  float64 `json:"inc_month"`
	IncCumval float64 `json:"inc_cumval"`
	StkEndval float64 `json:"stk_endval"`
}

// CNMonthlySocialFinancingList is a list of sf_month rows.
type CNMonthlySocialFinancingList []*CNMonthlySocialFinancingItem

// CNMonthlySocialFinancing returns the monthly increment and the stock of the
// social financing of China.
//
// API: sf_month, see https://tushare.pro/document/2?doc_id=310.
// The API requires 2000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) CNMonthlySocialFinancing(ctx context.Context, params *CNMonthlySocialFinancingParams, opts ...*RequestOption) (CNMonthlySocialFinancingList, error) {
	if params == nil {
		params = &CNMonthlySocialFinancingParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: cnMonthlySocialFinancingAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CNMonthlySocialFinancingList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
