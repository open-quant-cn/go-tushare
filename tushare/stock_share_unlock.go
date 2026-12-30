package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the share_float response.
const (
	StockShareUnlockFieldTSCode     = "ts_code"
	StockShareUnlockFieldAnnDate    = "ann_date"
	StockShareUnlockFieldFloatDate  = "float_date"
	StockShareUnlockFieldFloatShare = "float_share"
	StockShareUnlockFieldFloatRatio = "float_ratio"
	StockShareUnlockFieldHolderName = "holder_name"
	StockShareUnlockFieldShareType  = "share_type"
)

// Values accepted by the share_float API.
var StockShareUnlockFields = []string{
	StockShareUnlockFieldTSCode,
	StockShareUnlockFieldAnnDate,
	StockShareUnlockFieldFloatDate,
	StockShareUnlockFieldFloatShare,
	StockShareUnlockFieldFloatRatio,
	StockShareUnlockFieldHolderName,
	StockShareUnlockFieldShareType,
}

// StockShareUnlockAPIName is the name of the share_float API, it also keys the
// rate limit declared by the API in apiRateLimits.
const StockShareUnlockAPIName = "share_float"

// StockShareUnlockParams holds the input parameters of the share_float API.
// TSCode or AnnDate is required.
type StockShareUnlockParams struct {
	// TSCode is the TS stock code, a single code or several codes separated by commas.
	TSCode string `json:"ts_code,omitempty"`
	// AnnDate is the announcement date, formatted as YYYYMMDD.
	AnnDate string `json:"ann_date,omitempty"`
	// FloatDate is the unlock date, formatted as YYYYMMDD.
	FloatDate string `json:"float_date,omitempty"`
	// StartDate is the first unlock date of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last unlock date of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockShareUnlockParams) validate() error {
	if p.TSCode == "" && p.AnnDate == "" {
		return fmt.Errorf("share_float: ts_code or ann_date is required")
	}
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("share_float: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(StockShareUnlockAPIName, "ann_date", p.AnnDate); err != nil {
		return err
	}
	if err := validateDate(StockShareUnlockAPIName, "float_date", p.FloatDate); err != nil {
		return err
	}
	if err := validateDate(StockShareUnlockAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(StockShareUnlockAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(StockShareUnlockFields, field) {
			return fmt.Errorf("share_float: unknown field %q", field)
		}
	}

	return nil
}

// StockShareUnlockItem is one row of the share_float response.
type StockShareUnlockItem struct {
	TSCode     string  `json:"ts_code"`
	AnnDate    string  `json:"ann_date"`
	FloatDate  string  `json:"float_date"`
	FloatShare float64 `json:"float_share"`
	FloatRatio float64 `json:"float_ratio"`
	HolderName string  `json:"holder_name"`
	ShareType  string  `json:"share_type"`
}

// StockShareUnlockList is a list of share_float rows.
type StockShareUnlockList []*StockShareUnlockItem

// ShareUnlock returns the unlock schedule of the restricted shares. The
// parameters select the stocks, the announcement dates and the unlock dates to
// fetch, ts_code or ann_date is required.
//
// API: share_float, see https://tushare.pro/document/2?doc_id=160.
// The API requires 120 points, limits the requests per minute without documenting
// the number and returns at most 10000 rows per request with no limit on the
// total. It documents no limit and offset, so the request is not paginated, and it
// falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) ShareUnlock(ctx context.Context, params *StockShareUnlockParams, opts ...*RequestOption) (StockShareUnlockList, error) {
	if params == nil {
		params = &StockShareUnlockParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: StockShareUnlockAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockShareUnlockList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
