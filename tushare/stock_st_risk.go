package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the st response.
const (
	StockSTRiskFieldTSCode    = "ts_code"
	StockSTRiskFieldName      = "name"
	StockSTRiskFieldPubDate   = "pub_date"
	StockSTRiskFieldImpDate   = "imp_date"
	StockSTRiskFieldSTType    = "st_type"
	StockSTRiskFieldSTReason  = "st_reason"
	StockSTRiskFieldSTExplain = "st_explain"
)

// Values accepted by the st API.
var StockSTRiskFields = []string{
	StockSTRiskFieldTSCode,
	StockSTRiskFieldName,
	StockSTRiskFieldPubDate,
	StockSTRiskFieldImpDate,
	StockSTRiskFieldSTType,
	StockSTRiskFieldSTReason,
	StockSTRiskFieldSTExplain,
}

// StockSTRiskAPIName is the name of the st API, it also keys the rate limit
// declared by the API in apiRateLimits.
const StockSTRiskAPIName = "st"

// StockSTRiskParams holds the input parameters of the st API.
type StockSTRiskParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// PubDate is the publication date of the change, formatted as YYYYMMDD.
	PubDate string `json:"pub_date,omitempty"`
	// ImpDate is the implementation date of the change, formatted as YYYYMMDD.
	ImpDate string `json:"imp_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockSTRiskParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("st: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockSTRiskAPIName, "pub_date", p.PubDate); err != nil {
		return err
	}
	if err := validateDate(StockSTRiskAPIName, "imp_date", p.ImpDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockSTRiskFields, field) {
			return fmt.Errorf("st: unknown field %q", field)
		}
	}

	return nil
}

// StockSTRiskItem is one row of the st response.
type StockSTRiskItem struct {
	TSCode    string `json:"ts_code"`
	Name      string `json:"name"`
	PubDate   string `json:"pub_date"`
	ImpDate   string `json:"imp_date"`
	STType    string `json:"st_type"`
	STReason  string `json:"st_reason"`
	STExplain string `json:"st_explain"`
}

// StockSTRiskList is a list of st rows.
type StockSTRiskList []*StockSTRiskItem

// STRisk returns the changes of the stocks of the ST risk warning board, with
// the reason and the detailed explanation of every change. The parameters
// select the stocks and the dates to fetch.
//
// API: st, see https://tushare.pro/document/2?doc_id=423.
// The API requires 6000 points and returns at most 1000 rows per call. It
// documents no limit and offset, so the request is not paginated: the rows
// beyond that limit are fetched by calling it once per ts_code. It documents
// no frequency limit and falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) STRisk(ctx context.Context, params *StockSTRiskParams, opts ...*RequestOption) (StockSTRiskList, error) {
	if params == nil {
		params = &StockSTRiskParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockSTRiskAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSTRiskList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
