package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_pmi response.
const (
	USPMIFieldTradeDate = "trade_date"
	USPMIFieldCategory  = "category"
	USPMIFieldUnit      = "unit"
	USPMIFieldValue     = "value"
)

// Values accepted by the us_pmi API.
var UspmiFields = []string{
	USPMIFieldTradeDate,
	USPMIFieldCategory,
	USPMIFieldUnit,
	USPMIFieldValue,
}

// UspmiAPIName is the name of the us_pmi API, it also keys the
// rate limit declared by the API in apiRateLimits.
const UspmiAPIName = "us_pmi"

// USPMIParams holds the input parameters of the us_pmi API.
// Every parameter is optional.
type USPMIParams struct {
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
func (p *USPMIParams) validate() error {
	if err := validateDate(UspmiAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(UspmiAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(UspmiAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(UspmiFields, field) {
			return fmt.Errorf("us_pmi: unknown field %q", field)
		}
	}

	return nil
}

// USPMIItem is one row of the us_pmi response.
type USPMIItem struct {
	TradeDate string  `json:"trade_date"`
	Category  string  `json:"category"`
	Unit      string  `json:"unit"`
	Value     float64 `json:"value"`
}

// USPMIList is a list of us_pmi rows.
type USPMIList []*USPMIItem

// USPMI returns the purchasing managers indexes of the United States, the
// manufacturing, the services and the composite indexes are returned.
//
// API: us_pmi, see https://tushare.pro/document/2?doc_id=524.
// The API requires 5000 points and returns at most 300 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) USPMI(ctx context.Context, params *USPMIParams, opts ...*RequestOption) (USPMIList, error) {
	if params == nil {
		params = &USPMIParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: UspmiAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USPMIList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
