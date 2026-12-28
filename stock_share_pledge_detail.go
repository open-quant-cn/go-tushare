package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the pledge_detail response.
const (
	StockSharePledgeDetailFieldTSCode        = "ts_code"
	StockSharePledgeDetailFieldAnnDate       = "ann_date"
	StockSharePledgeDetailFieldHolderName    = "holder_name"
	StockSharePledgeDetailFieldPledgeAmount  = "pledge_amount"
	StockSharePledgeDetailFieldStartDate     = "start_date"
	StockSharePledgeDetailFieldEndDate       = "end_date"
	StockSharePledgeDetailFieldIsRelease     = "is_release"
	StockSharePledgeDetailFieldReleaseDate   = "release_date"
	StockSharePledgeDetailFieldPledgor       = "pledgor"
	StockSharePledgeDetailFieldHoldingAmount = "holding_amount"
	StockSharePledgeDetailFieldPledgedAmount = "pledged_amount"
	StockSharePledgeDetailFieldPTotalRatio   = "p_total_ratio"
	StockSharePledgeDetailFieldHTotalRatio   = "h_total_ratio"
	StockSharePledgeDetailFieldIsBuyback     = "is_buyback"
)

// Values accepted by the pledge_detail API.
var stockSharePledgeDetailFields = []string{
	StockSharePledgeDetailFieldTSCode,
	StockSharePledgeDetailFieldAnnDate,
	StockSharePledgeDetailFieldHolderName,
	StockSharePledgeDetailFieldPledgeAmount,
	StockSharePledgeDetailFieldStartDate,
	StockSharePledgeDetailFieldEndDate,
	StockSharePledgeDetailFieldIsRelease,
	StockSharePledgeDetailFieldReleaseDate,
	StockSharePledgeDetailFieldPledgor,
	StockSharePledgeDetailFieldHoldingAmount,
	StockSharePledgeDetailFieldPledgedAmount,
	StockSharePledgeDetailFieldPTotalRatio,
	StockSharePledgeDetailFieldHTotalRatio,
	StockSharePledgeDetailFieldIsBuyback,
}

// stockSharePledgeDetailAPIName is the name of the pledge_detail API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockSharePledgeDetailAPIName = "pledge_detail"

// StockSharePledgeDetailParams holds the input parameters of the pledge_detail API.
// Every parameter is optional.
type StockSharePledgeDetailParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the announcement date, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// StartDate is the first announcement date of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last announcement date of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockSharePledgeDetailParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("pledge_detail: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(stockSharePledgeDetailAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(stockSharePledgeDetailAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockSharePledgeDetailAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockSharePledgeDetailFields, field) {
			return fmt.Errorf("pledge_detail: unknown field %q", field)
		}
	}

	return nil
}

// StockSharePledgeDetailItem is one row of the pledge_detail response.
type StockSharePledgeDetailItem struct {
	TSCode        string  `json:"ts_code"`
	AnnDate       string  `json:"ann_date"`
	HolderName    string  `json:"holder_name"`
	PledgeAmount  float64 `json:"pledge_amount"`
	StartDate     string  `json:"start_date"`
	EndDate       string  `json:"end_date"`
	IsRelease     string  `json:"is_release"`
	ReleaseDate   string  `json:"release_date"`
	Pledgor       string  `json:"pledgor"`
	HoldingAmount float64 `json:"holding_amount"`
	PledgedAmount float64 `json:"pledged_amount"`
	PTotalRatio   float64 `json:"p_total_ratio"`
	HTotalRatio   float64 `json:"h_total_ratio"`
	IsBuyback     string  `json:"is_buyback"`
}

// StockSharePledgeDetailList is a list of pledge_detail rows.
type StockSharePledgeDetailList []*StockSharePledgeDetailItem

// SharePledgeDetail returns the share pledge details of the listed companies.
// The parameters select the stocks and the announcement dates to fetch, every
// parameter is optional.
//
// API: pledge_detail, see https://tushare.pro/document/2?doc_id=111.
// The API requires 2000 points and returns at most 1000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SharePledgeDetail(ctx context.Context, params *StockSharePledgeDetailParams, opts ...*RequestOption) (StockSharePledgeDetailList, error) {
	if params == nil {
		params = &StockSharePledgeDetailParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockSharePledgeDetailAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSharePledgeDetailList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
