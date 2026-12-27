package tushare

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// StockBasicMarket is the market category of a stock.
type StockBasicMarket string

const (
	// StockBasicMarketMain is the main board.
	StockBasicMarketMain StockBasicMarket = "主板"
	// StockBasicMarketGEM is the ChiNext board.
	StockBasicMarketGEM StockBasicMarket = "创业板"
	// StockBasicMarketSTAR is the STAR Market.
	StockBasicMarketSTAR StockBasicMarket = "科创板"
	// StockBasicMarketCDR is the CDR market.
	StockBasicMarketCDR StockBasicMarket = "CDR"
	// StockBasicMarketBSE is the Beijing Stock Exchange market.
	StockBasicMarketBSE StockBasicMarket = "北交所"
)

// StockBasicListStatus is the listing status of a stock.
type StockBasicListStatus string

const (
	// StockBasicListStatusListed is a listed stock.
	StockBasicListStatusListed StockBasicListStatus = "L"
	// StockBasicListStatusDelisted is a delisted stock.
	StockBasicListStatusDelisted StockBasicListStatus = "D"
	// StockBasicListStatusSuspended is a stock whose listing is suspended.
	StockBasicListStatusSuspended StockBasicListStatus = "P"
	// StockBasicListStatusNotTraded is a stock approved but not traded yet.
	StockBasicListStatusNotTraded StockBasicListStatus = "G"
	// StockBasicListStatusUnlisted is an unlisted stock.
	StockBasicListStatusUnlisted StockBasicListStatus = "UN"
)

// StockBasicIsHS tells whether a stock is a Shanghai-Hong Kong or
// Shenzhen-Hong Kong Stock Connect target.
type StockBasicIsHS string

const (
	// StockBasicIsHSNo is not a target.
	StockBasicIsHSNo StockBasicIsHS = "N"
	// StockBasicIsHSShanghai is a Shanghai-Hong Kong Stock Connect target.
	StockBasicIsHSShanghai StockBasicIsHS = "H"
	// StockBasicIsHSShenzhen is a Shenzhen-Hong Kong Stock Connect target.
	StockBasicIsHSShenzhen StockBasicIsHS = "S"
)

// Fields of the stock_basic response.
const (
	StockBasicFieldTSCode     = "ts_code"
	StockBasicFieldSymbol     = "symbol"
	StockBasicFieldName       = "name"
	StockBasicFieldArea       = "area"
	StockBasicFieldIndustry   = "industry"
	StockBasicFieldFullName   = "fullname"
	StockBasicFieldEnName     = "enname"
	StockBasicFieldCNSpell    = "cnspell"
	StockBasicFieldMarket     = "market"
	StockBasicFieldExchange   = "exchange"
	StockBasicFieldCurrType   = "curr_type"
	StockBasicFieldListStatus = "list_status"
	StockBasicFieldListDate   = "list_date"
	StockBasicFieldDelistDate = "delist_date"
	StockBasicFieldIsHS       = "is_hs"
	StockBasicFieldActName    = "act_name"
	StockBasicFieldActEntType = "act_ent_type"
)

// Values accepted by the stock_basic API.
var (
	stockBasicMarkets      = []StockBasicMarket{StockBasicMarketMain, StockBasicMarketGEM, StockBasicMarketSTAR, StockBasicMarketCDR, StockBasicMarketBSE}
	stockBasicListStatuses = []StockBasicListStatus{StockBasicListStatusListed, StockBasicListStatusDelisted, StockBasicListStatusSuspended, StockBasicListStatusNotTraded, StockBasicListStatusUnlisted}
	stockBasicExchanges    = []Exchange{ExchangeSSE, ExchangeSZSE, ExchangeBSE}
	stockBasicIsHS         = []StockBasicIsHS{StockBasicIsHSNo, StockBasicIsHSShanghai, StockBasicIsHSShenzhen}
	stockBasicFields       = []string{
		StockBasicFieldTSCode,
		StockBasicFieldSymbol,
		StockBasicFieldName,
		StockBasicFieldArea,
		StockBasicFieldIndustry,
		StockBasicFieldFullName,
		StockBasicFieldEnName,
		StockBasicFieldCNSpell,
		StockBasicFieldMarket,
		StockBasicFieldExchange,
		StockBasicFieldCurrType,
		StockBasicFieldListStatus,
		StockBasicFieldListDate,
		StockBasicFieldDelistDate,
		StockBasicFieldIsHS,
		StockBasicFieldActName,
		StockBasicFieldActEntType,
	}

	// tsCodePattern matches one TS stock code, six digits followed by the .SH,
	// .SZ or .BJ suffix, or several codes separated by commas.
	tsCodePattern = regexp.MustCompile(`^\d{6}\.(SH|SZ|BJ)(,\d{6}\.(SH|SZ|BJ))*$`)
)

