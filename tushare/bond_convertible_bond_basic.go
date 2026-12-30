package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cb_basic response.
const (
	ConvertibleBondBasicFieldTSCode            = "ts_code"
	ConvertibleBondBasicFieldBondFullName      = "bond_full_name"
	ConvertibleBondBasicFieldBondShortName     = "bond_short_name"
	ConvertibleBondBasicFieldCbCode            = "cb_code"
	ConvertibleBondBasicFieldCbType            = "cb_type"
	ConvertibleBondBasicFieldStkCode           = "stk_code"
	ConvertibleBondBasicFieldStkShortName      = "stk_short_name"
	ConvertibleBondBasicFieldMaturity          = "maturity"
	ConvertibleBondBasicFieldPar               = "par"
	ConvertibleBondBasicFieldIssuePrice        = "issue_price"
	ConvertibleBondBasicFieldIssueSize         = "issue_size"
	ConvertibleBondBasicFieldRemainSize        = "remain_size"
	ConvertibleBondBasicFieldValueDate         = "value_date"
	ConvertibleBondBasicFieldMaturityDate      = "maturity_date"
	ConvertibleBondBasicFieldRateType          = "rate_type"
	ConvertibleBondBasicFieldCouponRate        = "coupon_rate"
	ConvertibleBondBasicFieldAddRate           = "add_rate"
	ConvertibleBondBasicFieldPayPerYear        = "pay_per_year"
	ConvertibleBondBasicFieldListDate          = "list_date"
	ConvertibleBondBasicFieldDelistDate        = "delist_date"
	ConvertibleBondBasicFieldExchange          = "exchange"
	ConvertibleBondBasicFieldConvStartDate     = "conv_start_date"
	ConvertibleBondBasicFieldConvEndDate       = "conv_end_date"
	ConvertibleBondBasicFieldConvStopDate      = "conv_stop_date"
	ConvertibleBondBasicFieldFirstConvPrice    = "first_conv_price"
	ConvertibleBondBasicFieldConvPrice         = "conv_price"
	ConvertibleBondBasicFieldRateClause        = "rate_clause"
	ConvertibleBondBasicFieldPutClause         = "put_clause"
	ConvertibleBondBasicFieldMaturityCallPrice = "maturity_call_price"
	ConvertibleBondBasicFieldMaturityPutPrice  = "maturity_put_price"
	ConvertibleBondBasicFieldCallClause        = "call_clause"
	ConvertibleBondBasicFieldResetClause       = "reset_clause"
	ConvertibleBondBasicFieldConvClause        = "conv_clause"
	ConvertibleBondBasicFieldGuarantor         = "guarantor"
	ConvertibleBondBasicFieldGuaranteeType     = "guarantee_type"
	ConvertibleBondBasicFieldIssueRating       = "issue_rating"
	ConvertibleBondBasicFieldNewestRating      = "newest_rating"
	ConvertibleBondBasicFieldRatingComp        = "rating_comp"
)

// Values accepted by the cb_basic API.
var ConvertibleBondBasicFields = []string{
	ConvertibleBondBasicFieldTSCode,
	ConvertibleBondBasicFieldBondFullName,
	ConvertibleBondBasicFieldBondShortName,
	ConvertibleBondBasicFieldCbCode,
	ConvertibleBondBasicFieldCbType,
	ConvertibleBondBasicFieldStkCode,
	ConvertibleBondBasicFieldStkShortName,
	ConvertibleBondBasicFieldMaturity,
	ConvertibleBondBasicFieldPar,
	ConvertibleBondBasicFieldIssuePrice,
	ConvertibleBondBasicFieldIssueSize,
	ConvertibleBondBasicFieldRemainSize,
	ConvertibleBondBasicFieldValueDate,
	ConvertibleBondBasicFieldMaturityDate,
	ConvertibleBondBasicFieldRateType,
	ConvertibleBondBasicFieldCouponRate,
	ConvertibleBondBasicFieldAddRate,
	ConvertibleBondBasicFieldPayPerYear,
	ConvertibleBondBasicFieldListDate,
	ConvertibleBondBasicFieldDelistDate,
	ConvertibleBondBasicFieldExchange,
	ConvertibleBondBasicFieldConvStartDate,
	ConvertibleBondBasicFieldConvEndDate,
	ConvertibleBondBasicFieldConvStopDate,
	ConvertibleBondBasicFieldFirstConvPrice,
	ConvertibleBondBasicFieldConvPrice,
	ConvertibleBondBasicFieldRateClause,
	ConvertibleBondBasicFieldPutClause,
	ConvertibleBondBasicFieldMaturityCallPrice,
	ConvertibleBondBasicFieldMaturityPutPrice,
	ConvertibleBondBasicFieldCallClause,
	ConvertibleBondBasicFieldResetClause,
	ConvertibleBondBasicFieldConvClause,
	ConvertibleBondBasicFieldGuarantor,
	ConvertibleBondBasicFieldGuaranteeType,
	ConvertibleBondBasicFieldIssueRating,
	ConvertibleBondBasicFieldNewestRating,
	ConvertibleBondBasicFieldRatingComp,
}

