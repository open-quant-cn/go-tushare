package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cn_ppi response.
const (
	CNPPIFieldMonth        = "month"
	CNPPIFieldPpiYoy       = "ppi_yoy"
	CNPPIFieldPpiMpYoy     = "ppi_mp_yoy"
	CNPPIFieldPpiMpQmYoy   = "ppi_mp_qm_yoy"
	CNPPIFieldPpiMpRmYoy   = "ppi_mp_rm_yoy"
	CNPPIFieldPpiMpPYoy    = "ppi_mp_p_yoy"
	CNPPIFieldPpiCgYoy     = "ppi_cg_yoy"
	CNPPIFieldPpiCgFYoy    = "ppi_cg_f_yoy"
	CNPPIFieldPpiCgCYoy    = "ppi_cg_c_yoy"
	CNPPIFieldPpiCgAduYoy  = "ppi_cg_adu_yoy"
	CNPPIFieldPpiCgDcgYoy  = "ppi_cg_dcg_yoy"
	CNPPIFieldPpiMom       = "ppi_mom"
	CNPPIFieldPpiMpMom     = "ppi_mp_mom"
	CNPPIFieldPpiMpQmMom   = "ppi_mp_qm_mom"
	CNPPIFieldPpiMpRmMom   = "ppi_mp_rm_mom"
	CNPPIFieldPpiMpPMom    = "ppi_mp_p_mom"
	CNPPIFieldPpiCgMom     = "ppi_cg_mom"
	CNPPIFieldPpiCgFMom    = "ppi_cg_f_mom"
	CNPPIFieldPpiCgCMom    = "ppi_cg_c_mom"
	CNPPIFieldPpiCgAduMom  = "ppi_cg_adu_mom"
	CNPPIFieldPpiCgDcgMom  = "ppi_cg_dcg_mom"
	CNPPIFieldPpiAccu      = "ppi_accu"
	CNPPIFieldPpiMpAccu    = "ppi_mp_accu"
	CNPPIFieldPpiMpQmAccu  = "ppi_mp_qm_accu"
	CNPPIFieldPpiMpRmAccu  = "ppi_mp_rm_accu"
	CNPPIFieldPpiMpPAccu   = "ppi_mp_p_accu"
	CNPPIFieldPpiCgAccu    = "ppi_cg_accu"
	CNPPIFieldPpiCgFAccu   = "ppi_cg_f_accu"
	CNPPIFieldPpiCgCAccu   = "ppi_cg_c_accu"
	CNPPIFieldPpiCgAduAccu = "ppi_cg_adu_accu"
	CNPPIFieldPpiCgDcgAccu = "ppi_cg_dcg_accu"
)

// Values accepted by the cn_ppi API.
var CnppiFields = []string{
	CNPPIFieldMonth,
	CNPPIFieldPpiYoy,
	CNPPIFieldPpiMpYoy,
	CNPPIFieldPpiMpQmYoy,
	CNPPIFieldPpiMpRmYoy,
	CNPPIFieldPpiMpPYoy,
	CNPPIFieldPpiCgYoy,
	CNPPIFieldPpiCgFYoy,
	CNPPIFieldPpiCgCYoy,
	CNPPIFieldPpiCgAduYoy,
	CNPPIFieldPpiCgDcgYoy,
	CNPPIFieldPpiMom,
	CNPPIFieldPpiMpMom,
	CNPPIFieldPpiMpQmMom,
	CNPPIFieldPpiMpRmMom,
	CNPPIFieldPpiMpPMom,
	CNPPIFieldPpiCgMom,
	CNPPIFieldPpiCgFMom,
	CNPPIFieldPpiCgCMom,
	CNPPIFieldPpiCgAduMom,
	CNPPIFieldPpiCgDcgMom,
	CNPPIFieldPpiAccu,
	CNPPIFieldPpiMpAccu,
	CNPPIFieldPpiMpQmAccu,
	CNPPIFieldPpiMpRmAccu,
	CNPPIFieldPpiMpPAccu,
	CNPPIFieldPpiCgAccu,
	CNPPIFieldPpiCgFAccu,
	CNPPIFieldPpiCgCAccu,
	CNPPIFieldPpiCgAduAccu,
	CNPPIFieldPpiCgDcgAccu,
}

// CnppiAPIName is the name of the cn_ppi API, it also keys the
// rate limit declared by the API in apiRateLimits.
const CnppiAPIName = "cn_ppi"

// CNPPIParams holds the input parameters of the cn_ppi API.
// Every parameter is optional.
type CNPPIParams struct {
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
func (p *CNPPIParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(CnppiFields, field) {
			return fmt.Errorf("cn_ppi: unknown field %q", field)
		}
	}

	return nil
}

// CNPPIItem is one row of the cn_ppi response.
type CNPPIItem struct {
	Month        string  `json:"month"`
	PpiYoy       float64 `json:"ppi_yoy"`
	PpiMpYoy     float64 `json:"ppi_mp_yoy"`
	PpiMpQmYoy   float64 `json:"ppi_mp_qm_yoy"`
	PpiMpRmYoy   float64 `json:"ppi_mp_rm_yoy"`
	PpiMpPYoy    float64 `json:"ppi_mp_p_yoy"`
	PpiCgYoy     float64 `json:"ppi_cg_yoy"`
	PpiCgFYoy    float64 `json:"ppi_cg_f_yoy"`
	PpiCgCYoy    float64 `json:"ppi_cg_c_yoy"`
	PpiCgAduYoy  float64 `json:"ppi_cg_adu_yoy"`
	PpiCgDcgYoy  float64 `json:"ppi_cg_dcg_yoy"`
	PpiMom       float64 `json:"ppi_mom"`
	PpiMpMom     float64 `json:"ppi_mp_mom"`
	PpiMpQmMom   float64 `json:"ppi_mp_qm_mom"`
	PpiMpRmMom   float64 `json:"ppi_mp_rm_mom"`
	PpiMpPMom    float64 `json:"ppi_mp_p_mom"`
	PpiCgMom     float64 `json:"ppi_cg_mom"`
	PpiCgFMom    float64 `json:"ppi_cg_f_mom"`
	PpiCgCMom    float64 `json:"ppi_cg_c_mom"`
	PpiCgAduMom  float64 `json:"ppi_cg_adu_mom"`
	PpiCgDcgMom  float64 `json:"ppi_cg_dcg_mom"`
	PpiAccu      float64 `json:"ppi_accu"`
	PpiMpAccu    float64 `json:"ppi_mp_accu"`
	PpiMpQmAccu  float64 `json:"ppi_mp_qm_accu"`
	PpiMpRmAccu  float64 `json:"ppi_mp_rm_accu"`
	PpiMpPAccu   float64 `json:"ppi_mp_p_accu"`
	PpiCgAccu    float64 `json:"ppi_cg_accu"`
	PpiCgFAccu   float64 `json:"ppi_cg_f_accu"`
	PpiCgCAccu   float64 `json:"ppi_cg_c_accu"`
	PpiCgAduAccu float64 `json:"ppi_cg_adu_accu"`
	PpiCgDcgAccu float64 `json:"ppi_cg_dcg_accu"`
}

// CNPPIList is a list of cn_ppi rows.
type CNPPIList []*CNPPIItem

// CNPPI returns the producer price index of China.
//
// API: cn_ppi, see https://tushare.pro/document/2?doc_id=245.
// The API requires 600 points and returns at most 5000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) CNPPI(ctx context.Context, params *CNPPIParams, opts ...*RequestOption) (CNPPIList, error) {
	if params == nil {
		params = &CNPPIParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: CnppiAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CNPPIList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
