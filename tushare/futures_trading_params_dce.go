package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_trade_param_dce response.
const (
	FuturesTradingParamsDCEFieldTSCode                      = "ts_code"
	FuturesTradingParamsDCEFieldTradeDate                   = "trade_date"
	FuturesTradingParamsDCEFieldExchange                    = "exchange"
	FuturesTradingParamsDCEFieldTradeType                   = "trade_type"
	FuturesTradingParamsDCEFieldType                        = "type"
	FuturesTradingParamsDCEFieldSpecBuyRate                 = "spec_buy_rate"
	FuturesTradingParamsDCEFieldSpecBuy                     = "spec_buy"
	FuturesTradingParamsDCEFieldHedgeBuyRate                = "hedge_buy_rate"
	FuturesTradingParamsDCEFieldHedgeBuy                    = "hedge_buy"
	FuturesTradingParamsDCEFieldRiseLimitRate               = "rise_limit_rate"
	FuturesTradingParamsDCEFieldRiseLimit                   = "rise_limit"
	FuturesTradingParamsDCEFieldFallLimit                   = "fall_limit"
	FuturesTradingParamsDCEFieldSelfTotBuyPosiQuota         = "self_tot_buy_posi_quota"
	FuturesTradingParamsDCEFieldClientBuyPosiQuota          = "client_buy_posi_quota"
	FuturesTradingParamsDCEFieldSelfTotBuyPosiQuotaSerLimit = "self_tot_buy_posi_quota_ser_limit"
	FuturesTradingParamsDCEFieldClientBuyPosiQuotaSerLimit  = "client_buy_posi_quota_ser_limit"
	FuturesTradingParamsDCEFieldFutCodeLimit                = "fut_code_limit"
	FuturesTradingParamsDCEFieldVarietyLimit                = "variety_limit"
)

// Values accepted by the fut_trade_param_dce API.
var (
	FuturesTradingParamsDCEFields = []string{
		FuturesTradingParamsDCEFieldTSCode,
		FuturesTradingParamsDCEFieldTradeDate,
		FuturesTradingParamsDCEFieldExchange,
		FuturesTradingParamsDCEFieldTradeType,
		FuturesTradingParamsDCEFieldType,
		FuturesTradingParamsDCEFieldSpecBuyRate,
		FuturesTradingParamsDCEFieldSpecBuy,
		FuturesTradingParamsDCEFieldHedgeBuyRate,
		FuturesTradingParamsDCEFieldHedgeBuy,
		FuturesTradingParamsDCEFieldRiseLimitRate,
		FuturesTradingParamsDCEFieldRiseLimit,
		FuturesTradingParamsDCEFieldFallLimit,
		FuturesTradingParamsDCEFieldSelfTotBuyPosiQuota,
		FuturesTradingParamsDCEFieldClientBuyPosiQuota,
		FuturesTradingParamsDCEFieldSelfTotBuyPosiQuotaSerLimit,
		FuturesTradingParamsDCEFieldClientBuyPosiQuotaSerLimit,
		FuturesTradingParamsDCEFieldFutCodeLimit,
		FuturesTradingParamsDCEFieldVarietyLimit,
	}
)

// FuturesTradingParamsDCEAPIName is the name of the fut_trade_param_dce API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FuturesTradingParamsDCEAPIName = "fut_trade_param_dce"

// FuturesTradingParamsDCEParams holds the input parameters of the
// fut_trade_param_dce API. Every parameter is optional.
type FuturesTradingParamsDCEParams struct {
	// TSCode is the TS contract code, for example BZ2609.DCE.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FuturesTradingParamsDCEParams) validate() error {
	if err := validateDate(FuturesTradingParamsDCEAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(FuturesTradingParamsDCEAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FuturesTradingParamsDCEAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FuturesTradingParamsDCEFields, field) {
			return fmt.Errorf("fut_trade_param_dce: unknown field %q", field)
		}
	}

	return nil
}

// FuturesTradingParamsDCEItem is one row of the fut_trade_param_dce response.
type FuturesTradingParamsDCEItem struct {
	TSCode                      string   `json:"ts_code"`
	TradeDate                   string   `json:"trade_date"`
	Exchange                    Exchange `json:"exchange"`
	TradeType                   string   `json:"trade_type"`
	Type                        string   `json:"type"`
	SpecBuyRate                 float64  `json:"spec_buy_rate"`
	SpecBuy                     float64  `json:"spec_buy"`
	HedgeBuyRate                float64  `json:"hedge_buy_rate"`
	HedgeBuy                    float64  `json:"hedge_buy"`
	RiseLimitRate               float64  `json:"rise_limit_rate"`
	RiseLimit                   float64  `json:"rise_limit"`
	FallLimit                   float64  `json:"fall_limit"`
	SelfTotBuyPosiQuota         float64  `json:"self_tot_buy_posi_quota"`
	ClientBuyPosiQuota          float64  `json:"client_buy_posi_quota"`
	SelfTotBuyPosiQuotaSerLimit float64  `json:"self_tot_buy_posi_quota_ser_limit"`
	ClientBuyPosiQuotaSerLimit  float64  `json:"client_buy_posi_quota_ser_limit"`
	FutCodeLimit                string   `json:"fut_code_limit"`
	VarietyLimit                string   `json:"variety_limit"`
}

// FuturesTradingParamsDCEList is a list of fut_trade_param_dce rows.
type FuturesTradingParamsDCEList []*FuturesTradingParamsDCEItem

// FuturesTradingParamsDCE returns the daily trading parameters of the futures
// and options contracts of the Dalian Commodity Exchange.
//
// API: fut_trade_param_dce, see https://tushare.pro/document/2?doc_id=502.
// The API requires 5000 points and returns at most 3000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesTradingParamsDCE(ctx context.Context, params *FuturesTradingParamsDCEParams, opts ...*RequestOption) (FuturesTradingParamsDCEList, error) {
	if params == nil {
		params = &FuturesTradingParamsDCEParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FuturesTradingParamsDCEAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesTradingParamsDCEList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
