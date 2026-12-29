package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the tdx_member response.
const (
	StockSectorMemberTDXFieldTSCode    = "ts_code"
	StockSectorMemberTDXFieldTradeDate = "trade_date"
	StockSectorMemberTDXFieldConCode   = "con_code"
	StockSectorMemberTDXFieldConName   = "con_name"
)

// Values accepted by the tdx_member API.
var stockSectorMemberTDXFields = []string{
	StockSectorMemberTDXFieldTSCode,
	StockSectorMemberTDXFieldTradeDate,
	StockSectorMemberTDXFieldConCode,
	StockSectorMemberTDXFieldConName,
}

// stockSectorMemberTDXAPIName is the name of the tdx_member API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockSectorMemberTDXAPIName = "tdx_member"

// StockSectorMemberTDXParams holds the input parameters of the tdx_member API.
// Every parameter is optional.
type StockSectorMemberTDXParams struct {
	// TSCode is the code of the board, the API documents the xxxxxx.TDX format, so it is sent as is.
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
func (p *StockSectorMemberTDXParams) validate() error {
	if p.ConCode != "" && !tsCodePattern.MatchString(p.ConCode) {
		return fmt.Errorf("tdx_member: invalid con_code %q", p.ConCode)
	}
	if err := validateDate(stockSectorMemberTDXAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockSectorMemberTDXAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockSectorMemberTDXAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockSectorMemberTDXFields, field) {
			return fmt.Errorf("tdx_member: unknown field %q", field)
		}
	}

	return nil
}

// StockSectorMemberTDXItem is one row of the tdx_member response.
type StockSectorMemberTDXItem struct {
	TSCode    string `json:"ts_code"`
	TradeDate string `json:"trade_date"`
	ConCode   string `json:"con_code"`
	ConName   string `json:"con_name"`
}

// StockSectorMemberTDXList is a list of tdx_member rows.
type StockSectorMemberTDXList []*StockSectorMemberTDXItem

// SectorMemberTDX returns the members of the boards of Tongdaxin, the data
// starts on 2025-03-28.
//
// API: tdx_member, see https://tushare.pro/document/2?doc_id=377.
// The API requires 6000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SectorMemberTDX(ctx context.Context, params *StockSectorMemberTDXParams, opts ...*RequestOption) (StockSectorMemberTDXList, error) {
	if params == nil {
		params = &StockSectorMemberTDXParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockSectorMemberTDXAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSectorMemberTDXList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
