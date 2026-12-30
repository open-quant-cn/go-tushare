package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the etf_sh_cons response.
const (
	FundETFDailyPCFConstituentSHFieldTradeDate = "trade_date"
	FundETFDailyPCFConstituentSHFieldTSCode    = "ts_code"
	FundETFDailyPCFConstituentSHFieldConCode   = "con_code"
	FundETFDailyPCFConstituentSHFieldConName   = "con_name"
	FundETFDailyPCFConstituentSHFieldQty       = "qty"
	FundETFDailyPCFConstituentSHFieldSubFlag   = "sub_flag"
	FundETFDailyPCFConstituentSHFieldCpr       = "cpr"
	FundETFDailyPCFConstituentSHFieldRdr       = "rdr"
	FundETFDailyPCFConstituentSHFieldSca       = "sca"
	FundETFDailyPCFConstituentSHFieldExchange  = "exchange"
)

// Values accepted by the etf_sh_cons API.
var FundETFDailyPCFConstituentSHFields = []string{
	FundETFDailyPCFConstituentSHFieldTradeDate,
	FundETFDailyPCFConstituentSHFieldTSCode,
	FundETFDailyPCFConstituentSHFieldConCode,
	FundETFDailyPCFConstituentSHFieldConName,
	FundETFDailyPCFConstituentSHFieldQty,
	FundETFDailyPCFConstituentSHFieldSubFlag,
	FundETFDailyPCFConstituentSHFieldCpr,
	FundETFDailyPCFConstituentSHFieldRdr,
	FundETFDailyPCFConstituentSHFieldSca,
	FundETFDailyPCFConstituentSHFieldExchange,
}

// FundETFDailyPCFConstituentSHAPIName is the name of the etf_sh_cons API, it also keys the
// rate limit declared by the API in apiRateLimits.
const FundETFDailyPCFConstituentSHAPIName = "etf_sh_cons"

// FundETFDailyPCFConstituentSHParams holds the input parameters of the etf_sh_cons API.
// Every parameter is optional.
type FundETFDailyPCFConstituentSHParams struct {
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
func (p *FundETFDailyPCFConstituentSHParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("etf_sh_cons: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(FundETFDailyPCFConstituentSHAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(FundETFDailyPCFConstituentSHAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(FundETFDailyPCFConstituentSHAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(FundETFDailyPCFConstituentSHFields, field) {
			return fmt.Errorf("etf_sh_cons: unknown field %q", field)
		}
	}

	return nil
}

// FundETFDailyPCFConstituentSHItem is one row of the etf_sh_cons response.
type FundETFDailyPCFConstituentSHItem struct {
	TradeDate string `json:"trade_date"`
	TSCode    string `json:"ts_code"`
	ConCode   string `json:"con_code"`
	ConName   string `json:"con_name"`
	Qty       int    `json:"qty"`
	SubFlag   string `json:"sub_flag"`
	Cpr       string `json:"cpr"`
	Rdr       string `json:"rdr"`
	Sca       string `json:"sca"`
	Exchange  string `json:"exchange"`
}

// FundETFDailyPCFConstituentSHList is a list of etf_sh_cons rows.
type FundETFDailyPCFConstituentSHList []*FundETFDailyPCFConstituentSHItem

// ETFDailyPCFConstituentSH returns the constituents of the portfolio
// composition files disclosed before the open by the ETFs of the Shanghai
// Stock Exchange, the data starts in May 2007.
//
// API: etf_sh_cons, see https://tushare.pro/document/2?doc_id=471.
// The API requires 8000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFDailyPCFConstituentSH(ctx context.Context, params *FundETFDailyPCFConstituentSHParams, opts ...*RequestOption) (FundETFDailyPCFConstituentSHList, error) {
	if params == nil {
		params = &FundETFDailyPCFConstituentSHParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: FundETFDailyPCFConstituentSHAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFDailyPCFConstituentSHList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
