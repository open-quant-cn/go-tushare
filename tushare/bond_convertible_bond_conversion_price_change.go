package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cb_price_chg response.
const (
	ConvertibleBondConversionPriceChangeFieldTSCode              = "ts_code"
	ConvertibleBondConversionPriceChangeFieldBondShortName       = "bond_short_name"
	ConvertibleBondConversionPriceChangeFieldPublishDate         = "publish_date"
	ConvertibleBondConversionPriceChangeFieldChangeDate          = "change_date"
	ConvertibleBondConversionPriceChangeFieldConvertPriceInitial = "convert_price_initial"
	ConvertibleBondConversionPriceChangeFieldConvertPriceBef     = "convertprice_bef"
	ConvertibleBondConversionPriceChangeFieldConvertPriceAft     = "convertprice_aft"
)

// Values accepted by the cb_price_chg API.
var (
	ConvertibleBondConversionPriceChangeFields = []string{
		ConvertibleBondConversionPriceChangeFieldTSCode,
		ConvertibleBondConversionPriceChangeFieldBondShortName,
		ConvertibleBondConversionPriceChangeFieldPublishDate,
		ConvertibleBondConversionPriceChangeFieldChangeDate,
		ConvertibleBondConversionPriceChangeFieldConvertPriceInitial,
		ConvertibleBondConversionPriceChangeFieldConvertPriceBef,
		ConvertibleBondConversionPriceChangeFieldConvertPriceAft,
	}
)

// ConvertibleBondConversionPriceChangeAPIName is the name of the cb_price_chg API, it also keys the
// rate limit declared by the API in apiRateLimits.
const ConvertibleBondConversionPriceChangeAPIName = "cb_price_chg"

// ConvertibleBondConversionPriceChangeParams holds the input parameters of
// the cb_price_chg API. TSCode is required.
type ConvertibleBondConversionPriceChangeParams struct {
	// TSCode is one convertible bond code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *ConvertibleBondConversionPriceChangeParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("cb_price_chg: ts_code is required")
	}
	for _, field := range p.Fields {
		if !slices.Contains(ConvertibleBondConversionPriceChangeFields, field) {
			return fmt.Errorf("cb_price_chg: unknown field %q", field)
		}
	}

	return nil
}

// ConvertibleBondConversionPriceChangeItem is one row of the cb_price_chg response.
type ConvertibleBondConversionPriceChangeItem struct {
	TSCode              string  `json:"ts_code"`
	BondShortName       string  `json:"bond_short_name"`
	PublishDate         string  `json:"publish_date"`
	ChangeDate          string  `json:"change_date"`
	ConvertPriceInitial float64 `json:"convert_price_initial"`
	ConvertPriceBef     float64 `json:"convertprice_bef"`
	ConvertPriceAft     float64 `json:"convertprice_aft"`
}

// ConvertibleBondConversionPriceChangeList is a list of cb_price_chg rows.
type ConvertibleBondConversionPriceChangeList []*ConvertibleBondConversionPriceChangeItem

// ConvertibleBondConversionPriceChange returns the changes of the conversion
// price of a convertible bond.
//
// API: cb_price_chg, see https://tushare.pro/document/2?doc_id=246.
// The API requires a separately granted permission and returns at most 2000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) ConvertibleBondConversionPriceChange(ctx context.Context, params *ConvertibleBondConversionPriceChangeParams, opts ...*RequestOption) (ConvertibleBondConversionPriceChangeList, error) {
	if params == nil {
		params = &ConvertibleBondConversionPriceChangeParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: ConvertibleBondConversionPriceChangeAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(ConvertibleBondConversionPriceChangeList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
