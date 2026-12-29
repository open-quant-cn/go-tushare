package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the dc_index response.
const (
	StockSectorIndexDCFieldTSCode       = "ts_code"
	StockSectorIndexDCFieldTradeDate    = "trade_date"
	StockSectorIndexDCFieldName         = "name"
	StockSectorIndexDCFieldLeading      = "leading"
	StockSectorIndexDCFieldLeadingCode  = "leading_code"
	StockSectorIndexDCFieldPctChange    = "pct_change"
	StockSectorIndexDCFieldLeadingPct   = "leading_pct"
	StockSectorIndexDCFieldTotalMV      = "total_mv"
	StockSectorIndexDCFieldTurnoverRate = "turnover_rate"
	StockSectorIndexDCFieldUpNum        = "up_num"
	StockSectorIndexDCFieldDownNum      = "down_num"
	StockSectorIndexDCFieldIdxType      = "idx_type"
	StockSectorIndexDCFieldLevel        = "level"
)

// Values accepted by the dc_index API.
var stockSectorIndexDCFields = []string{
	StockSectorIndexDCFieldTSCode,
	StockSectorIndexDCFieldTradeDate,
	StockSectorIndexDCFieldName,
	StockSectorIndexDCFieldLeading,
	StockSectorIndexDCFieldLeadingCode,
	StockSectorIndexDCFieldPctChange,
	StockSectorIndexDCFieldLeadingPct,
	StockSectorIndexDCFieldTotalMV,
	StockSectorIndexDCFieldTurnoverRate,
	StockSectorIndexDCFieldUpNum,
	StockSectorIndexDCFieldDownNum,
	StockSectorIndexDCFieldIdxType,
	StockSectorIndexDCFieldLevel,
}

// stockSectorIndexDCAPIName is the name of the dc_index API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockSectorIndexDCAPIName = "dc_index"

// StockSectorIndexDCIdxType is the type of the board of the dc_index API.
type StockSectorIndexDCIdxType string

// Values accepted by StockSectorIndexDCIdxType.
const (
	StockSectorIndexDCIdxTypeIndustry StockSectorIndexDCIdxType = "行业板块"
	StockSectorIndexDCIdxTypeConcept  StockSectorIndexDCIdxType = "概念板块"
	StockSectorIndexDCIdxTypeRegion   StockSectorIndexDCIdxType = "地域板块"
)

// stockSectorIndexDCIdxTypes are the board types accepted by the dc_index API.
var stockSectorIndexDCIdxTypes = []StockSectorIndexDCIdxType{
	StockSectorIndexDCIdxTypeIndustry,
	StockSectorIndexDCIdxTypeConcept,
	StockSectorIndexDCIdxTypeRegion,
}

// StockSectorIndexDCParams holds the input parameters of the dc_index API.
// IdxType is required.
type StockSectorIndexDCParams struct {
	// TSCode is the code of the board, several codes separated by commas are accepted, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// Name is the name of the board, for example the humanoid robot board.
	Name string `json:"name,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// IdxType selects the type of the board, it is required.
	IdxType StockSectorIndexDCIdxType `json:"idx_type,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockSectorIndexDCParams) validate() error {
	if p.IdxType == "" {
		return fmt.Errorf("dc_index: idx_type is required")
	}
	if err := validateDate(stockSectorIndexDCAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(stockSectorIndexDCAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockSectorIndexDCAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.IdxType != "" && !slices.Contains(stockSectorIndexDCIdxTypes, p.IdxType) {
		return fmt.Errorf("dc_index: invalid idx_type %q", p.IdxType)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockSectorIndexDCFields, field) {
			return fmt.Errorf("dc_index: unknown field %q", field)
		}
	}

	return nil
}

// StockSectorIndexDCItem is one row of the dc_index response.
type StockSectorIndexDCItem struct {
	TSCode       string  `json:"ts_code"`
	TradeDate    string  `json:"trade_date"`
	Name         string  `json:"name"`
	Leading      string  `json:"leading"`
	LeadingCode  string  `json:"leading_code"`
	PctChange    float64 `json:"pct_change"`
	LeadingPct   float64 `json:"leading_pct"`
	TotalMV      float64 `json:"total_mv"`
	TurnoverRate float64 `json:"turnover_rate"`
	UpNum        int     `json:"up_num"`
	DownNum      int     `json:"down_num"`
	IdxType      string  `json:"idx_type"`
	Level        string  `json:"level"`
}

// StockSectorIndexDCList is a list of dc_index rows.
type StockSectorIndexDCList []*StockSectorIndexDCItem

// SectorIndexDC returns the boards of every trading day, the industry, the
// concept and the region boards are supported.
//
// API: dc_index, see https://tushare.pro/document/2?doc_id=362.
// The API requires 6000 points and returns at most 5000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SectorIndexDC(ctx context.Context, params *StockSectorIndexDCParams, opts ...*RequestOption) (StockSectorIndexDCList, error) {
	if params == nil {
		params = &StockSectorIndexDCParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockSectorIndexDCAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSectorIndexDCList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
