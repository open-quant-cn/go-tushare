package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the etf_sz_cons response.
const (
	FundETFDailyPCFConstituentSZFieldTradeDate = "trade_date"
	FundETFDailyPCFConstituentSZFieldTSCode    = "ts_code"
	FundETFDailyPCFConstituentSZFieldConCode   = "con_code"
	FundETFDailyPCFConstituentSZFieldConName   = "con_name"
	FundETFDailyPCFConstituentSZFieldQty       = "qty"
	FundETFDailyPCFConstituentSZFieldSubFlag   = "sub_flag"
	FundETFDailyPCFConstituentSZFieldCpr       = "cpr"
	FundETFDailyPCFConstituentSZFieldRdr       = "rdr"
	FundETFDailyPCFConstituentSZFieldSubCc     = "sub_cc"
	FundETFDailyPCFConstituentSZFieldRedCc     = "red_cc"
	FundETFDailyPCFConstituentSZFieldExchange  = "exchange"
)

// Values accepted by the etf_sz_cons API.
var FundETFDailyPCFConstituentSZFields = []string{
	FundETFDailyPCFConstituentSZFieldTradeDate,
	FundETFDailyPCFConstituentSZFieldTSCode,
	FundETFDailyPCFConstituentSZFieldConCode,
	FundETFDailyPCFConstituentSZFieldConName,
	FundETFDailyPCFConstituentSZFieldQty,
	FundETFDailyPCFConstituentSZFieldSubFlag,
	FundETFDailyPCFConstituentSZFieldCpr,
	FundETFDailyPCFConstituentSZFieldRdr,
	FundETFDailyPCFConstituentSZFieldSubCc,
	FundETFDailyPCFConstituentSZFieldRedCc,
	FundETFDailyPCFConstituentSZFieldExchange,
}

// FundETFDailyPCFConstituentSZAPIName is the name of the etf_sz_cons API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FundETFDailyPCFConstituentSZAPIName = "etf_sz_cons"

// FundETFDailyPCFConstituentSZParams holds the input parameters of the etf_sz_cons API.
// Every parameter is optional.
type FundETFDailyPCFConstituentSZParams struct {
	// TSCode is the TS fund code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// ConCode is the code of a constituent, the API also returns the codes of the Hong Kong and the interbank markets, so it is sent as is.
	ConCode string `json:"con_code,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundETFDailyPCFConstituentSZParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("etf_sz_cons: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(FundETFDailyPCFConstituentSZAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(FundETFDailyPCFConstituentSZAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FundETFDailyPCFConstituentSZAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FundETFDailyPCFConstituentSZFields, field) {
			return fmt.Errorf("etf_sz_cons: unknown field %q", field)
		}
	}

	return nil
}

// FundETFDailyPCFConstituentSZItem is one row of the etf_sz_cons response.
type FundETFDailyPCFConstituentSZItem struct {
	TradeDate string  `json:"trade_date"`
	TSCode    string  `json:"ts_code"`
	ConCode   string  `json:"con_code"`
	ConName   string  `json:"con_name"`
	Qty       int     `json:"qty"`
	SubFlag   string  `json:"sub_flag"`
	Cpr       float64 `json:"cpr"`
	Rdr       float64 `json:"rdr"`
	SubCc     float64 `json:"sub_cc"`
	RedCc     float64 `json:"red_cc"`
	Exchange  string  `json:"exchange"`
}

// FundETFDailyPCFConstituentSZList is a list of etf_sz_cons rows.
type FundETFDailyPCFConstituentSZList []*FundETFDailyPCFConstituentSZItem

// ETFDailyPCFConstituentSZ returns the constituents of the portfolio
// composition files disclosed before the open by the ETFs of the Shenzhen
// Stock Exchange, the data starts in April 2008.
//
// API: etf_sz_cons, see https://tushare.pro/document/2?doc_id=472.
// The API requires 8000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFDailyPCFConstituentSZ(ctx context.Context, params *FundETFDailyPCFConstituentSZParams, opts ...*RequestOption) (FundETFDailyPCFConstituentSZList, error) {
	if params == nil {
		params = &FundETFDailyPCFConstituentSZParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FundETFDailyPCFConstituentSZAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFDailyPCFConstituentSZList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
