package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the repurchase response.
const (
	StockShareRepurchaseFieldTSCode    = "ts_code"
	StockShareRepurchaseFieldAnnDate   = "ann_date"
	StockShareRepurchaseFieldEndDate   = "end_date"
	StockShareRepurchaseFieldProc      = "proc"
	StockShareRepurchaseFieldExpDate   = "exp_date"
	StockShareRepurchaseFieldVol       = "vol"
	StockShareRepurchaseFieldAmount    = "amount"
	StockShareRepurchaseFieldHighLimit = "high_limit"
	StockShareRepurchaseFieldLowLimit  = "low_limit"
)

// Values accepted by the repurchase API.
var stockShareRepurchaseFields = []string{
	StockShareRepurchaseFieldTSCode,
	StockShareRepurchaseFieldAnnDate,
	StockShareRepurchaseFieldEndDate,
	StockShareRepurchaseFieldProc,
	StockShareRepurchaseFieldExpDate,
	StockShareRepurchaseFieldVol,
	StockShareRepurchaseFieldAmount,
	StockShareRepurchaseFieldHighLimit,
	StockShareRepurchaseFieldLowLimit,
}

// stockShareRepurchaseAPIName is the name of the repurchase API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockShareRepurchaseAPIName = "repurchase"

// StockShareRepurchaseParams holds the input parameters of the repurchase API.
// Every parameter is optional.
type StockShareRepurchaseParams struct {
	// AnnDate is the announcement date, formatted as YYYYMMDD, the API returns 2000 rows when no parameter is set.
	AnnDate string `json:"ann_date,omitempty"`
	// StartDate is the first announcement date of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last announcement date of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockShareRepurchaseParams) validate() error {
	if err := validateDate(stockShareRepurchaseAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(stockShareRepurchaseAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(stockShareRepurchaseAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockShareRepurchaseFields, field) {
			return fmt.Errorf("repurchase: unknown field %q", field)
		}
	}

	return nil
}

// StockShareRepurchaseItem is one row of the repurchase response.
type StockShareRepurchaseItem struct {
	TSCode    string  `json:"ts_code"`
	AnnDate   string  `json:"ann_date"`
	EndDate   string  `json:"end_date"`
	Proc      string  `json:"proc"`
	ExpDate   string  `json:"exp_date"`
	Vol       float64 `json:"vol"`
	Amount    float64 `json:"amount"`
	HighLimit float64 `json:"high_limit"`
	LowLimit  float64 `json:"low_limit"`
}

// StockShareRepurchaseList is a list of repurchase rows.
type StockShareRepurchaseList []*StockShareRepurchaseItem

// ShareRepurchase returns the share repurchase data of the listed companies. The
// parameters select the announcement dates to fetch, every parameter is optional.
//
// API: repurchase, see https://tushare.pro/document/2?doc_id=124.
// The API requires 2000 points and returns 2000 rows when no parameter is set. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) ShareRepurchase(ctx context.Context, params *StockShareRepurchaseParams, opts ...*RequestOption) (StockShareRepurchaseList, error) {
	if params == nil {
		params = &StockShareRepurchaseParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockShareRepurchaseAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockShareRepurchaseList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
