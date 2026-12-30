package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the dc_member response.
const (
	StockSectorMemberDCFieldTradeDate = "trade_date"
	StockSectorMemberDCFieldTSCode    = "ts_code"
	StockSectorMemberDCFieldConCode   = "con_code"
	StockSectorMemberDCFieldName      = "name"
)

// Values accepted by the dc_member API.
var StockSectorMemberDCFields = []string{
	StockSectorMemberDCFieldTradeDate,
	StockSectorMemberDCFieldTSCode,
	StockSectorMemberDCFieldConCode,
	StockSectorMemberDCFieldName,
}

// StockSectorMemberDCAPIName is the name of the dc_member API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockSectorMemberDCAPIName = "dc_member"

// StockSectorMemberDCParams holds the input parameters of the dc_member API.
// Every parameter is optional.
type StockSectorMemberDCParams struct {
	// TSCode is the code of the board, the API does not document its format, so it is sent as is.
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
func (p *StockSectorMemberDCParams) validate() error {
	if p.ConCode != "" && !tsCodePattern.MatchString(p.ConCode) {
		return fmt.Errorf("dc_member: invalid con_code %q", p.ConCode)
	}
	if err := validateDate(StockSectorMemberDCAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockSectorMemberDCAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockSectorMemberDCAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockSectorMemberDCFields, field) {
			return fmt.Errorf("dc_member: unknown field %q", field)
		}
	}

	return nil
}

// StockSectorMemberDCItem is one row of the dc_member response.
type StockSectorMemberDCItem struct {
	TradeDate string `json:"trade_date"`
	TSCode    string `json:"ts_code"`
	ConCode   string `json:"con_code"`
	Name      string `json:"name"`
}

// StockSectorMemberDCList is a list of dc_member rows.
type StockSectorMemberDCList []*StockSectorMemberDCItem

// SectorMemberDC returns the members of the boards of every trading day, the
// data starts on 2024-12-20.
//
// API: dc_member, see https://tushare.pro/document/2?doc_id=363.
// The API requires 6000 points and returns at most 8000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SectorMemberDC(ctx context.Context, params *StockSectorMemberDCParams, opts ...*RequestOption) (StockSectorMemberDCList, error) {
	if params == nil {
		params = &StockSectorMemberDCParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockSectorMemberDCAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSectorMemberDCList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
