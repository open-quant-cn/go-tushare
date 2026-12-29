package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the moneyflow_cnt_ths response.
const (
	StockDailyConceptMoneyFlowTHSFieldTradeDate      = "trade_date"
	StockDailyConceptMoneyFlowTHSFieldTSCode         = "ts_code"
	StockDailyConceptMoneyFlowTHSFieldName           = "name"
	StockDailyConceptMoneyFlowTHSFieldLeadStock      = "lead_stock"
	StockDailyConceptMoneyFlowTHSFieldClosePrice     = "close_price"
	StockDailyConceptMoneyFlowTHSFieldPctChange      = "pct_change"
	StockDailyConceptMoneyFlowTHSFieldIndustryIndex  = "industry_index"
	StockDailyConceptMoneyFlowTHSFieldCompanyNum     = "company_num"
	StockDailyConceptMoneyFlowTHSFieldPctChangeStock = "pct_change_stock"
	StockDailyConceptMoneyFlowTHSFieldNetBuyAmount   = "net_buy_amount"
	StockDailyConceptMoneyFlowTHSFieldNetSellAmount  = "net_sell_amount"
	StockDailyConceptMoneyFlowTHSFieldNetAmount      = "net_amount"
)

// Values accepted by the moneyflow_cnt_ths API.
var stockDailyConceptMoneyFlowTHSFields = []string{
	StockDailyConceptMoneyFlowTHSFieldTradeDate,
	StockDailyConceptMoneyFlowTHSFieldTSCode,
	StockDailyConceptMoneyFlowTHSFieldName,
	StockDailyConceptMoneyFlowTHSFieldLeadStock,
	StockDailyConceptMoneyFlowTHSFieldClosePrice,
	StockDailyConceptMoneyFlowTHSFieldPctChange,
	StockDailyConceptMoneyFlowTHSFieldIndustryIndex,
	StockDailyConceptMoneyFlowTHSFieldCompanyNum,
	StockDailyConceptMoneyFlowTHSFieldPctChangeStock,
	StockDailyConceptMoneyFlowTHSFieldNetBuyAmount,
	StockDailyConceptMoneyFlowTHSFieldNetSellAmount,
	StockDailyConceptMoneyFlowTHSFieldNetAmount,
}

// stockDailyConceptMoneyFlowTHSAPIName is the name of the moneyflow_cnt_ths API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockDailyConceptMoneyFlowTHSAPIName = "moneyflow_cnt_ths"

// StockDailyConceptMoneyFlowTHSParams holds the input parameters of the moneyflow_cnt_ths API.
// Every parameter is optional.
type StockDailyConceptMoneyFlowTHSParams struct {
	// TSCode is the code of the concept board, the API does not document its format, so it is sent as is.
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
func (p *StockDailyConceptMoneyFlowTHSParams) validate() error {
	if err := validateDate(stockDailyConceptMoneyFlowTHSAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyConceptMoneyFlowTHSAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockDailyConceptMoneyFlowTHSAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockDailyConceptMoneyFlowTHSFields, field) {
			return fmt.Errorf("moneyflow_cnt_ths: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyConceptMoneyFlowTHSItem is one row of the moneyflow_cnt_ths response.
type StockDailyConceptMoneyFlowTHSItem struct {
	TradeDate      string  `json:"trade_date"`
	TSCode         string  `json:"ts_code"`
	Name           string  `json:"name"`
	LeadStock      string  `json:"lead_stock"`
	ClosePrice     float64 `json:"close_price"`
	PctChange      float64 `json:"pct_change"`
	IndustryIndex  float64 `json:"industry_index"`
	CompanyNum     int     `json:"company_num"`
	PctChangeStock float64 `json:"pct_change_stock"`
	NetBuyAmount   float64 `json:"net_buy_amount"`
	NetSellAmount  float64 `json:"net_sell_amount"`
	NetAmount      float64 `json:"net_amount"`
}

// StockDailyConceptMoneyFlowTHSList is a list of moneyflow_cnt_ths rows.
type StockDailyConceptMoneyFlowTHSList []*StockDailyConceptMoneyFlowTHSItem

// DailyConceptMoneyFlowTHS returns the daily money flow of the concept boards
// published by Tonghuashun.
//
// API: moneyflow_cnt_ths, see https://tushare.pro/document/2?doc_id=371.
// The API requires 6000 points and returns at most 5000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyConceptMoneyFlowTHS(ctx context.Context, params *StockDailyConceptMoneyFlowTHSParams, opts ...*RequestOption) (StockDailyConceptMoneyFlowTHSList, error) {
	if params == nil {
		params = &StockDailyConceptMoneyFlowTHSParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockDailyConceptMoneyFlowTHSAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyConceptMoneyFlowTHSList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
