package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_rs response.
const (
	USRetailSalesMoMFieldTradeDate = "trade_date"
	USRetailSalesMoMFieldCategory  = "category"
	USRetailSalesMoMFieldUnit      = "unit"
	USRetailSalesMoMFieldValue     = "value"
)

// Values accepted by the us_rs API.
var usRetailSalesMoMFields = []string{
	USRetailSalesMoMFieldTradeDate,
	USRetailSalesMoMFieldCategory,
	USRetailSalesMoMFieldUnit,
	USRetailSalesMoMFieldValue,
}

// usRetailSalesMoMAPIName is the name of the us_rs API, it also keys the
// rate limit declared by the API in apiRateLimits.
const usRetailSalesMoMAPIName = "us_rs"

// USRetailSalesMoMParams holds the input parameters of the us_rs API.
// Every parameter is optional.
type USRetailSalesMoMParams struct {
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
func (p *USRetailSalesMoMParams) validate() error {
	if err := validateDate(usRetailSalesMoMAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(usRetailSalesMoMAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(usRetailSalesMoMAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(usRetailSalesMoMFields, field) {
			return fmt.Errorf("us_rs: unknown field %q", field)
		}
	}

	return nil
}

// USRetailSalesMoMItem is one row of the us_rs response.
type USRetailSalesMoMItem struct {
	TradeDate string  `json:"trade_date"`
	Category  string  `json:"category"`
	Unit      string  `json:"unit"`
	Value     float64 `json:"value"`
}

// USRetailSalesMoMList is a list of us_rs rows.
type USRetailSalesMoMList []*USRetailSalesMoMItem

// USRetailSalesMoM returns the monthly change of the retail sales of the United
// States, the core change excludes the cars and the energy.
//
// API: us_rs, see https://tushare.pro/document/2?doc_id=527.
// The API requires 5000 points and returns at most 300 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) USRetailSalesMoM(ctx context.Context, params *USRetailSalesMoMParams, opts ...*RequestOption) (USRetailSalesMoMList, error) {
	if params == nil {
		params = &USRetailSalesMoMParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: usRetailSalesMoMAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USRetailSalesMoMList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
