package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the kpl_member response.
const (
	StockSectorMemberKPLFieldTSCode    = "ts_code"
	StockSectorMemberKPLFieldPlateName = "plate_name"
	StockSectorMemberKPLFieldConCode   = "con_code"
	StockSectorMemberKPLFieldTradeDate = "trade_date"
)

// Values accepted by the kpl_member API.
var StockSectorMemberKPLFields = []string{
	StockSectorMemberKPLFieldTSCode,
	StockSectorMemberKPLFieldPlateName,
	StockSectorMemberKPLFieldConCode,
	StockSectorMemberKPLFieldTradeDate,
}

// StockSectorMemberKPLAPIName is the name of the kpl_member API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockSectorMemberKPLAPIName = "kpl_member"

// StockSectorMemberKPLParams holds the input parameters of the kpl_member API.
// Every parameter is optional.
type StockSectorMemberKPLParams struct {
	// TSCode is the code of the theme, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// ConCode is the TS stock code of a member of the theme.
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
func (p *StockSectorMemberKPLParams) validate() error {
	if p.ConCode != "" && !tsCodePattern.MatchString(p.ConCode) {
		return fmt.Errorf("kpl_member: invalid con_code %q", p.ConCode)
	}
	if err := validateDate(StockSectorMemberKPLAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockSectorMemberKPLAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockSectorMemberKPLAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockSectorMemberKPLFields, field) {
			return fmt.Errorf("kpl_member: unknown field %q", field)
		}
	}

	return nil
}

// StockSectorMemberKPLItem is one row of the kpl_member response.
type StockSectorMemberKPLItem struct {
	TSCode    string `json:"ts_code"`
	PlateName string `json:"plate_name"`
	ConCode   string `json:"con_code"`
	TradeDate string `json:"trade_date"`
}

// StockSectorMemberKPLList is a list of kpl_member rows.
type StockSectorMemberKPLList []*StockSectorMemberKPLItem

// SectorMemberKPL returns the members of the concept themes of the KPL data,
// the data starts on 2026-12-25 and is updated at 17:00 every day.
//
// API: kpl_member, see https://tushare.pro/document/2?doc_id=561.
// The API requires 6000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SectorMemberKPL(ctx context.Context, params *StockSectorMemberKPLParams, opts ...*RequestOption) (StockSectorMemberKPLList, error) {
	if params == nil {
		params = &StockSectorMemberKPLParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockSectorMemberKPLAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSectorMemberKPLList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
