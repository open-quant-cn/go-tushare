package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the gold_reserves response.
const (
	CNGoldReservesFieldMonth   = "month"
	CNGoldReservesFieldAnnDate = "ann_date"
	CNGoldReservesFieldGoldUsd = "gold_usd"
	CNGoldReservesFieldGoldSdr = "gold_sdr"
	CNGoldReservesFieldUsdSdr  = "usd_sdr"
	CNGoldReservesFieldGoldOz  = "gold_oz"
)

// Values accepted by the gold_reserves API.
var cnGoldReservesFields = []string{
	CNGoldReservesFieldMonth,
	CNGoldReservesFieldAnnDate,
	CNGoldReservesFieldGoldUsd,
	CNGoldReservesFieldGoldSdr,
	CNGoldReservesFieldUsdSdr,
	CNGoldReservesFieldGoldOz,
}

// cnGoldReservesAPIName is the name of the gold_reserves API, it also keys the
// rate limit declared by the API in apiRateLimits.
const cnGoldReservesAPIName = "gold_reserves"

// CNGoldReservesParams holds the input parameters of the gold_reserves API.
// Every parameter is optional.
type CNGoldReservesParams struct {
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
func (p *CNGoldReservesParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(cnGoldReservesFields, field) {
			return fmt.Errorf("gold_reserves: unknown field %q", field)
		}
	}

	return nil
}

// CNGoldReservesItem is one row of the gold_reserves response.
type CNGoldReservesItem struct {
	Month   string  `json:"month"`
	AnnDate string  `json:"ann_date"`
	GoldUsd float64 `json:"gold_usd"`
	GoldSdr float64 `json:"gold_sdr"`
	UsdSdr  float64 `json:"usd_sdr"`
	GoldOz  float64 `json:"gold_oz"`
}

// CNGoldReservesList is a list of gold_reserves rows.
type CNGoldReservesList []*CNGoldReservesItem

// CNGoldReserves returns the gold reserves of China, the USD value, the SDR
// value and the holdings are returned, the data starts on 2018-01-12.
//
// API: gold_reserves, see https://tushare.pro/document/2?doc_id=521.
// The API requires 5000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) CNGoldReserves(ctx context.Context, params *CNGoldReservesParams, opts ...*RequestOption) (CNGoldReservesList, error) {
	if params == nil {
		params = &CNGoldReservesParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: cnGoldReservesAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CNGoldReservesList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
