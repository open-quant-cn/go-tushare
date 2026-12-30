package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cb_share response.
const (
	ConvertibleBondConversionResultFieldTSCode              = "ts_code"
	ConvertibleBondConversionResultFieldBondShortName       = "bond_short_name"
	ConvertibleBondConversionResultFieldPublishDate         = "publish_date"
	ConvertibleBondConversionResultFieldEndDate             = "end_date"
	ConvertibleBondConversionResultFieldIssueSize           = "issue_size"
	ConvertibleBondConversionResultFieldConvertPriceInitial = "convert_price_initial"
	ConvertibleBondConversionResultFieldConvertPrice        = "convert_price"
	ConvertibleBondConversionResultFieldConvertVal          = "convert_val"
	ConvertibleBondConversionResultFieldConvertVol          = "convert_vol"
	ConvertibleBondConversionResultFieldConvertRatio        = "convert_ratio"
	ConvertibleBondConversionResultFieldAccConvertVal       = "acc_convert_val"
	ConvertibleBondConversionResultFieldAccConvertVol       = "acc_convert_vol"
	ConvertibleBondConversionResultFieldAccConvertRatio     = "acc_convert_ratio"
	ConvertibleBondConversionResultFieldRemainSize          = "remain_size"
	ConvertibleBondConversionResultFieldTotalShares         = "total_shares"
)

// Values accepted by the cb_share API.
var ConvertibleBondConversionResultFields = []string{
	ConvertibleBondConversionResultFieldTSCode,
	ConvertibleBondConversionResultFieldBondShortName,
	ConvertibleBondConversionResultFieldPublishDate,
	ConvertibleBondConversionResultFieldEndDate,
	ConvertibleBondConversionResultFieldIssueSize,
	ConvertibleBondConversionResultFieldConvertPriceInitial,
	ConvertibleBondConversionResultFieldConvertPrice,
	ConvertibleBondConversionResultFieldConvertVal,
	ConvertibleBondConversionResultFieldConvertVol,
	ConvertibleBondConversionResultFieldConvertRatio,
	ConvertibleBondConversionResultFieldAccConvertVal,
	ConvertibleBondConversionResultFieldAccConvertVol,
	ConvertibleBondConversionResultFieldAccConvertRatio,
	ConvertibleBondConversionResultFieldRemainSize,
	ConvertibleBondConversionResultFieldTotalShares,
}

// ConvertibleBondConversionResultAPIName is the name of the cb_share API, it also keys the
// rate limit declared by the API in apiRateLimits.
const ConvertibleBondConversionResultAPIName = "cb_share"

// ConvertibleBondConversionResultParams holds the input parameters of the cb_share API.
// TSCode is required.
type ConvertibleBondConversionResultParams struct {
	// TSCode is the TS code of a convertible bond, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the day of the announcement, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *ConvertibleBondConversionResultParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("cb_share: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("cb_share: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(ConvertibleBondConversionResultAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(ConvertibleBondConversionResultAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(ConvertibleBondConversionResultAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(ConvertibleBondConversionResultFields, field) {
			return fmt.Errorf("cb_share: unknown field %q", field)
		}
	}

	return nil
}

// ConvertibleBondConversionResultItem is one row of the cb_share response.
type ConvertibleBondConversionResultItem struct {
	TSCode              string  `json:"ts_code"`
	BondShortName       string  `json:"bond_short_name"`
	PublishDate         string  `json:"publish_date"`
	EndDate             string  `json:"end_date"`
	IssueSize           float64 `json:"issue_size"`
	ConvertPriceInitial float64 `json:"convert_price_initial"`
	ConvertPrice        float64 `json:"convert_price"`
	ConvertVal          float64 `json:"convert_val"`
	ConvertVol          float64 `json:"convert_vol"`
	ConvertRatio        float64 `json:"convert_ratio"`
	AccConvertVal       float64 `json:"acc_convert_val"`
	AccConvertVol       float64 `json:"acc_convert_vol"`
	AccConvertRatio     float64 `json:"acc_convert_ratio"`
	RemainSize          float64 `json:"remain_size"`
	TotalShares         float64 `json:"total_shares"`
}

// ConvertibleBondConversionResultList is a list of cb_share rows.
type ConvertibleBondConversionResultList []*ConvertibleBondConversionResultItem

// ConvertibleBondConversionResult returns the conversion results of the
// convertible bonds.
//
// API: cb_share, see https://tushare.pro/document/2?doc_id=247.
// The API requires 2000 points, requires ts_code and returns at most 2000 rows
// per request. It documents no limit and offset, so the request is not
// paginated, and no frequency limit, so it falls back to the base rate limit
// of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) ConvertibleBondConversionResult(ctx context.Context, params *ConvertibleBondConversionResultParams, opts ...*RequestOption) (ConvertibleBondConversionResultList, error) {
	if params == nil {
		params = &ConvertibleBondConversionResultParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: ConvertibleBondConversionResultAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(ConvertibleBondConversionResultList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
