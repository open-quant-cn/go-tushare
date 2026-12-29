package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the ts_index response.
const (
	StockSectorIndexTSFieldTSCode    = "ts_code"
	StockSectorIndexTSFieldTradeDate = "trade_date"
	StockSectorIndexTSFieldName      = "name"
	StockSectorIndexTSFieldL1Code    = "l1_code"
	StockSectorIndexTSFieldL1Name    = "l1_name"
	StockSectorIndexTSFieldL2Code    = "l2_code"
	StockSectorIndexTSFieldL2Name    = "l2_name"
	StockSectorIndexTSFieldL3Code    = "l3_code"
	StockSectorIndexTSFieldL3Name    = "l3_name"
	StockSectorIndexTSFieldCount     = "count"
)

// Values accepted by the ts_index API.
var stockSectorIndexTSFields = []string{
	StockSectorIndexTSFieldTSCode,
	StockSectorIndexTSFieldTradeDate,
	StockSectorIndexTSFieldName,
	StockSectorIndexTSFieldL1Code,
	StockSectorIndexTSFieldL1Name,
	StockSectorIndexTSFieldL2Code,
	StockSectorIndexTSFieldL2Name,
	StockSectorIndexTSFieldL3Code,
	StockSectorIndexTSFieldL3Name,
	StockSectorIndexTSFieldCount,
}

// stockSectorIndexTSAPIName is the name of the ts_index API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockSectorIndexTSAPIName = "ts_index"

// StockSectorIndexTSParams holds the input parameters of the ts_index API.
// Every parameter is optional.
type StockSectorIndexTSParams struct {
	// TSCode is the code of the concept board, the API documents the 800001.TS format, so it is sent as is.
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
func (p *StockSectorIndexTSParams) validate() error {
	if err := validateDate(stockSectorIndexTSAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockSectorIndexTSAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockSectorIndexTSAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockSectorIndexTSFields, field) {
			return fmt.Errorf("ts_index: unknown field %q", field)
		}
	}

	return nil
}

// StockSectorIndexTSItem is one row of the ts_index response.
type StockSectorIndexTSItem struct {
	TSCode    string `json:"ts_code"`
	TradeDate string `json:"trade_date"`
	Name      string `json:"name"`
	L1Code    string `json:"l1_code"`
	L1Name    string `json:"l1_name"`
	L2Code    string `json:"l2_code"`
	L2Name    string `json:"l2_name"`
	L3Code    string `json:"l3_code"`
	L3Name    string `json:"l3_name"`
	Count     int    `json:"count"`
}

// StockSectorIndexTSList is a list of ts_index rows.
type StockSectorIndexTSList []*StockSectorIndexTSItem

// SectorIndexTS returns the concept boards published by Tushare, the boards are
// sorted in three levels, the data starts on 2025-03-28 and is updated at 8:40
// every morning.
//
// API: ts_index, see https://tushare.pro/document/2?doc_id=555.
// The API requires 6000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SectorIndexTS(ctx context.Context, params *StockSectorIndexTSParams, opts ...*RequestOption) (StockSectorIndexTSList, error) {
	if params == nil {
		params = &StockSectorIndexTSParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockSectorIndexTSAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSectorIndexTSList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
