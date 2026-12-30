package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the moneyflow_ind_ths response.
const (
	StockDailyIndustryMoneyFlowTHSFieldTradeDate      = "trade_date"
	StockDailyIndustryMoneyFlowTHSFieldTSCode         = "ts_code"
	StockDailyIndustryMoneyFlowTHSFieldIndustry       = "industry"
	StockDailyIndustryMoneyFlowTHSFieldLeadStock      = "lead_stock"
	StockDailyIndustryMoneyFlowTHSFieldClose          = "close"
	StockDailyIndustryMoneyFlowTHSFieldPctChange      = "pct_change"
	StockDailyIndustryMoneyFlowTHSFieldCompanyNum     = "company_num"
	StockDailyIndustryMoneyFlowTHSFieldPctChangeStock = "pct_change_stock"
	StockDailyIndustryMoneyFlowTHSFieldClosePrice     = "close_price"
	StockDailyIndustryMoneyFlowTHSFieldNetBuyAmount   = "net_buy_amount"
	StockDailyIndustryMoneyFlowTHSFieldNetSellAmount  = "net_sell_amount"
	StockDailyIndustryMoneyFlowTHSFieldNetAmount      = "net_amount"
)

// Values accepted by the moneyflow_ind_ths API.
var StockDailyIndustryMoneyFlowTHSFields = []string{
	StockDailyIndustryMoneyFlowTHSFieldTradeDate,
	StockDailyIndustryMoneyFlowTHSFieldTSCode,
	StockDailyIndustryMoneyFlowTHSFieldIndustry,
	StockDailyIndustryMoneyFlowTHSFieldLeadStock,
	StockDailyIndustryMoneyFlowTHSFieldClose,
	StockDailyIndustryMoneyFlowTHSFieldPctChange,
	StockDailyIndustryMoneyFlowTHSFieldCompanyNum,
	StockDailyIndustryMoneyFlowTHSFieldPctChangeStock,
	StockDailyIndustryMoneyFlowTHSFieldClosePrice,
	StockDailyIndustryMoneyFlowTHSFieldNetBuyAmount,
	StockDailyIndustryMoneyFlowTHSFieldNetSellAmount,
	StockDailyIndustryMoneyFlowTHSFieldNetAmount,
}

// StockDailyIndustryMoneyFlowTHSAPIName is the name of the moneyflow_ind_ths API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockDailyIndustryMoneyFlowTHSAPIName = "moneyflow_ind_ths"

// StockDailyIndustryMoneyFlowTHSParams holds the input parameters of the moneyflow_ind_ths API.
// Every parameter is optional.
type StockDailyIndustryMoneyFlowTHSParams struct {
	// TSCode is the code of the industry board, the API does not document its format, so it is sent as is.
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
func (p *StockDailyIndustryMoneyFlowTHSParams) validate() error {
	if err := validateDate(StockDailyIndustryMoneyFlowTHSAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyIndustryMoneyFlowTHSAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockDailyIndustryMoneyFlowTHSAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockDailyIndustryMoneyFlowTHSFields, field) {
			return fmt.Errorf("moneyflow_ind_ths: unknown field %q", field)
		}
	}

	return nil
}

// StockDailyIndustryMoneyFlowTHSItem is one row of the moneyflow_ind_ths response.
type StockDailyIndustryMoneyFlowTHSItem struct {
	TradeDate      string  `json:"trade_date"`
	TSCode         string  `json:"ts_code"`
	Industry       string  `json:"industry"`
	LeadStock      string  `json:"lead_stock"`
	Close          float64 `json:"close"`
	PctChange      float64 `json:"pct_change"`
	CompanyNum     int     `json:"company_num"`
	PctChangeStock float64 `json:"pct_change_stock"`
	ClosePrice     float64 `json:"close_price"`
	NetBuyAmount   float64 `json:"net_buy_amount"`
	NetSellAmount  float64 `json:"net_sell_amount"`
	NetAmount      float64 `json:"net_amount"`
}

// StockDailyIndustryMoneyFlowTHSList is a list of moneyflow_ind_ths rows.
type StockDailyIndustryMoneyFlowTHSList []*StockDailyIndustryMoneyFlowTHSItem

// DailyIndustryMoneyFlowTHS returns the daily money flow of the industry
// boards published by Tonghuashun, the data starts on 2024-09-10 and is
// updated after the market closes.
//
// API: moneyflow_ind_ths, see https://tushare.pro/document/2?doc_id=343.
// The API requires 6000 points and returns at most 5000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) DailyIndustryMoneyFlowTHS(ctx context.Context, params *StockDailyIndustryMoneyFlowTHSParams, opts ...*RequestOption) (StockDailyIndustryMoneyFlowTHSList, error) {
	if params == nil {
		params = &StockDailyIndustryMoneyFlowTHSParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockDailyIndustryMoneyFlowTHSAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockDailyIndustryMoneyFlowTHSList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
