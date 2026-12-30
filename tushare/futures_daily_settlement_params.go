package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_settle response.
const (
	FuturesDailySettlementFieldTSCode             = "ts_code"
	FuturesDailySettlementFieldTradeDate          = "trade_date"
	FuturesDailySettlementFieldSettle             = "settle"
	FuturesDailySettlementFieldTradingFeeRate     = "trading_fee_rate"
	FuturesDailySettlementFieldTradingFee         = "trading_fee"
	FuturesDailySettlementFieldDeliveryFee        = "delivery_fee"
	FuturesDailySettlementFieldBHedgingMarginRate = "b_hedging_margin_rate"
	FuturesDailySettlementFieldSHedgingMarginRate = "s_hedging_margin_rate"
	FuturesDailySettlementFieldLongMarginRate     = "long_margin_rate"
	FuturesDailySettlementFieldShortMarginRate    = "short_margin_rate"
	FuturesDailySettlementFieldOffsetTodayFee     = "offset_today_fee"
	FuturesDailySettlementFieldExchange           = "exchange"
	FuturesDailySettlementFieldFeeUnit            = "fee_unit"
	FuturesDailySettlementFieldFeeType            = "fee_type"
)

// Values accepted by the fut_settle API.
var (
	FuturesDailySettlementExchanges = []Exchange{ExchangeCFFEX, ExchangeDCE, ExchangeCZCE, ExchangeSHFE, ExchangeINE, ExchangeGFEX}
	FuturesDailySettlementFields    = []string{
		FuturesDailySettlementFieldTSCode,
		FuturesDailySettlementFieldTradeDate,
		FuturesDailySettlementFieldSettle,
		FuturesDailySettlementFieldTradingFeeRate,
		FuturesDailySettlementFieldTradingFee,
		FuturesDailySettlementFieldDeliveryFee,
		FuturesDailySettlementFieldBHedgingMarginRate,
		FuturesDailySettlementFieldSHedgingMarginRate,
		FuturesDailySettlementFieldLongMarginRate,
		FuturesDailySettlementFieldShortMarginRate,
		FuturesDailySettlementFieldOffsetTodayFee,
		FuturesDailySettlementFieldExchange,
		FuturesDailySettlementFieldFeeUnit,
		FuturesDailySettlementFieldFeeType,
	}
)

// FuturesDailySettlementAPIName is the name of the fut_settle API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FuturesDailySettlementAPIName = "fut_settle"

// FuturesDailySettlementParams holds the input parameters of the fut_settle
// API. One of TradeDate and TSCode is required.
type FuturesDailySettlementParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS contract code, for example CU2501.SHF.
	TSCode string `json:"ts_code,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Exchange is the exchange code of the contracts.
	Exchange Exchange `json:"exchange,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FuturesDailySettlementParams) validate() error {
	if p.TradeDate == "" && p.TSCode == "" {
		return fmt.Errorf("fut_settle: trade_date or ts_code is required")
	}
	if err := validateDate(FuturesDailySettlementAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(FuturesDailySettlementAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FuturesDailySettlementAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(FuturesDailySettlementExchanges, p.Exchange) {
		return fmt.Errorf("fut_settle: invalid exchange %q", p.Exchange)
	}
	for _, field := range p.Fields {
		if !slices.Contains(FuturesDailySettlementFields, field) {
			return fmt.Errorf("fut_settle: unknown field %q", field)
		}
	}

	return nil
}

// FuturesDailySettlementItem is one row of the fut_settle response.
type FuturesDailySettlementItem struct {
	TSCode             string   `json:"ts_code"`
	TradeDate          string   `json:"trade_date"`
	Settle             float64  `json:"settle"`
	TradingFeeRate     float64  `json:"trading_fee_rate"`
	TradingFee         float64  `json:"trading_fee"`
	DeliveryFee        float64  `json:"delivery_fee"`
	BHedgingMarginRate float64  `json:"b_hedging_margin_rate"`
	SHedgingMarginRate float64  `json:"s_hedging_margin_rate"`
	LongMarginRate     float64  `json:"long_margin_rate"`
	ShortMarginRate    float64  `json:"short_margin_rate"`
	OffsetTodayFee     float64  `json:"offset_today_fee"`
	Exchange           Exchange `json:"exchange"`
	FeeUnit            string   `json:"fee_unit"`
	FeeType            string   `json:"fee_type"`
}

// FuturesDailySettlementList is a list of fut_settle rows.
type FuturesDailySettlementList []*FuturesDailySettlementItem

// FuturesDailySettlementParams returns the daily settlement parameters of the
// futures contracts, including the settlement price, the trading and delivery
// fees and the margin rates.
//
// API: fut_settle, see https://tushare.pro/document/2?doc_id=141.
// The API requires 2000 points and returns at most 1600 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The settlement price of the China Financial Futures Exchange is returned by
// FuturesDailyBar.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesDailySettlementParams(ctx context.Context, params *FuturesDailySettlementParams, opts ...*RequestOption) (FuturesDailySettlementList, error) {
	if params == nil {
		params = &FuturesDailySettlementParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FuturesDailySettlementAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesDailySettlementList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
