package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the opt_basic response.
const (
	OptionContractBasicFieldTSCode        = "ts_code"
	OptionContractBasicFieldSymbol        = "symbol"
	OptionContractBasicFieldExchange      = "exchange"
	OptionContractBasicFieldName          = "name"
	OptionContractBasicFieldPerUnit       = "per_unit"
	OptionContractBasicFieldOptCode       = "opt_code"
	OptionContractBasicFieldOptType       = "opt_type"
	OptionContractBasicFieldCallPut       = "call_put"
	OptionContractBasicFieldExerciseType  = "exercise_type"
	OptionContractBasicFieldExercisePrice = "exercise_price"
	OptionContractBasicFieldOptMultiplier = "opt_multiplier"
	OptionContractBasicFieldSMonth        = "s_month"
	OptionContractBasicFieldMaturityDate  = "maturity_date"
	OptionContractBasicFieldListPrice     = "list_price"
	OptionContractBasicFieldListDate      = "list_date"
	OptionContractBasicFieldDelistDate    = "delist_date"
	OptionContractBasicFieldLastEDate     = "last_edate"
	OptionContractBasicFieldLastDDate     = "last_ddate"
	OptionContractBasicFieldQuoteUnit     = "quote_unit"
	OptionContractBasicFieldMinPriceChg   = "min_price_chg"
)

// Values accepted by the opt_basic API.
var (
	OptionContractBasicExchanges = []Exchange{ExchangeSSE, ExchangeSZSE, ExchangeCFFEX, ExchangeDCE, ExchangeSHFE, ExchangeCZCE}
	OptionContractBasicFields    = []string{
		OptionContractBasicFieldTSCode,
		OptionContractBasicFieldSymbol,
		OptionContractBasicFieldExchange,
		OptionContractBasicFieldName,
		OptionContractBasicFieldPerUnit,
		OptionContractBasicFieldOptCode,
		OptionContractBasicFieldOptType,
		OptionContractBasicFieldCallPut,
		OptionContractBasicFieldExerciseType,
		OptionContractBasicFieldExercisePrice,
		OptionContractBasicFieldOptMultiplier,
		OptionContractBasicFieldSMonth,
		OptionContractBasicFieldMaturityDate,
		OptionContractBasicFieldListPrice,
		OptionContractBasicFieldListDate,
		OptionContractBasicFieldDelistDate,
		OptionContractBasicFieldLastEDate,
		OptionContractBasicFieldLastDDate,
		OptionContractBasicFieldQuoteUnit,
		OptionContractBasicFieldMinPriceChg,
	}
)

// OptionContractBasicAPIName is the name of the opt_basic API, it also keys the
// rate limit declared by the API in apiRateLimits.
const OptionContractBasicAPIName = "opt_basic"

// OptionContractBasicParams holds the input parameters of the opt_basic API.
// Every parameter is optional.
type OptionContractBasicParams struct {
	// TSCode is the TS option code.
	TSCode string `json:"ts_code,omitempty"`
	// Exchange is the exchange code of the contracts.
	Exchange Exchange `json:"exchange,omitempty"`
	// ListDate is the listing day, formatted as YYYYMMDD.
	ListDate string `json:"list_date,omitempty"`
	// OptCode is the code of the underlying contract, for example OPP2207.DCE.
	OptCode string `json:"opt_code,omitempty"`
	// CallPut selects the type of the options, the API does not document its
	// values.
	CallPut string `json:"call_put,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *OptionContractBasicParams) validate() error {
	if p.Exchange != "" && !slices.Contains(OptionContractBasicExchanges, p.Exchange) {
		return fmt.Errorf("opt_basic: invalid exchange %q", p.Exchange)
	}
	if err := validateDate(OptionContractBasicAPIName, "list_date", p.ListDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(OptionContractBasicFields, field) {
			return fmt.Errorf("opt_basic: unknown field %q", field)
		}
	}

	return nil
}

// OptionContractBasicItem is one row of the opt_basic response.
type OptionContractBasicItem struct {
	TSCode        string   `json:"ts_code"`
	Symbol        string   `json:"symbol"`
	Exchange      Exchange `json:"exchange"`
	Name          string   `json:"name"`
	PerUnit       string   `json:"per_unit"`
	OptCode       string   `json:"opt_code"`
	OptType       string   `json:"opt_type"`
	CallPut       string   `json:"call_put"`
	ExerciseType  string   `json:"exercise_type"`
	ExercisePrice float64  `json:"exercise_price"`
	OptMultiplier float64  `json:"opt_multiplier"`
	SMonth        string   `json:"s_month"`
	MaturityDate  string   `json:"maturity_date"`
	ListPrice     float64  `json:"list_price"`
	ListDate      string   `json:"list_date"`
	DelistDate    string   `json:"delist_date"`
	LastEDate     string   `json:"last_edate"`
	LastDDate     string   `json:"last_ddate"`
	QuoteUnit     string   `json:"quote_unit"`
	MinPriceChg   string   `json:"min_price_chg"`
}

// OptionContractBasicList is a list of opt_basic rows.
type OptionContractBasicList []*OptionContractBasicItem

// OptionContractBasic returns the basic information of the option contracts.
//
// API: opt_basic, see https://tushare.pro/document/2?doc_id=158.
// The API requires 5000 points and documents neither a row limit nor a
// frequency limit. It documents no limit and offset, so the request is not
// paginated, and it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *OptionsAPI) OptionContractBasic(ctx context.Context, params *OptionContractBasicParams, opts ...*RequestOption) (OptionContractBasicList, error) {
	if params == nil {
		params = &OptionContractBasicParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: OptionContractBasicAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(OptionContractBasicList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
