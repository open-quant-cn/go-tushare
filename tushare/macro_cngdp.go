package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cn_gdp response.
const (
	CNGDPFieldQuarter = "quarter"
	CNGDPFieldGdp     = "gdp"
	CNGDPFieldGdpYoy  = "gdp_yoy"
	CNGDPFieldPi      = "pi"
	CNGDPFieldPiYoy   = "pi_yoy"
	CNGDPFieldSi      = "si"
	CNGDPFieldSiYoy   = "si_yoy"
	CNGDPFieldTi      = "ti"
	CNGDPFieldTiYoy   = "ti_yoy"
)

// Values accepted by the cn_gdp API.
var CngdpFields = []string{
	CNGDPFieldQuarter,
	CNGDPFieldGdp,
	CNGDPFieldGdpYoy,
	CNGDPFieldPi,
	CNGDPFieldPiYoy,
	CNGDPFieldSi,
	CNGDPFieldSiYoy,
	CNGDPFieldTi,
	CNGDPFieldTiYoy,
}

// CngdpAPIName is the name of the cn_gdp API, it also keys the
// rate limit declared by the API in apiRateLimits.
const CngdpAPIName = "cn_gdp"

// CNGDPParams holds the input parameters of the cn_gdp API.
// Every parameter is optional.
type CNGDPParams struct {
	// Quarter is the quarter of the data, formatted as YYYYQn, for example 2019Q1.
	Quarter string `json:"q,omitempty"`
	// StartQuarter is the first quarter of the range, formatted as YYYYQn.
	StartQuarter string `json:"start_q,omitempty"`
	// EndQuarter is the last quarter of the range, formatted as YYYYQn.
	EndQuarter string `json:"end_q,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *CNGDPParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(CngdpFields, field) {
			return fmt.Errorf("cn_gdp: unknown field %q", field)
		}
	}

	return nil
}

// CNGDPItem is one row of the cn_gdp response.
type CNGDPItem struct {
	Quarter string  `json:"quarter"`
	Gdp     float64 `json:"gdp"`
	GdpYoy  float64 `json:"gdp_yoy"`
	Pi      float64 `json:"pi"`
	PiYoy   float64 `json:"pi_yoy"`
	Si      float64 `json:"si"`
	SiYoy   float64 `json:"si_yoy"`
	Ti      float64 `json:"ti"`
	TiYoy   float64 `json:"ti_yoy"`
}

// CNGDPList is a list of cn_gdp rows.
type CNGDPList []*CNGDPItem

// CNGDP returns the gross domestic product of China, the values are the
// accumulated values of the year.
//
// API: cn_gdp, see https://tushare.pro/document/2?doc_id=227.
// The API requires 600 points and returns at most 10000 rows per request, the
// whole history fits in a single request. It documents no limit and offset, so
// the request is not paginated, and no frequency limit, so it falls back to
// the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) CNGDP(ctx context.Context, params *CNGDPParams, opts ...*RequestOption) (CNGDPList, error) {
	if params == nil {
		params = &CNGDPParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: CngdpAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CNGDPList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
