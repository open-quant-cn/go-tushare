package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fx_reserves response.
const (
	CNFXReservesFieldMonth    = "month"
	CNFXReservesFieldAnnDate  = "ann_date"
	CNFXReservesFieldFcResUsd = "fc_res_usd"
	CNFXReservesFieldFcResSdr = "fc_res_sdr"
	CNFXReservesFieldUsdSdr   = "usd_sdr"
)

// Values accepted by the fx_reserves API.
var CnfxReservesFields = []string{
	CNFXReservesFieldMonth,
	CNFXReservesFieldAnnDate,
	CNFXReservesFieldFcResUsd,
	CNFXReservesFieldFcResSdr,
	CNFXReservesFieldUsdSdr,
}

// CnfxReservesAPIName is the name of the fx_reserves API, it also keys the
// rate limit declared by the API in apiRateLimits.
const CnfxReservesAPIName = "fx_reserves"

// CNFXReservesParams holds the input parameters of the fx_reserves API.
// Every parameter is optional.
type CNFXReservesParams struct {
	// Month is the month of the data, formatted as YYYYMM.
	Month string `json:"month,omitempty"`
	// StartDate is the first month of the range, formatted as YYYYMM.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last month of the range, formatted as YYYYMM.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *CNFXReservesParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(CnfxReservesFields, field) {
			return fmt.Errorf("fx_reserves: unknown field %q", field)
		}
	}

	return nil
}

// CNFXReservesItem is one row of the fx_reserves response.
type CNFXReservesItem struct {
	Month    string  `json:"month"`
	AnnDate  string  `json:"ann_date"`
	FcResUsd float64 `json:"fc_res_usd"`
	FcResSdr float64 `json:"fc_res_sdr"`
	UsdSdr   float64 `json:"usd_sdr"`
}

// CNFXReservesList is a list of fx_reserves rows.
type CNFXReservesList []*CNFXReservesItem

// CNFXReserves returns the foreign exchange reserves of China, both the USD and
// the SDR values are returned, the data starts in December 1999.
//
// API: fx_reserves, see https://tushare.pro/document/2?doc_id=520.
// The API requires 5000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) CNFXReserves(ctx context.Context, params *CNFXReservesParams, opts ...*RequestOption) (CNFXReservesList, error) {
	if params == nil {
		params = &CNFXReservesParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: CnfxReservesAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CNFXReservesList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
