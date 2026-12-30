package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the irm_qa_sh response.
const (
	InvestorQASSEFieldTSCode    = "ts_code"
	InvestorQASSEFieldName      = "name"
	InvestorQASSEFieldTradeDate = "trade_date"
	InvestorQASSEFieldQ         = "q"
	InvestorQASSEFieldA         = "a"
	InvestorQASSEFieldPubTime   = "pub_time"
)

// Values accepted by the irm_qa_sh API.
var (
	investorQASSEFields = []string{
		InvestorQASSEFieldTSCode,
		InvestorQASSEFieldName,
		InvestorQASSEFieldTradeDate,
		InvestorQASSEFieldQ,
		InvestorQASSEFieldA,
		InvestorQASSEFieldPubTime,
	}
)

// investorQASSEAPIName is the name of the irm_qa_sh API, it also keys the
// rate limit declared by the API in apiRateLimits.
const investorQASSEAPIName = "irm_qa_sh"

// InvestorQASSEParams holds the input parameters of the irm_qa_sh API. Every
// parameter is optional.
type InvestorQASSEParams struct {
	// TSCode is the TS stock code.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// PubStart is the first publication moment of the range, formatted as
	// YYYY-MM-DD HH:MM:SS.
	PubStart string `json:"pub_start,omitempty"`
	// PubEnd is the last publication moment of the range, formatted as YYYY-MM-DD
	// HH:MM:SS.
	PubEnd string `json:"pub_end,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *InvestorQASSEParams) validate() error {
	if err := validateDate(investorQASSEAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(investorQASSEAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(investorQASSEAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(investorQASSEFields, field) {
			return fmt.Errorf("irm_qa_sh: unknown field %q", field)
		}
	}

	return nil
}

// InvestorQASSEItem is one row of the irm_qa_sh response.
type InvestorQASSEItem struct {
	TSCode    string `json:"ts_code"`
	Name      string `json:"name"`
	TradeDate string `json:"trade_date"`
	Q         string `json:"q"`
	A         string `json:"a"`
	PubTime   string `json:"pub_time"`
}

// InvestorQASSEList is a list of irm_qa_sh rows.
type InvestorQASSEList []*InvestorQASSEItem

// InvestorQASSE returns the questions of the investors and the answers of the
// board secretaries on the e-interactive platform of the Shanghai Stock
// Exchange.
//
// API: irm_qa_sh, see https://tushare.pro/document/2?doc_id=366.
// The API requires a separately granted permission and returns at most 3000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *CorpusAPI) InvestorQASSE(ctx context.Context, params *InvestorQASSEParams, opts ...*RequestOption) (InvestorQASSEList, error) {
	if params == nil {
		params = &InvestorQASSEParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: investorQASSEAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(InvestorQASSEList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
