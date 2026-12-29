package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the opt_factor response.
const (
	OptionDailyRiskIndicatorsFieldTSCode       = "ts_code"
	OptionDailyRiskIndicatorsFieldTradeDate    = "trade_date"
	OptionDailyRiskIndicatorsFieldContractName = "contract_name"
	OptionDailyRiskIndicatorsFieldContractID   = "contract_id"
	OptionDailyRiskIndicatorsFieldSymbol       = "symbol"
	OptionDailyRiskIndicatorsFieldCallPut      = "call_put"
	OptionDailyRiskIndicatorsFieldDelta        = "delta"
	OptionDailyRiskIndicatorsFieldGamma        = "gamma"
	OptionDailyRiskIndicatorsFieldTheta        = "theta"
	OptionDailyRiskIndicatorsFieldVega         = "vega"
	OptionDailyRiskIndicatorsFieldRho          = "rho"
)

// Values accepted by the opt_factor API.
var (
	optionDailyRiskIndicatorsFields = []string{
		OptionDailyRiskIndicatorsFieldTSCode,
		OptionDailyRiskIndicatorsFieldTradeDate,
		OptionDailyRiskIndicatorsFieldContractName,
		OptionDailyRiskIndicatorsFieldContractID,
		OptionDailyRiskIndicatorsFieldSymbol,
		OptionDailyRiskIndicatorsFieldCallPut,
		OptionDailyRiskIndicatorsFieldDelta,
		OptionDailyRiskIndicatorsFieldGamma,
		OptionDailyRiskIndicatorsFieldTheta,
		OptionDailyRiskIndicatorsFieldVega,
		OptionDailyRiskIndicatorsFieldRho,
	}
)

// optionDailyRiskIndicatorsAPIName is the name of the opt_factor API, it also keys the
// rate limit declared by the API in apiRateLimits.
const optionDailyRiskIndicatorsAPIName = "opt_factor"

// OptionDailyRiskIndicatorsParams holds the input parameters of the
// opt_factor API. Every parameter is optional.
type OptionDailyRiskIndicatorsParams struct {
	// TSCode is the TS contract code.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// CallPut selects the type of the options, the API documents the values 认购
	// and 认沽.
	CallPut string `json:"call_put,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *OptionDailyRiskIndicatorsParams) validate() error {
	if err := validateDate(optionDailyRiskIndicatorsAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(optionDailyRiskIndicatorsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(optionDailyRiskIndicatorsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(optionDailyRiskIndicatorsFields, field) {
			return fmt.Errorf("opt_factor: unknown field %q", field)
		}
	}

	return nil
}

// OptionDailyRiskIndicatorsItem is one row of the opt_factor response.
type OptionDailyRiskIndicatorsItem struct {
	TSCode       string  `json:"ts_code"`
	TradeDate    string  `json:"trade_date"`
	ContractName string  `json:"contract_name"`
	ContractID   string  `json:"contract_id"`
	Symbol       string  `json:"symbol"`
	CallPut      string  `json:"call_put"`
	Delta        float64 `json:"delta"`
	Gamma        float64 `json:"gamma"`
	Theta        float64 `json:"theta"`
	Vega         float64 `json:"vega"`
	Rho          float64 `json:"rho"`
}

// OptionDailyRiskIndicatorsList is a list of opt_factor rows.
type OptionDailyRiskIndicatorsList []*OptionDailyRiskIndicatorsItem

// OptionDailyRiskIndicators returns the daily risk indicators of the option
// contracts of the Shanghai and Shenzhen markets, the data starts in February
// 2015.
//
// API: opt_factor, see https://tushare.pro/document/2?doc_id=543.
// The API requires 6000 points and returns at most 6000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *OptionsAPI) OptionDailyRiskIndicators(ctx context.Context, params *OptionDailyRiskIndicatorsParams, opts ...*RequestOption) (OptionDailyRiskIndicatorsList, error) {
	if params == nil {
		params = &OptionDailyRiskIndicatorsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: optionDailyRiskIndicatorsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(OptionDailyRiskIndicatorsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
