package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the fund_flow_kofia response.
const (
	KRFundFlowFieldTradeDate             = "trade_date"
	KRFundFlowFieldCisType               = "cis_type"
	KRFundFlowFieldPublicPrivate         = "public_private"
	KRFundFlowFieldFundCategory          = "fund_category"
	KRFundFlowFieldEtfIncluded           = "etf_included"
	KRFundFlowFieldTotalEstablishment    = "total_establishment"
	KRFundFlowFieldTotalTermination      = "total_termination"
	KRFundFlowFieldTotalChange           = "total_change"
	KRFundFlowFieldDomesticEstablishment = "domestic_establishment"
	KRFundFlowFieldDomesticTermination   = "domestic_termination"
	KRFundFlowFieldDomesticChange        = "domestic_change"
	KRFundFlowFieldOverseasEstablishment = "overseas_establishment"
	KRFundFlowFieldOverseasTermination   = "overseas_termination"
	KRFundFlowFieldOverseasChange        = "overseas_change"
)

// Values accepted by the fund_flow_kofia API.
var KrFundFlowFields = []string{
	KRFundFlowFieldTradeDate,
	KRFundFlowFieldCisType,
	KRFundFlowFieldPublicPrivate,
	KRFundFlowFieldFundCategory,
	KRFundFlowFieldEtfIncluded,
	KRFundFlowFieldTotalEstablishment,
	KRFundFlowFieldTotalTermination,
	KRFundFlowFieldTotalChange,
	KRFundFlowFieldDomesticEstablishment,
	KRFundFlowFieldDomesticTermination,
	KRFundFlowFieldDomesticChange,
	KRFundFlowFieldOverseasEstablishment,
	KRFundFlowFieldOverseasTermination,
	KRFundFlowFieldOverseasChange,
}

// KrFundFlowAPIName is the name of the fund_flow_kofia API, it also keys the
// rate limit declared by the API in apiRateLimits.
const KrFundFlowAPIName = "fund_flow_kofia"

// KRFundFlowParams holds the input parameters of the fund_flow_kofia API.
// Every parameter is optional.
type KRFundFlowParams struct {
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// StartDate is the first day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *KRFundFlowParams) validate() error {
	if err := validateDate(KrFundFlowAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(KrFundFlowAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(KrFundFlowAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(KrFundFlowFields, field) {
			return fmt.Errorf("fund_flow_kofia: unknown field %q", field)
		}
	}

	return nil
}

// KRFundFlowItem is one row of the fund_flow_kofia response.
type KRFundFlowItem struct {
	TradeDate             string  `json:"trade_date"`
	CisType               string  `json:"cis_type"`
	PublicPrivate         string  `json:"public_private"`
	FundCategory          string  `json:"fund_category"`
	EtfIncluded           string  `json:"etf_included"`
	TotalEstablishment    float64 `json:"total_establishment"`
	TotalTermination      float64 `json:"total_termination"`
	TotalChange           float64 `json:"total_change"`
	DomesticEstablishment float64 `json:"domestic_establishment"`
	DomesticTermination   float64 `json:"domestic_termination"`
	DomesticChange        float64 `json:"domestic_change"`
	OverseasEstablishment float64 `json:"overseas_establishment"`
	OverseasTermination   float64 `json:"overseas_termination"`
	OverseasChange        float64 `json:"overseas_change"`
}

// KRFundFlowList is a list of fund_flow_kofia rows.
type KRFundFlowList []*KRFundFlowItem

// KRFundFlow returns the inflows and the outflows of the Korean funds.
//
// API: fund_flow_kofia, see https://tushare.pro/document/2?doc_id=513.
// The API requires 5000 points and returns at most 3000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) KRFundFlow(ctx context.Context, params *KRFundFlowParams, opts ...*RequestOption) (KRFundFlowList, error) {
	if params == nil {
		params = &KRFundFlowParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: KrFundFlowAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(KRFundFlowList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
