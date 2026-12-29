package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cb_call response.
const (
	ConvertibleBondRedemptionFieldTSCode       = "ts_code"
	ConvertibleBondRedemptionFieldCallType     = "call_type"
	ConvertibleBondRedemptionFieldIsCall       = "is_call"
	ConvertibleBondRedemptionFieldAnnDate      = "ann_date"
	ConvertibleBondRedemptionFieldCallDate     = "call_date"
	ConvertibleBondRedemptionFieldCallPrice    = "call_price"
	ConvertibleBondRedemptionFieldCallPriceTax = "call_price_tax"
	ConvertibleBondRedemptionFieldCallVol      = "call_vol"
	ConvertibleBondRedemptionFieldCallAmount   = "call_amount"
	ConvertibleBondRedemptionFieldPaymentDate  = "payment_date"
	ConvertibleBondRedemptionFieldCallRegDate  = "call_reg_date"
)

// Values accepted by the cb_call API.
var convertibleBondRedemptionFields = []string{
	ConvertibleBondRedemptionFieldTSCode,
	ConvertibleBondRedemptionFieldCallType,
	ConvertibleBondRedemptionFieldIsCall,
	ConvertibleBondRedemptionFieldAnnDate,
	ConvertibleBondRedemptionFieldCallDate,
	ConvertibleBondRedemptionFieldCallPrice,
	ConvertibleBondRedemptionFieldCallPriceTax,
	ConvertibleBondRedemptionFieldCallVol,
	ConvertibleBondRedemptionFieldCallAmount,
	ConvertibleBondRedemptionFieldPaymentDate,
	ConvertibleBondRedemptionFieldCallRegDate,
}

// convertibleBondRedemptionAPIName is the name of the cb_call API, it also keys the
// rate limit declared by the API in apiRateLimits.
const convertibleBondRedemptionAPIName = "cb_call"

// ConvertibleBondRedemptionParams holds the input parameters of the cb_call API.
// Every parameter is optional.
type ConvertibleBondRedemptionParams struct {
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
func (p *ConvertibleBondRedemptionParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("cb_call: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(convertibleBondRedemptionAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(convertibleBondRedemptionAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(convertibleBondRedemptionAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(convertibleBondRedemptionFields, field) {
			return fmt.Errorf("cb_call: unknown field %q", field)
		}
	}

	return nil
}

// ConvertibleBondRedemptionItem is one row of the cb_call response.
type ConvertibleBondRedemptionItem struct {
	TSCode       string  `json:"ts_code"`
	CallType     string  `json:"call_type"`
	IsCall       string  `json:"is_call"`
	AnnDate      string  `json:"ann_date"`
	CallDate     string  `json:"call_date"`
	CallPrice    float64 `json:"call_price"`
	CallPriceTax float64 `json:"call_price_tax"`
	CallVol      float64 `json:"call_vol"`
	CallAmount   float64 `json:"call_amount"`
	PaymentDate  string  `json:"payment_date"`
	CallRegDate  string  `json:"call_reg_date"`
}

// ConvertibleBondRedemptionList is a list of cb_call rows.
type ConvertibleBondRedemptionList []*ConvertibleBondRedemptionItem

// ConvertibleBondRedemption returns the redemption data of the convertible
// bonds, both the redemption at maturity and the forced redemption are
// returned.
//
// API: cb_call, see https://tushare.pro/document/2?doc_id=269.
// The API requires 5000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) ConvertibleBondRedemption(ctx context.Context, params *ConvertibleBondRedemptionParams, opts ...*RequestOption) (ConvertibleBondRedemptionList, error) {
	if params == nil {
		params = &ConvertibleBondRedemptionParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: convertibleBondRedemptionAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(ConvertibleBondRedemptionList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
