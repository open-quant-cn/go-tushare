package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_wsr response.
const (
	FuturesDailyWarehouseReceiptFieldTradeDate = "trade_date"
	FuturesDailyWarehouseReceiptFieldSymbol    = "symbol"
	FuturesDailyWarehouseReceiptFieldFutName   = "fut_name"
	FuturesDailyWarehouseReceiptFieldWarehouse = "warehouse"
	FuturesDailyWarehouseReceiptFieldWhID      = "wh_id"
	FuturesDailyWarehouseReceiptFieldPreVol    = "pre_vol"
	FuturesDailyWarehouseReceiptFieldVol       = "vol"
	FuturesDailyWarehouseReceiptFieldVolChg    = "vol_chg"
	FuturesDailyWarehouseReceiptFieldArea      = "area"
	FuturesDailyWarehouseReceiptFieldYear      = "year"
	FuturesDailyWarehouseReceiptFieldGrade     = "grade"
	FuturesDailyWarehouseReceiptFieldBrand     = "brand"
	FuturesDailyWarehouseReceiptFieldPlace     = "place"
	FuturesDailyWarehouseReceiptFieldPd        = "pd"
	FuturesDailyWarehouseReceiptFieldIsCT      = "is_ct"
	FuturesDailyWarehouseReceiptFieldUnit      = "unit"
	FuturesDailyWarehouseReceiptFieldExchange  = "exchange"
	FuturesDailyWarehouseReceiptFieldForeVol   = "fore_vol"
)

// Values accepted by the fut_wsr API.
var (
	FuturesDailyWarehouseReceiptExchanges = []Exchange{ExchangeCFFEX, ExchangeDCE, ExchangeCZCE, ExchangeSHFE, ExchangeINE, ExchangeGFEX}
	FuturesDailyWarehouseReceiptFields    = []string{
		FuturesDailyWarehouseReceiptFieldTradeDate,
		FuturesDailyWarehouseReceiptFieldSymbol,
		FuturesDailyWarehouseReceiptFieldFutName,
		FuturesDailyWarehouseReceiptFieldWarehouse,
		FuturesDailyWarehouseReceiptFieldWhID,
		FuturesDailyWarehouseReceiptFieldPreVol,
		FuturesDailyWarehouseReceiptFieldVol,
		FuturesDailyWarehouseReceiptFieldVolChg,
		FuturesDailyWarehouseReceiptFieldArea,
		FuturesDailyWarehouseReceiptFieldYear,
		FuturesDailyWarehouseReceiptFieldGrade,
		FuturesDailyWarehouseReceiptFieldBrand,
		FuturesDailyWarehouseReceiptFieldPlace,
		FuturesDailyWarehouseReceiptFieldPd,
		FuturesDailyWarehouseReceiptFieldIsCT,
		FuturesDailyWarehouseReceiptFieldUnit,
		FuturesDailyWarehouseReceiptFieldExchange,
		FuturesDailyWarehouseReceiptFieldForeVol,
	}
)

// FuturesDailyWarehouseReceiptAPIName is the name of the fut_wsr API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FuturesDailyWarehouseReceiptAPIName = "fut_wsr"

// FuturesDailyWarehouseReceiptParams holds the input parameters of the
// fut_wsr API. Every parameter is optional.
type FuturesDailyWarehouseReceiptParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// Symbol is the code of the product, for example ZN.
	Symbol string `json:"symbol,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Exchange is the exchange code of the products.
	Exchange Exchange `json:"exchange,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FuturesDailyWarehouseReceiptParams) validate() error {
	if err := validateDate(FuturesDailyWarehouseReceiptAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(FuturesDailyWarehouseReceiptAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FuturesDailyWarehouseReceiptAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if p.Exchange != "" && !slices.Contains(FuturesDailyWarehouseReceiptExchanges, p.Exchange) {
		return fmt.Errorf("fut_wsr: invalid exchange %q", p.Exchange)
	}
	for _, field := range p.Fields {
		if !slices.Contains(FuturesDailyWarehouseReceiptFields, field) {
			return fmt.Errorf("fut_wsr: unknown field %q", field)
		}
	}

	return nil
}

// FuturesDailyWarehouseReceiptItem is one row of the fut_wsr response.
type FuturesDailyWarehouseReceiptItem struct {
	TradeDate string   `json:"trade_date"`
	Symbol    string   `json:"symbol"`
	FutName   string   `json:"fut_name"`
	Warehouse string   `json:"warehouse"`
	WhID      string   `json:"wh_id"`
	PreVol    int      `json:"pre_vol"`
	Vol       int      `json:"vol"`
	VolChg    int      `json:"vol_chg"`
	Area      string   `json:"area"`
	Year      string   `json:"year"`
	Grade     string   `json:"grade"`
	Brand     string   `json:"brand"`
	Place     string   `json:"place"`
	Pd        int      `json:"pd"`
	IsCT      string   `json:"is_ct"`
	Unit      string   `json:"unit"`
	Exchange  Exchange `json:"exchange"`
	ForeVol   string   `json:"fore_vol"`
}

// FuturesDailyWarehouseReceiptList is a list of fut_wsr rows.
type FuturesDailyWarehouseReceiptList []*FuturesDailyWarehouseReceiptItem

// FuturesDailyWarehouseReceipt returns the daily warehouse receipts of the
// futures products, including the volume of the receipts of every warehouse
// and its change.
//
// API: fut_wsr, see https://tushare.pro/document/2?doc_id=140.
// The API requires 2000 points and returns at most 1000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesDailyWarehouseReceipt(ctx context.Context, params *FuturesDailyWarehouseReceiptParams, opts ...*RequestOption) (FuturesDailyWarehouseReceiptList, error) {
	if params == nil {
		params = &FuturesDailyWarehouseReceiptParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FuturesDailyWarehouseReceiptAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesDailyWarehouseReceiptList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
