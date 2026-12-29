package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_holding response.
const (
	FuturesDailyPositionRankingFieldTradeDate = "trade_date"
	FuturesDailyPositionRankingFieldSymbol    = "symbol"
	FuturesDailyPositionRankingFieldBroker    = "broker"
	FuturesDailyPositionRankingFieldVol       = "vol"
	FuturesDailyPositionRankingFieldVolChg    = "vol_chg"
	FuturesDailyPositionRankingFieldLongHld   = "long_hld"
	FuturesDailyPositionRankingFieldLongChg   = "long_chg"
	FuturesDailyPositionRankingFieldShortHld  = "short_hld"
	FuturesDailyPositionRankingFieldShortChg  = "short_chg"
	FuturesDailyPositionRankingFieldExchange  = "exchange"
)

// Values accepted by the fut_holding API.
var (
	futuresDailyPositionRankingExchanges = []Exchange{ExchangeCFFEX, ExchangeDCE, ExchangeCZCE, ExchangeSHFE, ExchangeINE, ExchangeGFEX}
	futuresDailyPositionRankingFields    = []string{
		FuturesDailyPositionRankingFieldTradeDate,
		FuturesDailyPositionRankingFieldSymbol,
		FuturesDailyPositionRankingFieldBroker,
		FuturesDailyPositionRankingFieldVol,
		FuturesDailyPositionRankingFieldVolChg,
		FuturesDailyPositionRankingFieldLongHld,
		FuturesDailyPositionRankingFieldLongChg,
		FuturesDailyPositionRankingFieldShortHld,
		FuturesDailyPositionRankingFieldShortChg,
		FuturesDailyPositionRankingFieldExchange,
	}
)

// futuresDailyPositionRankingAPIName is the name of the fut_holding API, it also keys the
// rate limit declared by the API in apiRateLimits.
const futuresDailyPositionRankingAPIName = "fut_holding"

// FuturesDailyPositionRankingParams holds the input parameters of the
// fut_holding API. One of TradeDate and Symbol is required.
type FuturesDailyPositionRankingParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// Symbol is the code of the contract or of the product, for example C1905.
	Symbol string `json:"symbol,omitempty"`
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
func (p *FuturesDailyPositionRankingParams) validate() error {
	if p.TradeDate == "" && p.Symbol == "" {
		return fmt.Errorf("fut_holding: trade_date or symbol is required")
	}
	if err := validateDate(futuresDailyPositionRankingAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(futuresDailyPositionRankingAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(futuresDailyPositionRankingAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(futuresDailyPositionRankingExchanges, p.Exchange) {
		return fmt.Errorf("fut_holding: invalid exchange %q", p.Exchange)
	}
	for _, field := range p.Fields {
		if !slices.Contains(futuresDailyPositionRankingFields, field) {
			return fmt.Errorf("fut_holding: unknown field %q", field)
		}
	}

	return nil
}

// FuturesDailyPositionRankingItem is one row of the fut_holding response.
type FuturesDailyPositionRankingItem struct {
	TradeDate string   `json:"trade_date"`
	Symbol    string   `json:"symbol"`
	Broker    string   `json:"broker"`
	Vol       int      `json:"vol"`
	VolChg    int      `json:"vol_chg"`
	LongHld   int      `json:"long_hld"`
	LongChg   int      `json:"long_chg"`
	ShortHld  int      `json:"short_hld"`
	ShortChg  int      `json:"short_chg"`
	Exchange  Exchange `json:"exchange"`
}

// FuturesDailyPositionRankingList is a list of fut_holding rows.
type FuturesDailyPositionRankingList []*FuturesDailyPositionRankingItem

// FuturesDailyPositionRanking returns the daily ranking of the futures
// companies by trading volume and open interest, the contracts of the
// Shanghai International Energy Exchange are covered by the Shanghai Futures
// Exchange.
//
// API: fut_holding, see https://tushare.pro/document/2?doc_id=139.
// The API requires 2000 points and returns at most 2000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesDailyPositionRanking(ctx context.Context, params *FuturesDailyPositionRankingParams, opts ...*RequestOption) (FuturesDailyPositionRankingList, error) {
	if params == nil {
		params = &FuturesDailyPositionRankingParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: futuresDailyPositionRankingAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesDailyPositionRankingList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
