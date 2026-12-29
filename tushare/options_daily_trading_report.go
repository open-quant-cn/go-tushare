package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the opt_mkt_d response.
const (
	OptionDailyTradingReportFieldTSCode          = "ts_code"
	OptionDailyTradingReportFieldTradeDate       = "trade_date"
	OptionDailyTradingReportFieldUnderlyingName  = "underlying_name"
	OptionDailyTradingReportFieldExchange        = "exchange"
	OptionDailyTradingReportFieldContractNum     = "contract_num"
	OptionDailyTradingReportFieldTotalAmount     = "total_amount"
	OptionDailyTradingReportFieldTotalVol        = "total_vol"
	OptionDailyTradingReportFieldCallVol         = "call_vol"
	OptionDailyTradingReportFieldPutVol          = "put_vol"
	OptionDailyTradingReportFieldPutCallVolRatio = "put_call_vol_ratio"
	OptionDailyTradingReportFieldOITotal         = "oi_total"
	OptionDailyTradingReportFieldOICall          = "oi_call"
	OptionDailyTradingReportFieldOIPut           = "oi_put"
	OptionDailyTradingReportFieldPutCallOIRatio  = "put_call_oi_ratio"
)

// Values accepted by the opt_mkt_d API.
var (
	optionDailyTradingReportExchanges = []Exchange{ExchangeSSE, ExchangeSZSE}
	optionDailyTradingReportFields    = []string{
		OptionDailyTradingReportFieldTSCode,
		OptionDailyTradingReportFieldTradeDate,
		OptionDailyTradingReportFieldUnderlyingName,
		OptionDailyTradingReportFieldExchange,
		OptionDailyTradingReportFieldContractNum,
		OptionDailyTradingReportFieldTotalAmount,
		OptionDailyTradingReportFieldTotalVol,
		OptionDailyTradingReportFieldCallVol,
		OptionDailyTradingReportFieldPutVol,
		OptionDailyTradingReportFieldPutCallVolRatio,
		OptionDailyTradingReportFieldOITotal,
		OptionDailyTradingReportFieldOICall,
		OptionDailyTradingReportFieldOIPut,
		OptionDailyTradingReportFieldPutCallOIRatio,
	}
)

// optionDailyTradingReportAPIName is the name of the opt_mkt_d API, it also keys the
// rate limit declared by the API in apiRateLimits.
const optionDailyTradingReportAPIName = "opt_mkt_d"

// OptionDailyTradingReportParams holds the input parameters of the opt_mkt_d
// API. Every parameter is optional.
type OptionDailyTradingReportParams struct {
	// TSCode is the code of the underlying.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// Exchange is the exchange code of the underlyings.
	Exchange Exchange `json:"exchange,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *OptionDailyTradingReportParams) validate() error {
	if err := validateDate(optionDailyTradingReportAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(optionDailyTradingReportExchanges, p.Exchange) {
		return fmt.Errorf("opt_mkt_d: invalid exchange %q", p.Exchange)
	}
	if err := validateDate(optionDailyTradingReportAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(optionDailyTradingReportAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(optionDailyTradingReportFields, field) {
			return fmt.Errorf("opt_mkt_d: unknown field %q", field)
		}
	}

	return nil
}

// OptionDailyTradingReportItem is one row of the opt_mkt_d response.
type OptionDailyTradingReportItem struct {
	TSCode          string   `json:"ts_code"`
	TradeDate       string   `json:"trade_date"`
	UnderlyingName  string   `json:"underlying_name"`
	Exchange        Exchange `json:"exchange"`
	ContractNum     string   `json:"contract_num"`
	TotalAmount     float64  `json:"total_amount"`
	TotalVol        float64  `json:"total_vol"`
	CallVol         float64  `json:"call_vol"`
	PutVol          float64  `json:"put_vol"`
	PutCallVolRatio float64  `json:"put_call_vol_ratio"`
	OITotal         float64  `json:"oi_total"`
	OICall          float64  `json:"oi_call"`
	OIPut           float64  `json:"oi_put"`
	PutCallOIRatio  float64  `json:"put_call_oi_ratio"`
}

// OptionDailyTradingReportList is a list of opt_mkt_d rows.
type OptionDailyTradingReportList []*OptionDailyTradingReportItem

// OptionDailyTradingReport returns the daily trading and open interest
// summary of the option underlyings of the Shanghai and Shenzhen exchanges,
// the data starts in February 2015.
//
// API: opt_mkt_d, see https://tushare.pro/document/2?doc_id=544.
// The API requires 6000 points and returns at most 3000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *OptionsAPI) OptionDailyTradingReport(ctx context.Context, params *OptionDailyTradingReportParams, opts ...*RequestOption) (OptionDailyTradingReportList, error) {
	if params == nil {
		params = &OptionDailyTradingReportParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: optionDailyTradingReportAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(OptionDailyTradingReportList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
