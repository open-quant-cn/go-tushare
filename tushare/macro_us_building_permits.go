package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the us_bp response.
const (
	USBuildingPermitsFieldTradeDate = "trade_date"
	USBuildingPermitsFieldCategory  = "category"
	USBuildingPermitsFieldUnit      = "unit"
	USBuildingPermitsFieldValue     = "value"
)

// Values accepted by the us_bp API.
var usBuildingPermitsFields = []string{
	USBuildingPermitsFieldTradeDate,
	USBuildingPermitsFieldCategory,
	USBuildingPermitsFieldUnit,
	USBuildingPermitsFieldValue,
}

// usBuildingPermitsAPIName is the name of the us_bp API, it also keys the
// rate limit declared by the API in apiRateLimits.
const usBuildingPermitsAPIName = "us_bp"

// USBuildingPermitsParams holds the input parameters of the us_bp API.
// Every parameter is optional.
type USBuildingPermitsParams struct {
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
func (p *USBuildingPermitsParams) validate() error {
	if err := validateDate(usBuildingPermitsAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	if err := validateDate(usBuildingPermitsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(usBuildingPermitsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(usBuildingPermitsFields, field) {
			return fmt.Errorf("us_bp: unknown field %q", field)
		}
	}

	return nil
}

// USBuildingPermitsItem is one row of the us_bp response.
type USBuildingPermitsItem struct {
	TradeDate string  `json:"trade_date"`
	Category  string  `json:"category"`
	Unit      string  `json:"unit"`
	Value     float64 `json:"value"`
}

// USBuildingPermitsList is a list of us_bp rows.
type USBuildingPermitsList []*USBuildingPermitsItem

// USBuildingPermits returns the number of the new building permits of the
// United States.
//
// API: us_bp, see https://tushare.pro/document/2?doc_id=531.
// The API requires 5000 points and returns at most 300 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) USBuildingPermits(ctx context.Context, params *USBuildingPermitsParams, opts ...*RequestOption) (USBuildingPermitsList, error) {
	if params == nil {
		params = &USBuildingPermitsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: usBuildingPermitsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(USBuildingPermitsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