// ConvertibleBondBasicAPIName is the name of the cb_basic API, it also keys the
// rate limit declared by the API in apiRateLimits.
const ConvertibleBondBasicAPIName = "cb_basic"

// ConvertibleBondBasicParams holds the input parameters of the cb_basic API.
// Every parameter is optional.
type ConvertibleBondBasicParams struct {
	// TSCode is the TS code of a convertible bond, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// ListDate is the listing day, formatted as YYYYMMDD.
	ListDate string `json:"list_date,omitempty"`
	// Exchange selects the exchange the bonds are listed on, the API does not document the accepted values, so it is sent as is.
	Exchange string `json:"exchange,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *ConvertibleBondBasicParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("cb_basic: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(ConvertibleBondBasicAPIName, "list_date", p.ListDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(ConvertibleBondBasicFields, field) {
			return fmt.Errorf("cb_basic: unknown field %q", field)
		}
	}

	return nil
}

// ConvertibleBondBasicItem is one row of the cb_basic response.
type ConvertibleBondBasicItem struct {
	TSCode            string  `json:"ts_code"`
	BondFullName      string  `json:"bond_full_name"`
	BondShortName     string  `json:"bond_short_name"`
	CbCode            string  `json:"cb_code"`
	CbType            string  `json:"cb_type"`
	StkCode           string  `json:"stk_code"`
	StkShortName      string  `json:"stk_short_name"`
	Maturity          float64 `json:"maturity"`
	Par               float64 `json:"par"`
	IssuePrice        float64 `json:"issue_price"`
	IssueSize         float64 `json:"issue_size"`
	RemainSize        float64 `json:"remain_size"`
	ValueDate         string  `json:"value_date"`
	MaturityDate      string  `json:"maturity_date"`
	RateType          string  `json:"rate_type"`
	CouponRate        float64 `json:"coupon_rate"`
	AddRate           float64 `json:"add_rate"`
	PayPerYear        int     `json:"pay_per_year"`
	ListDate          string  `json:"list_date"`
	DelistDate        string  `json:"delist_date"`
	Exchange          string  `json:"exchange"`
	ConvStartDate     string  `json:"conv_start_date"`
	ConvEndDate       string  `json:"conv_end_date"`
	ConvStopDate      string  `json:"conv_stop_date"`
	FirstConvPrice    float64 `json:"first_conv_price"`
	ConvPrice         float64 `json:"conv_price"`
	RateClause        string  `json:"rate_clause"`
	PutClause         string  `json:"put_clause"`
	MaturityCallPrice float64 `json:"maturity_call_price"`
	MaturityPutPrice  float64 `json:"maturity_put_price"`
	CallClause        string  `json:"call_clause"`
	ResetClause       string  `json:"reset_clause"`
	ConvClause        string  `json:"conv_clause"`
	Guarantor         string  `json:"guarantor"`
	GuaranteeType     string  `json:"guarantee_type"`
	IssueRating       string  `json:"issue_rating"`
	NewestRating      string  `json:"newest_rating"`
	RatingComp        string  `json:"rating_comp"`
}

// ConvertibleBondBasicList is a list of cb_basic rows.
type ConvertibleBondBasicList []*ConvertibleBondBasicItem

// ConvertibleBondBasic returns the basic information of the convertible bonds,
// both the convertible bonds and the exchangeable bonds are returned.
//
// API: cb_basic, see https://tushare.pro/document/2?doc_id=185.
// The API requires 2000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) ConvertibleBondBasic(ctx context.Context, params *ConvertibleBondBasicParams, opts ...*RequestOption) (ConvertibleBondBasicList, error) {
	if params == nil {
		params = &ConvertibleBondBasicParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: ConvertibleBondBasicAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(ConvertibleBondBasicList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
