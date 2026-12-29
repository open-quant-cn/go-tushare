package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_ppi response.
const (
	USPPIFieldTradeDate = "trade_date"
	USPPIFieldCategory  = "category"
	USPPIFieldUnit      = "unit"
	USPPIFieldValue     = "value"
)

// Values accepted by the us_ppi API.
var usppiFields = []string{
	USPPIFieldTradeDate,
	USPPIFieldCategory,
	USPPIFieldUnit,
	USPPIFieldValue,
}

// usppiAPIName is the name of the us_ppi API, it also keys the
// rate limit declared by the API in apiRateLimits.
const usppiAPIName = "us_ppi"

// USPPIParams holds the input parameters of the us_ppi API.
// Every parameter is optional.
type USPPIParams struct {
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
func (p *USPPIParams) validate() error {
	if err := validateDate(usppiAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(usppiAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(usppiAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(usppiFields, field) {
			return fmt.Errorf("us_ppi: unknown field %q", field)
		}
	}

	return nil
}

// USPPIItem is one row of the us_ppi response.
type USPPIItem struct {
	TradeDate string  `json:"trade_date"`
	Category  string  `json:"category"`
	Unit      string  `json:"unit"`
	Value     float64 `json:"value"`
}

// USPPIList is a list of us_ppi rows.
type USPPIList []*USPPIItem

// USPPI returns the producer price indexes of the United States, both the total
// index and the core index are returned.
//
// API: us_ppi, see https://tushare.pro/document/2?doc_id=532.
// The API requires 5000 points and returns at most 300 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) USPPI(ctx context.Context, params *USPPIParams, opts ...*RequestOption) (USPPIList, error) {
	if params == nil {
		params = &USPPIParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: usppiAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USPPIList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
