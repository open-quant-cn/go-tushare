package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_job_offers response.
const (
	USJOLTSFieldTSDate   = "ts_date"
	USJOLTSFieldCategory = "category"
	USJOLTSFieldUnit     = "unit"
	USJOLTSFieldValue    = "value"
)

// Values accepted by the us_job_offers API.
var usjoltsFields = []string{
	USJOLTSFieldTSDate,
	USJOLTSFieldCategory,
	USJOLTSFieldUnit,
	USJOLTSFieldValue,
}

// usjoltsAPIName is the name of the us_job_offers API, it also keys the
// rate limit declared by the API in apiRateLimits.
const usjoltsAPIName = "us_job_offers"

// USJOLTSParams holds the input parameters of the us_job_offers API.
// Every parameter is optional.
type USJOLTSParams struct {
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
func (p *USJOLTSParams) validate() error {
	if err := validateDate(usjoltsAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(usjoltsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(usjoltsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(usjoltsFields, field) {
			return fmt.Errorf("us_job_offers: unknown field %q", field)
		}
	}

	return nil
}

// USJOLTSItem is one row of the us_job_offers response.
type USJOLTSItem struct {
	TSDate   string  `json:"ts_date"`
	Category string  `json:"category"`
	Unit     string  `json:"unit"`
	Value    float64 `json:"value"`
}

// USJOLTSList is a list of us_job_offers rows.
type USJOLTSList []*USJOLTSItem

// USJOLTS returns the new job offers of the Job Openings and Labor Turnover
// Survey of the United States, the API returns the date in the ts_date column.
//
// API: us_job_offers, see https://tushare.pro/document/2?doc_id=533.
// The API requires 5000 points and returns at most 300 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) USJOLTS(ctx context.Context, params *USJOLTSParams, opts ...*RequestOption) (USJOLTSList, error) {
	if params == nil {
		params = &USJOLTSParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: usjoltsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USJOLTSList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
