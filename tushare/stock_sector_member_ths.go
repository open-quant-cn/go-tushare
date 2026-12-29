package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the ths_member response.
const (
	StockSectorMemberTHSFieldTSCode    = "ts_code"
	StockSectorMemberTHSFieldConCode   = "con_code"
	StockSectorMemberTHSFieldConName   = "con_name"
	StockSectorMemberTHSFieldWeight    = "weight"
	StockSectorMemberTHSFieldTradeDate = "trade_date"
)

// Values accepted by the ths_member API.
var stockSectorMemberTHSFields = []string{
	StockSectorMemberTHSFieldTSCode,
	StockSectorMemberTHSFieldConCode,
	StockSectorMemberTHSFieldConName,
	StockSectorMemberTHSFieldWeight,
	StockSectorMemberTHSFieldTradeDate,
}

// stockSectorMemberTHSAPIName is the name of the ths_member API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockSectorMemberTHSAPIName = "ths_member"

// StockSectorMemberTHSParams holds the input parameters of the ths_member API.
// Every parameter is optional.
type StockSectorMemberTHSParams struct {
	// TSCode is the code of the board index, the API does not document its format, so it is sent as is.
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
func (p *StockSectorMemberTHSParams) validate() error {
	if p.ConCode != "" && !tsCodePattern.MatchString(p.ConCode) {
		return fmt.Errorf("ths_member: invalid con_code %q", p.ConCode)
	}
	if err := validateDate(stockSectorMemberTHSAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockSectorMemberTHSAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockSectorMemberTHSAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockSectorMemberTHSFields, field) {
			return fmt.Errorf("ths_member: unknown field %q", field)
		}
	}

	return nil
}

// StockSectorMemberTHSItem is one row of the ths_member response.
type StockSectorMemberTHSItem struct {
	TSCode    string  `json:"ts_code"`
	ConCode   string  `json:"con_code"`
	ConName   string  `json:"con_name"`
	Weight    float64 `json:"weight"`
	TradeDate string  `json:"trade_date"`
}

// StockSectorMemberTHSList is a list of ths_member rows.
type StockSectorMemberTHSList []*StockSectorMemberTHSItem

// SectorMemberTHS returns the latest members of the concept boards of
// Tonghuashun.
//
// API: ths_member, see https://tushare.pro/document/2?doc_id=261.
// The API requires 6000 points, which allows 200 requests per minute, declared
// in apiRateLimits. It documents no limit and offset, so the request is not
// paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SectorMemberTHS(ctx context.Context, params *StockSectorMemberTHSParams, opts ...*RequestOption) (StockSectorMemberTHSList, error) {
	if params == nil {
		params = &StockSectorMemberTHSParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockSectorMemberTHSAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSectorMemberTHSList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
