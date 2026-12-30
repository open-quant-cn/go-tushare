package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the sdr_reserves response.
const (
	CNSDRReservesFieldMonth   = "month"
	CNSDRReservesFieldAnnDate = "ann_date"
	CNSDRReservesFieldSdrUsd  = "sdr_usd"
	CNSDRReservesFieldSdrSdr  = "sdr_sdr"
	CNSDRReservesFieldUsdSdr  = "usd_sdr"
)

// Values accepted by the sdr_reserves API.
var CnsdrReservesFields = []string{
	CNSDRReservesFieldMonth,
	CNSDRReservesFieldAnnDate,
	CNSDRReservesFieldSdrUsd,
	CNSDRReservesFieldSdrSdr,
	CNSDRReservesFieldUsdSdr,
}

// CnsdrReservesAPIName is the name of the sdr_reserves API, it also keys the
// rate limit declared by the API in apiRateLimits.
const CnsdrReservesAPIName = "sdr_reserves"

// CNSDRReservesParams holds the input parameters of the sdr_reserves API.
// Every parameter is optional.
type CNSDRReservesParams struct {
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
func (p *CNSDRReservesParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(CnsdrReservesFields, field) {
			return fmt.Errorf("sdr_reserves: unknown field %q", field)
		}
	}

	return nil
}

// CNSDRReservesItem is one row of the sdr_reserves response.
type CNSDRReservesItem struct {
	Month   string  `json:"month"`
	AnnDate string  `json:"ann_date"`
	SdrUsd  float64 `json:"sdr_usd"`
	SdrSdr  float64 `json:"sdr_sdr"`
	UsdSdr  float64 `json:"usd_sdr"`
}

// CNSDRReservesList is a list of sdr_reserves rows.
type CNSDRReservesList []*CNSDRReservesItem

// CNSDRReserves returns the special drawing rights reserves of China, both the
// USD and the SDR values are returned, the data starts on 2018-01-12.
//
// API: sdr_reserves, see https://tushare.pro/document/2?doc_id=522.
// The API requires 5000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) CNSDRReserves(ctx context.Context, params *CNSDRReservesParams, opts ...*RequestOption) (CNSDRReservesList, error) {
	if params == nil {
		params = &CNSDRReservesParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: CnsdrReservesAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CNSDRReservesList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
