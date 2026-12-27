package tushare

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Exchange is the exchange code of a stock.
type Exchange string

const (
	// ExchangeSSE is the Shanghai Stock Exchange.
	ExchangeSSE Exchange = "SSE"
	// ExchangeSZSE is the Shenzhen Stock Exchange.
	ExchangeSZSE Exchange = "SZSE"
	// ExchangeBSE is the Beijing Stock Exchange.
	ExchangeBSE Exchange = "BSE"
)

// Market is the market category of a stock.
type Market string

const (
	// MarketMain is the main board.
	MarketMain Market = "主板"
	// MarketGEM is the ChiNext board.
	MarketGEM Market = "创业板"
	// MarketSTAR is the STAR Market.
	MarketSTAR Market = "科创板"
	// MarketCDR is the CDR market.
	MarketCDR Market = "CDR"
	// MarketBSE is the Beijing Stock Exchange market.
	MarketBSE Market = "北交所"
)

// ListStatus is the listing status of a stock.
type ListStatus string

const (
	// ListStatusListed is a listed stock.
	ListStatusListed ListStatus = "L"
	// ListStatusDelisted is a delisted stock.
	ListStatusDelisted ListStatus = "D"
	// ListStatusSuspended is a stock whose listing is suspended.
	ListStatusSuspended ListStatus = "P"
	// ListStatusNotTraded is a stock approved but not traded yet.
	ListStatusNotTraded ListStatus = "G"
	// ListStatusUnlisted is an unlisted stock.
	ListStatusUnlisted ListStatus = "UN"
)

// IsHS tells whether a stock is a Shanghai-Hong Kong or Shenzhen-Hong Kong
// Stock Connect target.
type IsHS string

const (
	// IsHSNo is not a target.
	IsHSNo IsHS = "N"
	// IsHSShanghai is a Shanghai-Hong Kong Stock Connect target.
	IsHSShanghai IsHS = "H"
	// IsHSShenzhen is a Shenzhen-Hong Kong Stock Connect target.
	IsHSShenzhen IsHS = "S"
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
	stockBasicMarkets      = []Market{MarketMain, MarketGEM, MarketSTAR, MarketCDR, MarketBSE}
	stockBasicListStatuses = []ListStatus{ListStatusListed, ListStatusDelisted, ListStatusSuspended, ListStatusNotTraded, ListStatusUnlisted}
	stockBasicExchanges    = []Exchange{ExchangeSSE, ExchangeSZSE, ExchangeBSE}
	stockBasicIsHS         = []IsHS{IsHSNo, IsHSShanghai, IsHSShenzhen}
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
	TSCode string
	// Name is the stock name.
	Name string
	// Market is the market category.
	Market Market
	// ListStatus is the listing status, the API defaults to ListStatusListed.
	ListStatus ListStatus
	// Exchange is the exchange code.
	Exchange Exchange
	// IsHS tells whether the stock is a Stock Connect target.
	IsHS IsHS
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string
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
	TSCode     string     `json:"ts_code"`
	Symbol     string     `json:"symbol"`
	Name       string     `json:"name"`
	Area       string     `json:"area"`
	Industry   string     `json:"industry"`
	FullName   string     `json:"fullname"`
	EnName     string     `json:"enname"`
	CNSpell    string     `json:"cnspell"`
	Market     Market     `json:"market"`
	Exchange   Exchange   `json:"exchange"`
	CurrType   string     `json:"curr_type"`
	ListStatus ListStatus `json:"list_status"`
	ListDate   string     `json:"list_date"`
	DelistDate string     `json:"delist_date"`
	IsHS       IsHS       `json:"is_hs"`
	ActName    string     `json:"act_name"`
	ActEntType string     `json:"act_ent_type"`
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
