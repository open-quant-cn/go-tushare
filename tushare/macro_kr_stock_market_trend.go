package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_trend_kofia response.
const (
	KRStockMarketTrendFieldTradeDate = "trade_date"
	KRStockMarketTrendFieldCategory  = "category"
	KRStockMarketTrendFieldMetric    = "metric"
	KRStockMarketTrendFieldKospi     = "kospi"
	KRStockMarketTrendFieldKosdaq    = "kosdaq"
	KRStockMarketTrendFieldKOtc      = "k_otc"
)

// Values accepted by the stk_trend_kofia API.
var KrStockMarketTrendFields = []string{
	KRStockMarketTrendFieldTradeDate,
	KRStockMarketTrendFieldCategory,
	KRStockMarketTrendFieldMetric,
	KRStockMarketTrendFieldKospi,
	KRStockMarketTrendFieldKosdaq,
	KRStockMarketTrendFieldKOtc,
}

// KrStockMarketTrendAPIName is the name of the stk_trend_kofia API, it also keys the
// rate limit declared by the API in apiRateLimits.
const KrStockMarketTrendAPIName = "stk_trend_kofia"

// KRStockMarketTrendParams holds the input parameters of the stk_trend_kofia API.
// Every parameter is optional.
type KRStockMarketTrendParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *KRStockMarketTrendParams) validate() error {
	if err := validateDate(KrStockMarketTrendAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(KrStockMarketTrendAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(KrStockMarketTrendAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(KrStockMarketTrendFields, field) {
			return fmt.Errorf("stk_trend_kofia: unknown field %q", field)
		}
	}

	return nil
}

// KRStockMarketTrendItem is one row of the stk_trend_kofia response.
type KRStockMarketTrendItem struct {
	TradeDate string  `json:"trade_date"`
	Category  string  `json:"category"`
	Metric    string  `json:"metric"`
	Kospi     float64 `json:"kospi"`
	Kosdaq    float64 `json:"kosdaq"`
	KOtc      float64 `json:"k_otc"`
}

// KRStockMarketTrendList is a list of stk_trend_kofia rows.
type KRStockMarketTrendList []*KRStockMarketTrendItem

// KRStockMarketTrend returns the daily snapshot of the Korean stock market, the
// price indexes, the trading size and the market capitalization are returned.
//
// API: stk_trend_kofia, see https://tushare.pro/document/2?doc_id=509.
// The API requires 5000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) KRStockMarketTrend(ctx context.Context, params *KRStockMarketTrendParams, opts ...*RequestOption) (KRStockMarketTrendList, error) {
	if params == nil {
		params = &KRStockMarketTrendParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: KrStockMarketTrendAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(KRStockMarketTrendList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
