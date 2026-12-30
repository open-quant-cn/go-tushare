package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_mapping response.
const (
	FuturesContractMappingFieldTSCode        = "ts_code"
	FuturesContractMappingFieldTradeDate     = "trade_date"
	FuturesContractMappingFieldMappingTSCode = "mapping_ts_code"
)

// Values accepted by the fut_mapping API.
var (
	FuturesContractMappingFields = []string{
		FuturesContractMappingFieldTSCode,
		FuturesContractMappingFieldTradeDate,
		FuturesContractMappingFieldMappingTSCode,
	}
)

// FuturesContractMappingAPIName is the name of the fut_mapping API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FuturesContractMappingAPIName = "fut_mapping"

// FuturesContractMappingParams holds the input parameters of the fut_mapping
// API. Every parameter is optional.
type FuturesContractMappingParams struct {
	// TSCode is the TS code of the continuous contract, for example TF.CFX.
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
func (p *FuturesContractMappingParams) validate() error {
	if err := validateDate(FuturesContractMappingAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(FuturesContractMappingAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FuturesContractMappingAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FuturesContractMappingFields, field) {
			return fmt.Errorf("fut_mapping: unknown field %q", field)
		}
	}

	return nil
}

// FuturesContractMappingItem is one row of the fut_mapping response.
type FuturesContractMappingItem struct {
	TSCode        string `json:"ts_code"`
	TradeDate     string `json:"trade_date"`
	MappingTSCode string `json:"mapping_ts_code"`
}

// FuturesContractMappingList is a list of fut_mapping rows.
type FuturesContractMappingList []*FuturesContractMappingItem

// FuturesContractMapping returns the mapping between the main or continuous
// futures contracts and the monthly contracts.
//
// API: fut_mapping, see https://tushare.pro/document/2?doc_id=189.
// The API requires 2000 points and returns at most 2000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesContractMapping(ctx context.Context, params *FuturesContractMappingParams, opts ...*RequestOption) (FuturesContractMappingList, error) {
	if params == nil {
		params = &FuturesContractMappingParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FuturesContractMappingAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesContractMappingList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
