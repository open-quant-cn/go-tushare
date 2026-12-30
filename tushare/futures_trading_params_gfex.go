package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_trade_param_gfe response.
const (
	FuturesTradingParamsGFEXFieldTSCode               = "ts_code"
	FuturesTradingParamsGFEXFieldTradeDate            = "trade_date"
	FuturesTradingParamsGFEXFieldExchange             = "exchange"
	FuturesTradingParamsGFEXFieldTradeType            = "trade_type"
	FuturesTradingParamsGFEXFieldType                 = "type"
	FuturesTradingParamsGFEXFieldSpecBuyRate          = "spec_buy_rate"
	FuturesTradingParamsGFEXFieldSpecBuy              = "spec_buy"
	FuturesTradingParamsGFEXFieldHedgeBuyRate         = "hedge_buy_rate"
	FuturesTradingParamsGFEXFieldHedgeBuy             = "hedge_buy"
	FuturesTradingParamsGFEXFieldRiseLimitRate        = "rise_limit_rate"
	FuturesTradingParamsGFEXFieldRiseLimit            = "rise_limit"
	FuturesTradingParamsGFEXFieldFallLimit            = "fall_limit"
	FuturesTradingParamsGFEXFieldAgentTotBuyPosiQuota = "agent_tot_buy_posi_quota"
	FuturesTradingParamsGFEXFieldSelfTotBuyPosiQuota  = "self_tot_buy_posi_quota"
	FuturesTradingParamsGFEXFieldClientBuyPosiQuota   = "client_buy_posi_quota"
	FuturesTradingParamsGFEXFieldSelfTotBuySerLimit   = "self_tot_buy_ser_limit"
	FuturesTradingParamsGFEXFieldClientBuySerLimit    = "client_buy_ser_limit"
)

// Values accepted by the fut_trade_param_gfe API.
var (
	FuturesTradingParamsGFEXFields = []string{
		FuturesTradingParamsGFEXFieldTSCode,
		FuturesTradingParamsGFEXFieldTradeDate,
		FuturesTradingParamsGFEXFieldExchange,
		FuturesTradingParamsGFEXFieldTradeType,
		FuturesTradingParamsGFEXFieldType,
		FuturesTradingParamsGFEXFieldSpecBuyRate,
		FuturesTradingParamsGFEXFieldSpecBuy,
		FuturesTradingParamsGFEXFieldHedgeBuyRate,
		FuturesTradingParamsGFEXFieldHedgeBuy,
		FuturesTradingParamsGFEXFieldRiseLimitRate,
		FuturesTradingParamsGFEXFieldRiseLimit,
		FuturesTradingParamsGFEXFieldFallLimit,
		FuturesTradingParamsGFEXFieldAgentTotBuyPosiQuota,
		FuturesTradingParamsGFEXFieldSelfTotBuyPosiQuota,
		FuturesTradingParamsGFEXFieldClientBuyPosiQuota,
		FuturesTradingParamsGFEXFieldSelfTotBuySerLimit,
		FuturesTradingParamsGFEXFieldClientBuySerLimit,
	}
)

// FuturesTradingParamsGFEXAPIName is the name of the fut_trade_param_gfe API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FuturesTradingParamsGFEXAPIName = "fut_trade_param_gfe"

// FuturesTradingParamsGFEXParams holds the input parameters of the
// fut_trade_param_gfe API. Every parameter is optional.
type FuturesTradingParamsGFEXParams struct {
	// TSCode is the TS contract code, for example SI2707.GFE.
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
func (p *FuturesTradingParamsGFEXParams) validate() error {
	if err := validateDate(FuturesTradingParamsGFEXAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(FuturesTradingParamsGFEXAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FuturesTradingParamsGFEXAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FuturesTradingParamsGFEXFields, field) {
			return fmt.Errorf("fut_trade_param_gfe: unknown field %q", field)
		}
	}

	return nil
}

// FuturesTradingParamsGFEXItem is one row of the fut_trade_param_gfe response.
type FuturesTradingParamsGFEXItem struct {
	TSCode               string   `json:"ts_code"`
	TradeDate            string   `json:"trade_date"`
	Exchange             Exchange `json:"exchange"`
	TradeType            string   `json:"trade_type"`
	Type                 string   `json:"type"`
	SpecBuyRate          float64  `json:"spec_buy_rate"`
	SpecBuy              float64  `json:"spec_buy"`
	HedgeBuyRate         float64  `json:"hedge_buy_rate"`
	HedgeBuy             float64  `json:"hedge_buy"`
	RiseLimitRate        float64  `json:"rise_limit_rate"`
	RiseLimit            float64  `json:"rise_limit"`
	FallLimit            float64  `json:"fall_limit"`
	AgentTotBuyPosiQuota float64  `json:"agent_tot_buy_posi_quota"`
	SelfTotBuyPosiQuota  float64  `json:"self_tot_buy_posi_quota"`
	ClientBuyPosiQuota   float64  `json:"client_buy_posi_quota"`
	SelfTotBuySerLimit   float64  `json:"self_tot_buy_ser_limit"`
	ClientBuySerLimit    float64  `json:"client_buy_ser_limit"`
}

// FuturesTradingParamsGFEXList is a list of fut_trade_param_gfe rows.
type FuturesTradingParamsGFEXList []*FuturesTradingParamsGFEXItem

// FuturesTradingParamsGFEX returns the daily trading parameters of the
// futures and options contracts of the Guangzhou Futures Exchange.
//
// API: fut_trade_param_gfe, see https://tushare.pro/document/2?doc_id=501.
// The API requires 5000 points and returns at most 3000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesTradingParamsGFEX(ctx context.Context, params *FuturesTradingParamsGFEXParams, opts ...*RequestOption) (FuturesTradingParamsGFEXList, error) {
	if params == nil {
		params = &FuturesTradingParamsGFEXParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FuturesTradingParamsGFEXAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesTradingParamsGFEXList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