// stockBasicAPIName is the name of the stock_basic API, it also keys the rate
// limit declared by the API in apiRateLimits.
const stockBasicAPIName = "stock_basic"

// StockBasicParams holds the input parameters of the stock_basic API.
type StockBasicParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// Name is the stock name.
	Name string `json:"name,omitempty"`
	// Market is the market category.
	Market StockBasicMarket `json:"market,omitempty"`
	// ListStatus is the listing status, the API defaults to StockBasicListStatusListed.
	ListStatus StockBasicListStatus `json:"list_status,omitempty"`
	// Exchange is the exchange code.
	Exchange Exchange `json:"exchange,omitempty"`
	// IsHS tells whether the stock is a Stock Connect target.
	IsHS StockBasicIsHS `json:"is_hs,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"fields,omitempty"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockBasicParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("stock_basic: invalid ts_code %q", p.TSCode)
	}
	if p.Market != "" && !slices.Contains(stockBasicMarkets, p.Market) {
		return fmt.Errorf("stock_basic: invalid market %q", p.Market)
	}
	if p.ListStatus != "" && !slices.Contains(stockBasicListStatuses, p.ListStatus) {
		return fmt.Errorf("stock_basic: invalid list_status %q", p.ListStatus)
	}
	if p.Exchange != "" && !slices.Contains(stockBasicExchanges, p.Exchange) {
		return fmt.Errorf("stock_basic: invalid exchange %q", p.Exchange)
	}
	if p.IsHS != "" && !slices.Contains(stockBasicIsHS, p.IsHS) {
		return fmt.Errorf("stock_basic: invalid is_hs %q", p.IsHS)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockBasicFields, field) {
			return fmt.Errorf("stock_basic: unknown field %q", field)
		}
	}

	return nil
}

// StockBasicItem is one row of the stock_basic response.
type StockBasicItem struct {
	TSCode     string               `json:"ts_code"`
	Symbol     string               `json:"symbol"`
	Name       string               `json:"name"`
	Area       string               `json:"area"`
	Industry   string               `json:"industry"`
	FullName   string               `json:"fullname"`
	EnName     string               `json:"enname"`
	CNSpell    string               `json:"cnspell"`
	Market     StockBasicMarket     `json:"market"`
	Exchange   Exchange             `json:"exchange"`
	CurrType   string               `json:"curr_type"`
	ListStatus StockBasicListStatus `json:"list_status"`
	ListDate   string               `json:"list_date"`
	DelistDate string               `json:"delist_date"`
	IsHS       StockBasicIsHS       `json:"is_hs"`
	ActName    string               `json:"act_name"`
	ActEntType string               `json:"act_ent_type"`
}

// StockBasicList is a list of stock_basic rows.
type StockBasicList []*StockBasicItem

// StockBasic returns the basic information of stocks, including code, name,
// listing date and delisting date.
//
// API: stock_basic, see https://tushare.pro/document/2?doc_id=25.
// The API returns at most 6000 rows per call and requires 2000 points, with a
// limit of 50 requests per minute. One call returns every row, so the request
// is not paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) StockBasic(ctx context.Context, params *StockBasicParams, opts ...*RequestOption) (StockBasicList, error) {
	reqParams := make(map[string]any)
	var fields []string

	if params != nil {
		if err := params.validate(); err != nil {
			return nil, err
		}
		if params.TSCode != "" {
			reqParams["ts_code"] = params.TSCode
		}
		if params.Name != "" {
			reqParams["name"] = params.Name
		}
		if params.Market != "" {
			reqParams["market"] = string(params.Market)
		}
		if params.ListStatus != "" {
			reqParams["list_status"] = string(params.ListStatus)
		}
		if params.Exchange != "" {
			reqParams["exchange"] = string(params.Exchange)
		}
		if params.IsHS != "" {
			reqParams["is_hs"] = string(params.IsHS)
		}
		fields = params.Fields
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockBasicAPIName,
		Params:  reqParams,
		Fields:  strings.Join(fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockBasicList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
