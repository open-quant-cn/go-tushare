package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the irm_qa_sz response.
const (
	InvestorQASZSEFieldTSCode    = "ts_code"
	InvestorQASZSEFieldName      = "name"
	InvestorQASZSEFieldTradeDate = "trade_date"
	InvestorQASZSEFieldQ         = "q"
	InvestorQASZSEFieldA         = "a"
	InvestorQASZSEFieldPubTime   = "pub_time"
	InvestorQASZSEFieldIndustry  = "industry"
)

// Values accepted by the irm_qa_sz API.
var (
	investorQASZSEFields = []string{
		InvestorQASZSEFieldTSCode,
		InvestorQASZSEFieldName,
		InvestorQASZSEFieldTradeDate,
		InvestorQASZSEFieldQ,
		InvestorQASZSEFieldA,
		InvestorQASZSEFieldPubTime,
		InvestorQASZSEFieldIndustry,
	}
)

// investorQASZSEAPIName is the name of the irm_qa_sz API, it also keys the
// rate limit declared by the API in apiRateLimits.
const investorQASZSEAPIName = "irm_qa_sz"

// InvestorQASZSEParams holds the input parameters of the irm_qa_sz API. Every
// parameter is optional.
type InvestorQASZSEParams struct {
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
func (p *InvestorQASZSEParams) validate() error {
	if err := validateDate(investorQASZSEAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(investorQASZSEAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(investorQASZSEAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(investorQASZSEFields, field) {
			return fmt.Errorf("irm_qa_sz: unknown field %q", field)
		}
	}

	return nil
}

// InvestorQASZSEItem is one row of the irm_qa_sz response.
type InvestorQASZSEItem struct {
	TSCode    string `json:"ts_code"`
	Name      string `json:"name"`
	TradeDate string `json:"trade_date"`
	Q         string `json:"q"`
	A         string `json:"a"`
	PubTime   string `json:"pub_time"`
	Industry  string `json:"industry"`
}

// InvestorQASZSEList is a list of irm_qa_sz rows.
type InvestorQASZSEList []*InvestorQASZSEItem

// InvestorQASZSE returns the questions of the investors and the answers of
// the board secretaries on the interactive platform of the Shenzhen Stock
// Exchange.
//
// API: irm_qa_sz, see https://tushare.pro/document/2?doc_id=367.
// The API requires a separately granted permission and returns at most 3000
// rows per request. It documents no limit and offset, so the request is not
// paginated. It documents no frequency limit, so it falls back to the base
// rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *CorpusAPI) InvestorQASZSE(ctx context.Context, params *InvestorQASZSEParams, opts ...*RequestOption) (InvestorQASZSEList, error) {
	if params == nil {
		params = &InvestorQASZSEParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: investorQASZSEAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(InvestorQASZSEList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
