package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the ts_member response.
const (
	StockSectorMemberTSFieldTSCode    = "ts_code"
	StockSectorMemberTSFieldConCode   = "con_code"
	StockSectorMemberTSFieldName      = "name"
	StockSectorMemberTSFieldTradeDate = "trade_date"
)

// Values accepted by the ts_member API.
var StockSectorMemberTSFields = []string{
	StockSectorMemberTSFieldTSCode,
	StockSectorMemberTSFieldConCode,
	StockSectorMemberTSFieldName,
	StockSectorMemberTSFieldTradeDate,
}

// StockSectorMemberTSAPIName is the name of the ts_member API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockSectorMemberTSAPIName = "ts_member"

// StockSectorMemberTSParams holds the input parameters of the ts_member API.
// Every parameter is optional.
type StockSectorMemberTSParams struct {
	// TSCode is the code of the concept board, the API documents the 800001.TS format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// ConCode is the TS stock code of a member of the board.
	ConCode string `json:"con_code,omitempty"`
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
func (p *StockSectorMemberTSParams) validate() error {
	if p.ConCode != "" && !tsCodePattern.MatchString(p.ConCode) {
		return fmt.Errorf("ts_member: invalid con_code %q", p.ConCode)
	}
	if err := validateDate(StockSectorMemberTSAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockSectorMemberTSAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockSectorMemberTSAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockSectorMemberTSFields, field) {
			return fmt.Errorf("ts_member: unknown field %q", field)
		}
	}

	return nil
}

// StockSectorMemberTSItem is one row of the ts_member response.
type StockSectorMemberTSItem struct {
	TSCode    string `json:"ts_code"`
	ConCode   string `json:"con_code"`
	Name      string `json:"name"`
	TradeDate string `json:"trade_date"`
}

// StockSectorMemberTSList is a list of ts_member rows.
type StockSectorMemberTSList []*StockSectorMemberTSItem

// SectorMemberTS returns the members of the concept boards published by
// Tushare, the data starts on 2025-03-28 and is updated at 8:40 every morning.
//
// API: ts_member, see https://tushare.pro/document/2?doc_id=557.
// The API requires 6000 points and returns at most 6000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SectorMemberTS(ctx context.Context, params *StockSectorMemberTSParams, opts ...*RequestOption) (StockSectorMemberTSList, error) {
	if params == nil {
		params = &StockSectorMemberTSParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockSectorMemberTSAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSectorMemberTSList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
