package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the moneyflow_ths response.
const (
	StockDailyStockMoneyFlowTHSFieldTradeDate       = "trade_date"
	StockDailyStockMoneyFlowTHSFieldTSCode          = "ts_code"
	StockDailyStockMoneyFlowTHSFieldName            = "name"
	StockDailyStockMoneyFlowTHSFieldPctChange       = "pct_change"
	StockDailyStockMoneyFlowTHSFieldLatest          = "latest"
	StockDailyStockMoneyFlowTHSFieldNetAmount       = "net_amount"
	StockDailyStockMoneyFlowTHSFieldNetD5Amount     = "net_d5_amount"
	StockDailyStockMoneyFlowTHSFieldBuyLgAmount     = "buy_lg_amount"
	StockDailyStockMoneyFlowTHSFieldBuyLgAmountRate = "buy_lg_amount_rate"
	StockDailyStockMoneyFlowTHSFieldBuyMdAmount     = "buy_md_amount"
	StockDailyStockMoneyFlowTHSFieldBuyMdAmountRate = "buy_md_amount_rate"
	StockDailyStockMoneyFlowTHSFieldBuySmAmount     = "buy_sm_amount"
	StockDailyStockMoneyFlowTHSFieldBuySmAmountRate = "buy_sm_amount_rate"
)

// Values accepted by the moneyflow_ths API.
var stockDailyStockMoneyFlowTHSFields = []string{
	StockDailyStockMoneyFlowTHSFieldTradeDate,
	StockDailyStockMoneyFlowTHSFieldTSCode,
	StockDailyStockMoneyFlowTHSFieldName,
	StockDailyStockMoneyFlowTHSFieldPctChange,
	StockDailyStockMoneyFlowTHSFieldLatest,
	StockDailyStockMoneyFlowTHSFieldNetAmount,
	StockDailyStockMoneyFlowTHSFieldNetD5Amount,
	StockDailyStockMoneyFlowTHSFieldBuyLgAmount,
	StockDailyStockMoneyFlowTHSFieldBuyLgAmountRate,
	StockDailyStockMoneyFlowTHSFieldBuyMdAmount,
	StockDailyStockMoneyFlowTHSFieldBuyMdAmountRate,
	StockDailyStockMoneyFlowTHSFieldBuySmAmount,
	StockDailyStockMoneyFlowTHSFieldBuySmAmountRate,
}

// stockDailyStockMoneyFlowTHSAPIName is the name of the moneyflow_ths API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockDailyStockMoneyFlowTHSAPIName = "moneyflow_ths"

// StockDailyStockMoneyFlowTHSParams holds the input parameters of the moneyflow_ths API.
// Every parameter is optional.
type StockDailyStockMoneyFlowTHSParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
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
func (p *StockDailyStockMoneyFlowTHSParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("moneyflow_ths: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockDailyStockMoneyFlowTHSAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyStockMoneyFlowTHSAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyStockMoneyFlowTHSAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockDailyStockMoneyFlowTHSFields, field) {
			return fmt.Errorf("moneyflow_ths: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyStockMoneyFlowTHSItem is one row of the moneyflow_ths response.
type StockDailyStockMoneyFlowTHSItem struct {
	TradeDate       string  `json:"trade_date"`
	TSCode          string  `json:"ts_code"`
	Name            string  `json:"name"`
	PctChange       float64 `json:"pct_change"`
	Latest          float64 `json:"latest"`
	NetAmount       float64 `json:"net_amount"`
	NetD5Amount     float64 `json:"net_d5_amount"`
	BuyLgAmount     float64 `json:"buy_lg_amount"`
	BuyLgAmountRate float64 `json:"buy_lg_amount_rate"`
	BuyMdAmount     float64 `json:"buy_md_amount"`
	BuyMdAmountRate float64 `json:"buy_md_amount_rate"`
	BuySmAmount     float64 `json:"buy_sm_amount"`
	BuySmAmountRate float64 `json:"buy_sm_amount_rate"`
}

// StockDailyStockMoneyFlowTHSList is a list of moneyflow_ths rows.
type StockDailyStockMoneyFlowTHSList []*StockDailyStockMoneyFlowTHSItem

// DailyStockMoneyFlowTHS returns the daily money flow of the stocks published
// by Tonghuashun, the data starts on 2024-12-24 and is updated after the
// market closes.
//
// API: moneyflow_ths, see https://tushare.pro/document/2?doc_id=348.
// The API requires 6000 points and returns at most 6000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyStockMoneyFlowTHS(ctx context.Context, params *StockDailyStockMoneyFlowTHSParams, opts ...*RequestOption) (StockDailyStockMoneyFlowTHSList, error) {
	if params == nil {
		params = &StockDailyStockMoneyFlowTHSParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockDailyStockMoneyFlowTHSAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyStockMoneyFlowTHSList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
