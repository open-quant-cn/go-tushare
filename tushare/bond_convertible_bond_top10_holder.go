package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the top10_cb_holders response.
const (
	ConvertibleBondTop10HolderFieldTSCode     = "ts_code"
	ConvertibleBondTop10HolderFieldEndDate    = "end_date"
	ConvertibleBondTop10HolderFieldHolderRank = "holder_rank"
	ConvertibleBondTop10HolderFieldHolderName = "holder_name"
	ConvertibleBondTop10HolderFieldHoldAmount = "hold_amount"
	ConvertibleBondTop10HolderFieldHoldRatio  = "hold_ratio"
)

// Values accepted by the top10_cb_holders API.
var convertibleBondTop10HolderFields = []string{
	ConvertibleBondTop10HolderFieldTSCode,
	ConvertibleBondTop10HolderFieldEndDate,
	ConvertibleBondTop10HolderFieldHolderRank,
	ConvertibleBondTop10HolderFieldHolderName,
	ConvertibleBondTop10HolderFieldHoldAmount,
	ConvertibleBondTop10HolderFieldHoldRatio,
}

// convertibleBondTop10HolderAPIName is the name of the top10_cb_holders API, it also keys the
// rate limit declared by the API in apiRateLimits.
const convertibleBondTop10HolderAPIName = "top10_cb_holders"

// ConvertibleBondTop10HolderParams holds the input parameters of the top10_cb_holders API.
// TSCode is required.
type ConvertibleBondTop10HolderParams struct {
	// TSCode is the TS code of a convertible bond, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Period is the last day of the report period, formatted as YYYYMMDD.
	Period string `json:"period,omitempty"`
	// StartDate is the first day of the report period, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the report period, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *ConvertibleBondTop10HolderParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("top10_cb_holders: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("top10_cb_holders: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(convertibleBondTop10HolderAPIName, "period", p.Period); err != nil {
		return err
	}
	if err := validateDate(convertibleBondTop10HolderAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(convertibleBondTop10HolderAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(convertibleBondTop10HolderFields, field) {
			return fmt.Errorf("top10_cb_holders: unknown field %q", field)
		}
	}

	return nil
}

// ConvertibleBondTop10HolderItem is one row of the top10_cb_holders response.
type ConvertibleBondTop10HolderItem struct {
	TSCode     string  `json:"ts_code"`
	EndDate    string  `json:"end_date"`
	HolderRank int     `json:"holder_rank"`
	HolderName string  `json:"holder_name"`
	HoldAmount float64 `json:"hold_amount"`
	HoldRatio  float64 `json:"hold_ratio"`
}

// ConvertibleBondTop10HolderList is a list of top10_cb_holders rows.
type ConvertibleBondTop10HolderList []*ConvertibleBondTop10HolderItem

// ConvertibleBondTop10Holder returns the ten largest holders of the
// convertible bonds.
//
// API: top10_cb_holders, see https://tushare.pro/document/2?doc_id=459.
// The API requires 5000 points, requires ts_code and returns at most 3000 rows
// per request. It documents no limit and offset, so the request is not
// paginated, and no frequency limit, so it falls back to the base rate limit
// of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) ConvertibleBondTop10Holder(ctx context.Context, params *ConvertibleBondTop10HolderParams, opts ...*RequestOption) (ConvertibleBondTop10HolderList, error) {
	if params == nil {
		params = &ConvertibleBondTop10HolderParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: convertibleBondTop10HolderAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(ConvertibleBondTop10HolderList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
