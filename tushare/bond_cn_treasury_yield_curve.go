package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the yc_cb response.
const (
	CNTreasuryYieldCurveFieldTradeDate = "trade_date"
	CNTreasuryYieldCurveFieldTSCode    = "ts_code"
	CNTreasuryYieldCurveFieldCurveName = "curve_name"
	CNTreasuryYieldCurveFieldCurveType = "curve_type"
	CNTreasuryYieldCurveFieldCurveTerm = "curve_term"
	CNTreasuryYieldCurveFieldYield     = "yield"
)

// Values accepted by the yc_cb API.
var (
	CnTreasuryYieldCurveTypes  = []CNTreasuryYieldCurveType{CNTreasuryYieldCurveTypeMaturity, CNTreasuryYieldCurveTypeSpot}
	CnTreasuryYieldCurveFields = []string{
		CNTreasuryYieldCurveFieldTradeDate,
		CNTreasuryYieldCurveFieldTSCode,
		CNTreasuryYieldCurveFieldCurveName,
		CNTreasuryYieldCurveFieldCurveType,
		CNTreasuryYieldCurveFieldCurveTerm,
		CNTreasuryYieldCurveFieldYield,
	}
)

// CnTreasuryYieldCurveAPIName is the name of the yc_cb API, it also keys the
// rate limit declared by the API in apiRateLimits.
const CnTreasuryYieldCurveAPIName = "yc_cb"

// CNTreasuryYieldCurveType is the type of a ChinaBond yield curve.
type CNTreasuryYieldCurveType string

// Values accepted by CNTreasuryYieldCurveType.
const (
	// CNTreasuryYieldCurveTypeMaturity is the yield to maturity curve.
	CNTreasuryYieldCurveTypeMaturity CNTreasuryYieldCurveType = "0"
	// CNTreasuryYieldCurveTypeSpot is the spot yield curve.
	CNTreasuryYieldCurveTypeSpot CNTreasuryYieldCurveType = "1"
)

// CNTreasuryYieldCurveParams holds the input parameters of the yc_cb API.
// Every parameter is optional.
type CNTreasuryYieldCurveParams struct {
	// TSCode is the code of the yield curve, for example 1001.CB.
	TSCode string `json:"ts_code,omitempty"`
	// CurveType selects the type of the curve.
	CurveType CNTreasuryYieldCurveType `json:"curve_type,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// CurveTerm is the term of the curve in years.
	CurveTerm float64 `json:"curve_term,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *CNTreasuryYieldCurveParams) validate() error {
	if p.CurveType != "" && !slices.Contains(CnTreasuryYieldCurveTypes, p.CurveType) {
		return fmt.Errorf("yc_cb: invalid curve_type %q", p.CurveType)
	}
	if err := validateDate(CnTreasuryYieldCurveAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(CnTreasuryYieldCurveAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(CnTreasuryYieldCurveAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(CnTreasuryYieldCurveFields, field) {
			return fmt.Errorf("yc_cb: unknown field %q", field)
		}
	}

	return nil
}

// CNTreasuryYieldCurveItem is one row of the yc_cb response.
type CNTreasuryYieldCurveItem struct {
	TradeDate string  `json:"trade_date"`
	TSCode    string  `json:"ts_code"`
	CurveName string  `json:"curve_name"`
	CurveType string  `json:"curve_type"`
	CurveTerm float64 `json:"curve_term"`
	Yield     float64 `json:"yield"`
}

// CNTreasuryYieldCurveList is a list of yc_cb rows.
type CNTreasuryYieldCurveList []*CNTreasuryYieldCurveItem

// CNTreasuryYieldCurve returns the ChinaBond yield curves, the maturity and
// the spot curves of the government bonds are available.
//
// API: yc_cb, see https://tushare.pro/document/2?doc_id=201.
// The API requires a separately granted permission and returns at most 2000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) CNTreasuryYieldCurve(ctx context.Context, params *CNTreasuryYieldCurveParams, opts ...*RequestOption) (CNTreasuryYieldCurveList, error) {
	if params == nil {
		params = &CNTreasuryYieldCurveParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: CnTreasuryYieldCurveAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CNTreasuryYieldCurveList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
