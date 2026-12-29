package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the stk_holdertrade response.
const (
	StockShareholdingChangeFieldTSCode      = "ts_code"
	StockShareholdingChangeFieldAnnDate     = "ann_date"
	StockShareholdingChangeFieldHolderName  = "holder_name"
	StockShareholdingChangeFieldHolderType  = "holder_type"
	StockShareholdingChangeFieldInDe        = "in_de"
	StockShareholdingChangeFieldChangeVol   = "change_vol"
	StockShareholdingChangeFieldChangeRatio = "change_ratio"
	StockShareholdingChangeFieldAfterShare  = "after_share"
	StockShareholdingChangeFieldAfterRatio  = "after_ratio"
	StockShareholdingChangeFieldAvgPrice    = "avg_price"
	StockShareholdingChangeFieldTotalShare  = "total_share"
	StockShareholdingChangeFieldBeginDate   = "begin_date"
	StockShareholdingChangeFieldCloseDate   = "close_date"
	StockShareholdingChangeFieldCurStage    = "cur_stage"
)

// Values accepted by the stk_holdertrade API.
var stockShareholdingChangeFields = []string{
	StockShareholdingChangeFieldTSCode,
	StockShareholdingChangeFieldAnnDate,
	StockShareholdingChangeFieldHolderName,
	StockShareholdingChangeFieldHolderType,
	StockShareholdingChangeFieldInDe,
	StockShareholdingChangeFieldChangeVol,
	StockShareholdingChangeFieldChangeRatio,
	StockShareholdingChangeFieldAfterShare,
	StockShareholdingChangeFieldAfterRatio,
	StockShareholdingChangeFieldAvgPrice,
	StockShareholdingChangeFieldTotalShare,
	StockShareholdingChangeFieldBeginDate,
	StockShareholdingChangeFieldCloseDate,
	StockShareholdingChangeFieldCurStage,
}

// stockShareholdingChangeAPIName is the name of the stk_holdertrade API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockShareholdingChangeAPIName = "stk_holdertrade"

// StockShareholdingChangeTradeType is the type of a shareholding change.
type StockShareholdingChangeTradeType string

// Values accepted by the trade_type parameter of the stk_holdertrade API.
const (
	StockShareholdingChangeTradeTypeIncrease StockShareholdingChangeTradeType = "IN"
	StockShareholdingChangeTradeTypeDecrease StockShareholdingChangeTradeType = "DE"
)

// stockShareholdingChangeTradeTypes are the trade types accepted by the stk_holdertrade API.
var stockShareholdingChangeTradeTypes = []StockShareholdingChangeTradeType{
	StockShareholdingChangeTradeTypeIncrease,
	StockShareholdingChangeTradeTypeDecrease,
}

// StockShareholdingChangeHolderType is the type of a shareholder.
type StockShareholdingChangeHolderType string

// Values accepted by the holder_type parameter of the stk_holdertrade API.
const (
	StockShareholdingChangeHolderTypeCompany   StockShareholdingChangeHolderType = "C"
	StockShareholdingChangeHolderTypePerson    StockShareholdingChangeHolderType = "P"
	StockShareholdingChangeHolderTypeExecutive StockShareholdingChangeHolderType = "G"
)

// stockShareholdingChangeHolderTypes are the shareholder types accepted by the stk_holdertrade API.
var stockShareholdingChangeHolderTypes = []StockShareholdingChangeHolderType{
	StockShareholdingChangeHolderTypeCompany,
	StockShareholdingChangeHolderTypePerson,
	StockShareholdingChangeHolderTypeExecutive,
}

// StockShareholdingChangeParams holds the input parameters of the stk_holdertrade API.
// Every parameter is optional.
type StockShareholdingChangeParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the announcement date, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// StartDate is the first announcement date of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last announcement date of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// TradeType selects the type of the trade.
	TradeType StockShareholdingChangeTradeType `json:"trade_type,omitempty"`
	// HolderType selects the type of the shareholder.
	HolderType StockShareholdingChangeHolderType `json:"holder_type,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockShareholdingChangeParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stk_holdertrade: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockShareholdingChangeAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(stockShareholdingChangeAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockShareholdingChangeAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.TradeType != "" && !slices.Contains(stockShareholdingChangeTradeTypes, p.TradeType) {
		return fmt.Errorf("stk_holdertrade: invalid trade_type %q", p.TradeType)
	}
	if p.HolderType != "" && !slices.Contains(stockShareholdingChangeHolderTypes, p.HolderType) {
		return fmt.Errorf("stk_holdertrade: invalid holder_type %q", p.HolderType)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockShareholdingChangeFields, field) {
			return fmt.Errorf("stk_holdertrade: unknown field %q", field)
		}
	}

	return nil
}

// StockShareholdingChangeItem is one row of the stk_holdertrade response.
type StockShareholdingChangeItem struct {
	TSCode      string                            `json:"ts_code"`
	AnnDate     string                            `json:"ann_date"`
	HolderName  string                            `json:"holder_name"`
	HolderType  StockShareholdingChangeHolderType `json:"holder_type"`
	InDe        StockShareholdingChangeTradeType  `json:"in_de"`
	ChangeVol   float64                           `json:"change_vol"`
	ChangeRatio float64                           `json:"change_ratio"`
	AfterShare  float64                           `json:"after_share"`
	AfterRatio  float64                           `json:"after_ratio"`
	AvgPrice    float64                           `json:"avg_price"`
	TotalShare  float64                           `json:"total_share"`
	BeginDate   string                            `json:"begin_date"`
	CloseDate   string                            `json:"close_date"`
	CurStage    string                            `json:"cur_stage"`
}

// StockShareholdingChangeList is a list of stk_holdertrade rows.
type StockShareholdingChangeList []*StockShareholdingChangeItem

// ShareholdingChange returns the shareholding changes of the major shareholders
// of the listed companies. The parameters select the stocks, the announcement
// dates, the trade types and the shareholder types to fetch, every parameter is
// optional.
//
// API: stk_holdertrade, see https://tushare.pro/document/2?doc_id=175.
// The API requires 2000 points, throttles the requests of the base points without
// documenting the number and returns at most 3000 rows per request with no limit
// on the total. It documents no limit and offset, so the request is not
// paginated, and it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) ShareholdingChange(ctx context.Context, params *StockShareholdingChangeParams, opts ...*RequestOption) (StockShareholdingChangeList, error) {
	if params == nil {
		params = &StockShareholdingChangeParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockShareholdingChangeAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockShareholdingChangeList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
