package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cn_cpi response.
const (
	CNCPIFieldMonth    = "month"
	CNCPIFieldNtVal    = "nt_val"
	CNCPIFieldNtYoy    = "nt_yoy"
	CNCPIFieldNtMom    = "nt_mom"
	CNCPIFieldNtAccu   = "nt_accu"
	CNCPIFieldTownVal  = "town_val"
	CNCPIFieldTownYoy  = "town_yoy"
	CNCPIFieldTownMom  = "town_mom"
	CNCPIFieldTownAccu = "town_accu"
	CNCPIFieldCntVal   = "cnt_val"
	CNCPIFieldCntYoy   = "cnt_yoy"
	CNCPIFieldCntMom   = "cnt_mom"
	CNCPIFieldCntAccu  = "cnt_accu"
)

// Values accepted by the cn_cpi API.
var CncpiFields = []string{
	CNCPIFieldMonth,
	CNCPIFieldNtVal,
	CNCPIFieldNtYoy,
	CNCPIFieldNtMom,
	CNCPIFieldNtAccu,
	CNCPIFieldTownVal,
	CNCPIFieldTownYoy,
	CNCPIFieldTownMom,
	CNCPIFieldTownAccu,
	CNCPIFieldCntVal,
	CNCPIFieldCntYoy,
	CNCPIFieldCntMom,
	CNCPIFieldCntAccu,
}

// CncpiAPIName is the name of the cn_cpi API, it also keys the
// rate limit declared by the API in apiRateLimits.
const CncpiAPIName = "cn_cpi"

// CNCPIParams holds the input parameters of the cn_cpi API.
// Every parameter is optional.
type CNCPIParams struct {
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
func (p *CNCPIParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(CncpiFields, field) {
			return fmt.Errorf("cn_cpi: unknown field %q", field)
		}
	}

	return nil
}

// CNCPIItem is one row of the cn_cpi response.
type CNCPIItem struct {
	Month    string  `json:"month"`
	NtVal    float64 `json:"nt_val"`
	NtYoy    float64 `json:"nt_yoy"`
	NtMom    float64 `json:"nt_mom"`
	NtAccu   float64 `json:"nt_accu"`
	TownVal  float64 `json:"town_val"`
	TownYoy  float64 `json:"town_yoy"`
	TownMom  float64 `json:"town_mom"`
	TownAccu float64 `json:"town_accu"`
	CntVal   float64 `json:"cnt_val"`
	CntYoy   float64 `json:"cnt_yoy"`
	CntMom   float64 `json:"cnt_mom"`
	CntAccu  float64 `json:"cnt_accu"`
}

// CNCPIList is a list of cn_cpi rows.
type CNCPIList []*CNCPIItem

// CNCPI returns the consumer price index of China, the national, the urban and
// the rural data are returned.
//
// API: cn_cpi, see https://tushare.pro/document/2?doc_id=228.
// The API requires 600 points and returns at most 5000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) CNCPI(ctx context.Context, params *CNCPIParams, opts ...*RequestOption) (CNCPIList, error) {
	if params == nil {
		params = &CNCPIParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: CncpiAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CNCPIList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
