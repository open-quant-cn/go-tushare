package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the dc_daily response.
const (
	StockSectorDailyBarDCFieldTSCode       = "ts_code"
	StockSectorDailyBarDCFieldTradeDate    = "trade_date"
	StockSectorDailyBarDCFieldClose        = "close"
	StockSectorDailyBarDCFieldOpen         = "open"
	StockSectorDailyBarDCFieldHigh         = "high"
	StockSectorDailyBarDCFieldLow          = "low"
	StockSectorDailyBarDCFieldChange       = "change"
	StockSectorDailyBarDCFieldPctChange    = "pct_change"
	StockSectorDailyBarDCFieldVol          = "vol"
	StockSectorDailyBarDCFieldAmount       = "amount"
	StockSectorDailyBarDCFieldSwing        = "swing"
	StockSectorDailyBarDCFieldTurnoverRate = "turnover_rate"
	StockSectorDailyBarDCFieldCategory     = "category"
)

// Values accepted by the dc_daily API.
var StockSectorDailyBarDCFields = []string{
	StockSectorDailyBarDCFieldTSCode,
	StockSectorDailyBarDCFieldTradeDate,
	StockSectorDailyBarDCFieldClose,
	StockSectorDailyBarDCFieldOpen,
	StockSectorDailyBarDCFieldHigh,
	StockSectorDailyBarDCFieldLow,
	StockSectorDailyBarDCFieldChange,
	StockSectorDailyBarDCFieldPctChange,
	StockSectorDailyBarDCFieldVol,
	StockSectorDailyBarDCFieldAmount,
	StockSectorDailyBarDCFieldSwing,
	StockSectorDailyBarDCFieldTurnoverRate,
	StockSectorDailyBarDCFieldCategory,
}

// StockSectorDailyBarDCAPIName is the name of the dc_daily API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockSectorDailyBarDCAPIName = "dc_daily"

// StockSectorDailyBarDCIdxType is the type of the board of the dc_daily API.
type StockSectorDailyBarDCIdxType string

// Values accepted by StockSectorDailyBarDCIdxType.
const (
	StockSectorDailyBarDCIdxTypeConcept  StockSectorDailyBarDCIdxType = "概念板块"
	StockSectorDailyBarDCIdxTypeIndustry StockSectorDailyBarDCIdxType = "行业板块"
	StockSectorDailyBarDCIdxTypeRegion   StockSectorDailyBarDCIdxType = "地域板块"
)

// StockSectorDailyBarDCIdxTypes are the board types accepted by the dc_daily API.
var StockSectorDailyBarDCIdxTypes = []StockSectorDailyBarDCIdxType{
	StockSectorDailyBarDCIdxTypeConcept,
	StockSectorDailyBarDCIdxTypeIndustry,
	StockSectorDailyBarDCIdxTypeRegion,
}

// StockSectorDailyBarDCParams holds the input parameters of the dc_daily API.
// Every parameter is optional.
type StockSectorDailyBarDCParams struct {
	// TSCode is the code of the board, the API documents the xxxxx.DC format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// IdxType selects the type of the board.
	IdxType StockSectorDailyBarDCIdxType `json:"idx_type,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockSectorDailyBarDCParams) validate() error {
	if err := validateDate(StockSectorDailyBarDCAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(StockSectorDailyBarDCAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockSectorDailyBarDCAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.IdxType != "" && !slices.Contains(StockSectorDailyBarDCIdxTypes, p.IdxType) {
		return fmt.Errorf("dc_daily: invalid idx_type %q", p.IdxType)
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockSectorDailyBarDCFields, field) {
			return fmt.Errorf("dc_daily: unknown field %q", field)
		}
	}

	return nil
}

// StockSectorDailyBarDCItem is one row of the dc_daily response.
type StockSectorDailyBarDCItem struct {
	TSCode       string  `json:"ts_code"`
	TradeDate    string  `json:"trade_date"`
	Close        float64 `json:"close"`
	Open         float64 `json:"open"`
	High         float64 `json:"high"`
	Low          float64 `json:"low"`
	Change       float64 `json:"change"`
	PctChange    float64 `json:"pct_change"`
	Vol          float64 `json:"vol"`
	Amount       float64 `json:"amount"`
	Swing        float64 `json:"swing"`
	TurnoverRate float64 `json:"turnover_rate"`
	Category     string  `json:"category"`
}

// StockSectorDailyBarDCList is a list of dc_daily rows.
type StockSectorDailyBarDCList []*StockSectorDailyBarDCItem

// SectorDailyBarDC returns the daily bars of the concept, industry and region
// boards, the data starts in 2020.
//
// API: dc_daily, see https://tushare.pro/document/2?doc_id=382.
// The API requires 6000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SectorDailyBarDC(ctx context.Context, params *StockSectorDailyBarDCParams, opts ...*RequestOption) (StockSectorDailyBarDCList, error) {
	if params == nil {
		params = &StockSectorDailyBarDCParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockSectorDailyBarDCAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSectorDailyBarDCList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
