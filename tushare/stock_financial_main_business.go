package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fina_mainbz response.
const (
	StockFinancialMainBusinessFieldTSCode     = "ts_code"
	StockFinancialMainBusinessFieldEndDate    = "end_date"
	StockFinancialMainBusinessFieldBzItem     = "bz_item"
	StockFinancialMainBusinessFieldBzCode     = "bz_code"
	StockFinancialMainBusinessFieldBzSales    = "bz_sales"
	StockFinancialMainBusinessFieldBzProfit   = "bz_profit"
	StockFinancialMainBusinessFieldBzCost     = "bz_cost"
	StockFinancialMainBusinessFieldCurrType   = "curr_type"
	StockFinancialMainBusinessFieldUpdateFlag = "update_flag"
)

// Values accepted by the fina_mainbz API.
var StockFinancialMainBusinessFields = []string{
	StockFinancialMainBusinessFieldTSCode,
	StockFinancialMainBusinessFieldEndDate,
	StockFinancialMainBusinessFieldBzItem,
	StockFinancialMainBusinessFieldBzCode,
	StockFinancialMainBusinessFieldBzSales,
	StockFinancialMainBusinessFieldBzProfit,
	StockFinancialMainBusinessFieldBzCost,
	StockFinancialMainBusinessFieldCurrType,
	StockFinancialMainBusinessFieldUpdateFlag,
}

// StockFinancialMainBusinessAPIName is the name of the fina_mainbz API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockFinancialMainBusinessAPIName = "fina_mainbz"

// StockFinancialMainBusinessType is the way the main business is broken down.
type StockFinancialMainBusinessType string

// Values accepted by the type parameter of the fina_mainbz API.
const (
	StockFinancialMainBusinessTypeProduct    StockFinancialMainBusinessType = "P"
	StockFinancialMainBusinessTypeRegion     StockFinancialMainBusinessType = "D"
	StockFinancialMainBusinessTypeIndustry   StockFinancialMainBusinessType = "I"
	StockFinancialMainBusinessTypeSalesModel StockFinancialMainBusinessType = "S"
)

// StockFinancialMainBusinessTypes are the breakdown types accepted by the fina_mainbz API.
var StockFinancialMainBusinessTypes = []StockFinancialMainBusinessType{
	StockFinancialMainBusinessTypeProduct,
	StockFinancialMainBusinessTypeRegion,
	StockFinancialMainBusinessTypeIndustry,
	StockFinancialMainBusinessTypeSalesModel,
}

// StockFinancialMainBusinessParams holds the input parameters of the fina_mainbz API.
// TSCode is required.
type StockFinancialMainBusinessParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Period is the report period, the last day of a quarter, formatted as YYYYMMDD.
	Period string `json:"period,omitempty"`
	// Type selects how the main business is broken down, the API requires an uppercase letter.
	Type StockFinancialMainBusinessType `json:"type,omitempty"`
	// StartDate is the first report period of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last report period of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockFinancialMainBusinessParams) validate() error {
	if p.TSCode == "" {
		return fmt.Errorf("fina_mainbz: ts_code is required")
	}
	if !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("fina_mainbz: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockFinancialMainBusinessAPIName, "period", p.Period); err != nil {
		return err
	}
	if p.Type != "" && !slices.Contains(StockFinancialMainBusinessTypes, p.Type) {
		return fmt.Errorf("fina_mainbz: invalid type %q", p.Type)
	}
	if err := validateDate(StockFinancialMainBusinessAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockFinancialMainBusinessAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockFinancialMainBusinessFields, field) {
			return fmt.Errorf("fina_mainbz: unknown field %q", field)
		}
	}

	return nil
}

// StockFinancialMainBusinessItem is one row of the fina_mainbz response.
type StockFinancialMainBusinessItem struct {
	TSCode     string                         `json:"ts_code"`
	EndDate    string                         `json:"end_date"`
	BzItem     string                         `json:"bz_item"`
	BzCode     StockFinancialMainBusinessType `json:"bz_code"`
	BzSales    float64                        `json:"bz_sales"`
	BzProfit   float64                        `json:"bz_profit"`
	BzCost     float64                        `json:"bz_cost"`
	CurrType   string                         `json:"curr_type"`
	UpdateFlag string                         `json:"update_flag"`
}

// StockFinancialMainBusinessList is a list of fina_mainbz rows.
type StockFinancialMainBusinessList []*StockFinancialMainBusinessItem

// FinancialMainBusiness returns the main business composition of a listed
// company, broken down by product, region, industry or sales model. The
// parameters select the stock, the report periods and the breakdown to fetch,
// ts_code is required.
//
// API: fina_mainbz, see https://tushare.pro/document/2?doc_id=81.
// The API requires 2000 points and returns at most 100 rows per request with no
// limit on the total, the range can be narrowed with start_date and end_date.
// It only returns the history of a single stock, the composition of a whole
// quarter is fetched with the fina_mainbz_vip API. It documents no limit and
// offset, so the request is not paginated, and no frequency limit, so it falls
// back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) FinancialMainBusiness(ctx context.Context, params *StockFinancialMainBusinessParams, opts ...*RequestOption) (StockFinancialMainBusinessList, error) {
	if params == nil {
		params = &StockFinancialMainBusinessParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockFinancialMainBusinessAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockFinancialMainBusinessList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
