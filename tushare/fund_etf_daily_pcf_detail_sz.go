package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the etf_bs_sz_detail response.
const (
	FundETFDailyPCFDetailSZFieldAnnDate                = "ann_date"
	FundETFDailyPCFDetailSZFieldTradeDate              = "trade_date"
	FundETFDailyPCFDetailSZFieldTSCode                 = "ts_code"
	FundETFDailyPCFDetailSZFieldEtfName                = "etf_name"
	FundETFDailyPCFDetailSZFieldCompName               = "comp_name"
	FundETFDailyPCFDetailSZFieldPreCashComponent       = "pre_cash_component"
	FundETFDailyPCFDetailSZFieldNavpercu               = "navpercu"
	FundETFDailyPCFDetailSZFieldNav                    = "nav"
	FundETFDailyPCFDetailSZFieldEstimatedCashComponent = "estimated_cash_component"
	FundETFDailyPCFDetailSZFieldMaxCashRatio           = "max_cash_ratio"
	FundETFDailyPCFDetailSZFieldCreationLimit          = "creation_limit"
	FundETFDailyPCFDetailSZFieldRedemptionLimit        = "redemption_limit"
	FundETFDailyPCFDetailSZFieldPublishIopv            = "publish_iopv"
	FundETFDailyPCFDetailSZFieldCreationRedemptionUnit = "creation_redemption_unit"
	FundETFDailyPCFDetailSZFieldCreationRedemption     = "creation_redemption"
)

// Values accepted by the etf_bs_sz_detail API.
var fundETFDailyPCFDetailSZFields = []string{
	FundETFDailyPCFDetailSZFieldAnnDate,
	FundETFDailyPCFDetailSZFieldTradeDate,
	FundETFDailyPCFDetailSZFieldTSCode,
	FundETFDailyPCFDetailSZFieldEtfName,
	FundETFDailyPCFDetailSZFieldCompName,
	FundETFDailyPCFDetailSZFieldPreCashComponent,
	FundETFDailyPCFDetailSZFieldNavpercu,
	FundETFDailyPCFDetailSZFieldNav,
	FundETFDailyPCFDetailSZFieldEstimatedCashComponent,
	FundETFDailyPCFDetailSZFieldMaxCashRatio,
	FundETFDailyPCFDetailSZFieldCreationLimit,
	FundETFDailyPCFDetailSZFieldRedemptionLimit,
	FundETFDailyPCFDetailSZFieldPublishIopv,
	FundETFDailyPCFDetailSZFieldCreationRedemptionUnit,
	FundETFDailyPCFDetailSZFieldCreationRedemption,
}

// fundETFDailyPCFDetailSZAPIName is the name of the etf_bs_sz_detail API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundETFDailyPCFDetailSZAPIName = "etf_bs_sz_detail"

// FundETFDailyPCFDetailSZParams holds the input parameters of the etf_bs_sz_detail API.
// Every parameter is optional.
type FundETFDailyPCFDetailSZParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// TSCode is the TS fund code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundETFDailyPCFDetailSZParams) validate() error {
	if err := validateDate(fundETFDailyPCFDetailSZAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("etf_bs_sz_detail: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(fundETFDailyPCFDetailSZAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(fundETFDailyPCFDetailSZAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundETFDailyPCFDetailSZFields, field) {
			return fmt.Errorf("etf_bs_sz_detail: unknown field %q", field)
		}
	}

	return nil
}

// FundETFDailyPCFDetailSZItem is one row of the etf_bs_sz_detail response.
type FundETFDailyPCFDetailSZItem struct {
	AnnDate                string  `json:"ann_date"`
	TradeDate              string  `json:"trade_date"`
	TSCode                 string  `json:"ts_code"`
	EtfName                string  `json:"etf_name"`
	CompName               string  `json:"comp_name"`
	PreCashComponent       string  `json:"pre_cash_component"`
	Navpercu               string  `json:"navpercu"`
	Nav                    float64 `json:"nav"`
	EstimatedCashComponent float64 `json:"estimated_cash_component"`
	MaxCashRatio           float64 `json:"max_cash_ratio"`
	CreationLimit          string  `json:"creation_limit"`
	RedemptionLimit        string  `json:"redemption_limit"`
	PublishIopv            string  `json:"publish_iopv"`
	CreationRedemptionUnit int     `json:"creation_redemption_unit"`
	CreationRedemption     string  `json:"creation_redemption"`
}

// FundETFDailyPCFDetailSZList is a list of etf_bs_sz_detail rows.
type FundETFDailyPCFDetailSZList []*FundETFDailyPCFDetailSZItem

// ETFDailyPCFDetailSZ returns the details of the creation and redemption
// lists disclosed before the open by the ETFs of the Shenzhen Stock Exchange,
// the data covers May 2008 to now.
//
// API: etf_bs_sz_detail, see https://tushare.pro/document/2?doc_id=536.
// The API requires 8000 points and returns at most 5000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFDailyPCFDetailSZ(ctx context.Context, params *FundETFDailyPCFDetailSZParams, opts ...*RequestOption) (FundETFDailyPCFDetailSZList, error) {
	if params == nil {
		params = &FundETFDailyPCFDetailSZParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fundETFDailyPCFDetailSZAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFDailyPCFDetailSZList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
