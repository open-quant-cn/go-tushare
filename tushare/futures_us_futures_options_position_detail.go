package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_fut_cot_tff response.
const (
	USFuturesOptionsPositionDetailFieldTSCode        = "ts_code"
	USFuturesOptionsPositionDetailFieldReportDate    = "report_date"
	USFuturesOptionsPositionDetailFieldReportType    = "report_type"
	USFuturesOptionsPositionDetailFieldTraderType    = "trader_type"
	USFuturesOptionsPositionDetailFieldPubDate       = "pub_date"
	USFuturesOptionsPositionDetailFieldMarketName    = "market_name"
	USFuturesOptionsPositionDetailFieldExchange      = "exchange"
	USFuturesOptionsPositionDetailFieldProduct       = "product"
	USFuturesOptionsPositionDetailFieldAssetClass    = "asset_class"
	USFuturesOptionsPositionDetailFieldLongPos       = "long_pos"
	USFuturesOptionsPositionDetailFieldShortPos      = "short_pos"
	USFuturesOptionsPositionDetailFieldSpreadPos     = "spread_pos"
	USFuturesOptionsPositionDetailFieldLongChg       = "long_chg"
	USFuturesOptionsPositionDetailFieldShortChg      = "short_chg"
	USFuturesOptionsPositionDetailFieldSpreadChg     = "spread_chg"
	USFuturesOptionsPositionDetailFieldLongRatio     = "long_ratio"
	USFuturesOptionsPositionDetailFieldShortRatio    = "short_ratio"
	USFuturesOptionsPositionDetailFieldSpreadRatio   = "spread_ratio"
	USFuturesOptionsPositionDetailFieldLongTraders   = "long_traders"
	USFuturesOptionsPositionDetailFieldShortTraders  = "short_traders"
	USFuturesOptionsPositionDetailFieldSpreadTraders = "spread_traders"
	USFuturesOptionsPositionDetailFieldOpenInterest  = "open_interest"
	USFuturesOptionsPositionDetailFieldOIChg         = "oi_chg"
)

// Values accepted by the us_fut_cot_tff API.
var (
	usFuturesOptionsPositionDetailFields = []string{
		USFuturesOptionsPositionDetailFieldTSCode,
		USFuturesOptionsPositionDetailFieldReportDate,
		USFuturesOptionsPositionDetailFieldReportType,
		USFuturesOptionsPositionDetailFieldTraderType,
		USFuturesOptionsPositionDetailFieldPubDate,
		USFuturesOptionsPositionDetailFieldMarketName,
		USFuturesOptionsPositionDetailFieldExchange,
		USFuturesOptionsPositionDetailFieldProduct,
		USFuturesOptionsPositionDetailFieldAssetClass,
		USFuturesOptionsPositionDetailFieldLongPos,
		USFuturesOptionsPositionDetailFieldShortPos,
		USFuturesOptionsPositionDetailFieldSpreadPos,
		USFuturesOptionsPositionDetailFieldLongChg,
		USFuturesOptionsPositionDetailFieldShortChg,
		USFuturesOptionsPositionDetailFieldSpreadChg,
		USFuturesOptionsPositionDetailFieldLongRatio,
		USFuturesOptionsPositionDetailFieldShortRatio,
		USFuturesOptionsPositionDetailFieldSpreadRatio,
		USFuturesOptionsPositionDetailFieldLongTraders,
		USFuturesOptionsPositionDetailFieldShortTraders,
		USFuturesOptionsPositionDetailFieldSpreadTraders,
		USFuturesOptionsPositionDetailFieldOpenInterest,
		USFuturesOptionsPositionDetailFieldOIChg,
	}
)

// usFuturesOptionsPositionDetailAPIName is the name of the us_fut_cot_tff API, it also keys the
// rate limit declared by the API in apiRateLimits.
const usFuturesOptionsPositionDetailAPIName = "us_fut_cot_tff"

// USFuturesOptionsPositionDetailParams holds the input parameters of the
// us_fut_cot_tff API. Every parameter is optional.
type USFuturesOptionsPositionDetailParams struct {
	// TSCode is the code of the contract market.
	TSCode string `json:"ts_code,omitempty"`
	// PubDate is the publication day, formatted as YYYYMMDD.
	PubDate string `json:"pub_date,omitempty"`
	// StartDate is the first publication day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last publication day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Exchange filters the rows by exchange, for example CME.
	Exchange string `json:"exchange,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *USFuturesOptionsPositionDetailParams) validate() error {
	if err := validateDate(usFuturesOptionsPositionDetailAPIName, "pub_date", p.PubDate); err != nil {
		return err
	}
	if err := validateDate(usFuturesOptionsPositionDetailAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(usFuturesOptionsPositionDetailAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(usFuturesOptionsPositionDetailFields, field) {
			return fmt.Errorf("us_fut_cot_tff: unknown field %q", field)
		}
	}

	return nil
}

// USFuturesOptionsPositionDetailItem is one row of the us_fut_cot_tff response.
type USFuturesOptionsPositionDetailItem struct {
	TSCode        string  `json:"ts_code"`
	ReportDate    string  `json:"report_date"`
	ReportType    string  `json:"report_type"`
	TraderType    string  `json:"trader_type"`
	PubDate       string  `json:"pub_date"`
	MarketName    string  `json:"market_name"`
	Exchange      string  `json:"exchange"`
	Product       string  `json:"product"`
	AssetClass    string  `json:"asset_class"`
	LongPos       float64 `json:"long_pos"`
	ShortPos      float64 `json:"short_pos"`
	SpreadPos     float64 `json:"spread_pos"`
	LongChg       float64 `json:"long_chg"`
	ShortChg      float64 `json:"short_chg"`
	SpreadChg     float64 `json:"spread_chg"`
	LongRatio     float64 `json:"long_ratio"`
	ShortRatio    float64 `json:"short_ratio"`
	SpreadRatio   float64 `json:"spread_ratio"`
	LongTraders   int     `json:"long_traders"`
	ShortTraders  int     `json:"short_traders"`
	SpreadTraders int     `json:"spread_traders"`
	OpenInterest  float64 `json:"open_interest"`
	OIChg         float64 `json:"oi_chg"`
}

// USFuturesOptionsPositionDetailList is a list of us_fut_cot_tff rows.
type USFuturesOptionsPositionDetailList []*USFuturesOptionsPositionDetailItem

// USFuturesOptionsPositionDetail returns the positions of the financial
// futures and options disclosed by the weekly CFTC TFF report.
//
// API: us_fut_cot_tff, see https://tushare.pro/document/2?doc_id=558.
// The API requires a separately granted permission and returns at most 3000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) USFuturesOptionsPositionDetail(ctx context.Context, params *USFuturesOptionsPositionDetailParams, opts ...*RequestOption) (USFuturesOptionsPositionDetailList, error) {
	if params == nil {
		params = &USFuturesOptionsPositionDetailParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: usFuturesOptionsPositionDetailAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USFuturesOptionsPositionDetailList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
