package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the opt_undl response.
const (
	OptionProductFieldTSCode           = "ts_code"
	OptionProductFieldUndlCode         = "undl_code"
	OptionProductFieldUlaCode          = "ulacode"
	OptionProductFieldUndlName         = "undl_name"
	OptionProductFieldOptName          = "opt_name"
	OptionProductFieldEffectDate       = "effect_date"
	OptionProductFieldOutDate          = "out_date"
	OptionProductFieldExchange         = "exchange"
	OptionProductFieldCallPut          = "call_put"
	OptionProductFieldOptType          = "opt_type"
	OptionProductFieldContractSize     = "contract_size"
	OptionProductFieldOrderUnit        = "order_unit"
	OptionProductFieldExpireMonthRule  = "expire_month_rule"
	OptionProductFieldStrikeRule       = "strike_rule"
	OptionProductFieldExerciseType     = "exercise_type"
	OptionProductFieldSettleType       = "settle_type"
	OptionProductFieldExerciseDateDesc = "exercise_date_desc"
	OptionProductFieldTradeTimeDesc    = "trade_time_desc"
	OptionProductFieldTick             = "tick"
	OptionProductFieldPriceLimitRule   = "price_limit_rule"
	OptionProductFieldOptStatus        = "opt_status"
	OptionProductFieldContractSizeUnit = "contract_size_unit"
)

// Values accepted by the opt_undl API.
var (
	OptionProductStatuses  = []OptionProductStatus{OptionProductStatusNormal, OptionProductStatusSuspended, OptionProductStatusTerminated}
	OptionProductExchanges = []Exchange{ExchangeSSE, ExchangeSZSE, ExchangeCZCE, ExchangeSHFE, ExchangeDCE, ExchangeCFFEX}
	OptionProductFields    = []string{
		OptionProductFieldTSCode,
		OptionProductFieldUndlCode,
		OptionProductFieldUlaCode,
		OptionProductFieldUndlName,
		OptionProductFieldOptName,
		OptionProductFieldEffectDate,
		OptionProductFieldOutDate,
		OptionProductFieldExchange,
		OptionProductFieldCallPut,
		OptionProductFieldOptType,
		OptionProductFieldContractSize,
		OptionProductFieldOrderUnit,
		OptionProductFieldExpireMonthRule,
		OptionProductFieldStrikeRule,
		OptionProductFieldExerciseType,
		OptionProductFieldSettleType,
		OptionProductFieldExerciseDateDesc,
		OptionProductFieldTradeTimeDesc,
		OptionProductFieldTick,
		OptionProductFieldPriceLimitRule,
		OptionProductFieldOptStatus,
		OptionProductFieldContractSizeUnit,
	}
)

// OptionProductAPIName is the name of the opt_undl API, it also keys the
// rate limit declared by the API in apiRateLimits.
const OptionProductAPIName = "opt_undl"

// OptionProductStatus is the listing status of an option product.
type OptionProductStatus string

// Values accepted by OptionProductStatus.
const (
	// OptionProductStatusNormal is a product that is listed normally.
	OptionProductStatusNormal OptionProductStatus = "L"
	// OptionProductStatusSuspended is a product whose trading is suspended.
	OptionProductStatusSuspended OptionProductStatus = "P"
	// OptionProductStatusTerminated is a product that is terminated.
	OptionProductStatusTerminated OptionProductStatus = "D"
)

// OptionProductParams holds the input parameters of the opt_undl API. Every
// parameter is optional.
type OptionProductParams struct {
	// TSCode is the code of the option product.
	TSCode string `json:"ts_code,omitempty"`
	// OptStatus filters the products on their listing status.
	OptStatus OptionProductStatus `json:"opt_status,omitempty"`
	// Exchange is the exchange code of the products.
	Exchange Exchange `json:"exchange,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *OptionProductParams) validate() error {
	if p.OptStatus != "" && !slices.Contains(OptionProductStatuses, p.OptStatus) {
		return fmt.Errorf("opt_undl: invalid opt_status %q", p.OptStatus)
	}
	if p.Exchange != "" && !slices.Contains(OptionProductExchanges, p.Exchange) {
		return fmt.Errorf("opt_undl: invalid exchange %q", p.Exchange)
	}
	for _, field := range p.Fields {
		if !slices.Contains(OptionProductFields, field) {
			return fmt.Errorf("opt_undl: unknown field %q", field)
		}
	}

	return nil
}

// OptionProductItem is one row of the opt_undl response.
type OptionProductItem struct {
	TSCode           string              `json:"ts_code"`
	UndlCode         string              `json:"undl_code"`
	UlaCode          string              `json:"ulacode"`
	UndlName         string              `json:"undl_name"`
	OptName          string              `json:"opt_name"`
	EffectDate       string              `json:"effect_date"`
	OutDate          string              `json:"out_date"`
	Exchange         Exchange            `json:"exchange"`
	CallPut          string              `json:"call_put"`
	OptType          string              `json:"opt_type"`
	ContractSize     float64             `json:"contract_size"`
	OrderUnit        string              `json:"order_unit"`
	ExpireMonthRule  string              `json:"expire_month_rule"`
	StrikeRule       string              `json:"strike_rule"`
	ExerciseType     string              `json:"exercise_type"`
	SettleType       string              `json:"settle_type"`
	ExerciseDateDesc string              `json:"exercise_date_desc"`
	TradeTimeDesc    string              `json:"trade_time_desc"`
	Tick             float64             `json:"tick"`
	PriceLimitRule   string              `json:"price_limit_rule"`
	OptStatus        OptionProductStatus `json:"opt_status"`
	ContractSizeUnit string              `json:"contract_size_unit"`
}

// OptionProductList is a list of opt_undl rows.
type OptionProductList []*OptionProductItem

// OptionProduct returns the static attributes of the option products of the
// stock exchanges and the futures exchanges, including the underlying, the
// contract specifications and the trading rules.
//
// API: opt_undl, see https://tushare.pro/document/2?doc_id=542.
// The API requires 5000 points and returns at most 100 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *OptionsAPI) OptionProduct(ctx context.Context, params *OptionProductParams, opts ...*RequestOption) (OptionProductList, error) {
	if params == nil {
		params = &OptionProductParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: OptionProductAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(OptionProductList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
