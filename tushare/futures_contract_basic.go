package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fut_basic response.
const (
	FuturesContractBasicFieldTSCode        = "ts_code"
	FuturesContractBasicFieldSymbol        = "symbol"
	FuturesContractBasicFieldExchange      = "exchange"
	FuturesContractBasicFieldName          = "name"
	FuturesContractBasicFieldFutCode       = "fut_code"
	FuturesContractBasicFieldMultiplier    = "multiplier"
	FuturesContractBasicFieldTradeUnit     = "trade_unit"
	FuturesContractBasicFieldPerUnit       = "per_unit"
	FuturesContractBasicFieldQuoteUnit     = "quote_unit"
	FuturesContractBasicFieldQuoteUnitDesc = "quote_unit_desc"
	FuturesContractBasicFieldDModeDesc     = "d_mode_desc"
	FuturesContractBasicFieldListDate      = "list_date"
	FuturesContractBasicFieldDelistDate    = "delist_date"
	FuturesContractBasicFieldDMonth        = "d_month"
	FuturesContractBasicFieldLastDDate     = "last_ddate"
	FuturesContractBasicFieldTradeTimeDesc = "trade_time_desc"
)

// Values accepted by the fut_basic API.
var (
	FuturesContractBasicExchanges = []Exchange{ExchangeCFFEX, ExchangeDCE, ExchangeCZCE, ExchangeSHFE, ExchangeINE, ExchangeGFEX}
	FuturesContractBasicFutTypes  = []FuturesContractBasicFutType{FuturesContractBasicFutTypeRegular, FuturesContractBasicFutTypeMainContinuous}
	FuturesContractBasicFields    = []string{
		FuturesContractBasicFieldTSCode,
		FuturesContractBasicFieldSymbol,
		FuturesContractBasicFieldExchange,
		FuturesContractBasicFieldName,
		FuturesContractBasicFieldFutCode,
		FuturesContractBasicFieldMultiplier,
		FuturesContractBasicFieldTradeUnit,
		FuturesContractBasicFieldPerUnit,
		FuturesContractBasicFieldQuoteUnit,
		FuturesContractBasicFieldQuoteUnitDesc,
		FuturesContractBasicFieldDModeDesc,
		FuturesContractBasicFieldListDate,
		FuturesContractBasicFieldDelistDate,
		FuturesContractBasicFieldDMonth,
		FuturesContractBasicFieldLastDDate,
		FuturesContractBasicFieldTradeTimeDesc,
	}
)

// FuturesContractBasicAPIName is the name of the fut_basic API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FuturesContractBasicAPIName = "fut_basic"

// FuturesContractBasicFutType is the type of the futures contracts.
type FuturesContractBasicFutType string

// Values accepted by FuturesContractBasicFutType.
const (
	// FuturesContractBasicFutTypeRegular is a regular contract.
	FuturesContractBasicFutTypeRegular FuturesContractBasicFutType = "1"
	// FuturesContractBasicFutTypeMainContinuous is a main or continuous contract.
	FuturesContractBasicFutTypeMainContinuous FuturesContractBasicFutType = "2"
)

// FuturesContractBasicParams holds the input parameters of the fut_basic API.
// Exchange is required, every other parameter is optional.
type FuturesContractBasicParams struct {
	// Exchange is the exchange code of the contracts.
	Exchange Exchange `json:"exchange,omitempty"`
	// FutType selects the type of the contracts, the API returns every contract
	// when it is empty.
	FutType FuturesContractBasicFutType `json:"fut_type,omitempty"`
	// FutCode is the code of the product, for example AG or AP.
	FutCode string `json:"fut_code,omitempty"`
	// ListDate is the first listing day of the range, formatted as YYYYMMDD,
	// every contract listed since then is returned.
	ListDate string `json:"list_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FuturesContractBasicParams) validate() error {
	if p.Exchange == "" {
		return fmt.Errorf("fut_basic: exchange is required")
	}
	if !slices.Contains(FuturesContractBasicExchanges, p.Exchange) {
		return fmt.Errorf("fut_basic: invalid exchange %q", p.Exchange)
	}
	if p.FutType != "" && !slices.Contains(FuturesContractBasicFutTypes, p.FutType) {
		return fmt.Errorf("fut_basic: invalid fut_type %q", p.FutType)
	}
	if err := validateDate(FuturesContractBasicAPIName, "list_date", p.ListDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FuturesContractBasicFields, field) {
			return fmt.Errorf("fut_basic: unknown field %q", field)
		}
	}

	return nil
}

// FuturesContractBasicItem is one row of the fut_basic response.
type FuturesContractBasicItem struct {
	TSCode        string   `json:"ts_code"`
	Symbol        string   `json:"symbol"`
	Exchange      Exchange `json:"exchange"`
	Name          string   `json:"name"`
	FutCode       string   `json:"fut_code"`
	Multiplier    float64  `json:"multiplier"`
	TradeUnit     string   `json:"trade_unit"`
	PerUnit       float64  `json:"per_unit"`
	QuoteUnit     string   `json:"quote_unit"`
	QuoteUnitDesc string   `json:"quote_unit_desc"`
	DModeDesc     string   `json:"d_mode_desc"`
	ListDate      string   `json:"list_date"`
	DelistDate    string   `json:"delist_date"`
	DMonth        string   `json:"d_month"`
	LastDDate     string   `json:"last_ddate"`
	TradeTimeDesc string   `json:"trade_time_desc"`
}

// FuturesContractBasicList is a list of fut_basic rows.
type FuturesContractBasicList []*FuturesContractBasicItem

// FuturesContractBasic returns the list of the futures contracts of an
// exchange, including the contract code, the product code, the trading unit
// and the listing and delivery dates.
//
// API: fut_basic, see https://tushare.pro/document/2?doc_id=135.
// The API requires 2000 points and returns at most 10000 rows per request.
// It documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FuturesAPI) FuturesContractBasic(ctx context.Context, params *FuturesContractBasicParams, opts ...*RequestOption) (FuturesContractBasicList, error) {
	if params == nil {
		params = &FuturesContractBasicParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FuturesContractBasicAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FuturesContractBasicList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
