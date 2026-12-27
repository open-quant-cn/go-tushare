package tushare

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Fields of the bse_mapping response.
const (
	StockBSEMappingFieldName     = "name"
	StockBSEMappingFieldOCode    = "o_code"
	StockBSEMappingFieldNCode    = "n_code"
	StockBSEMappingFieldListDate = "list_date"
)

// Values accepted by the bse_mapping API.
var (
	stockBSEMappingFields = []string{
		StockBSEMappingFieldName,
		StockBSEMappingFieldOCode,
		StockBSEMappingFieldNCode,
		StockBSEMappingFieldListDate,
	}

	// stockBSEMappingCodePattern matches one Beijing Stock Exchange code, six
	// digits followed by the .BJ suffix, or several codes separated by commas.
	stockBSEMappingCodePattern = regexp.MustCompile(`^\d{6}\.BJ(,\d{6}\.BJ)*$`)
)

// stockBSEMappingAPIName is the name of the bse_mapping API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockBSEMappingAPIName = "bse_mapping"

// StockBSEMappingParams holds the input parameters of the bse_mapping API.
type StockBSEMappingParams struct {
	// OCode is the old stock code, a single code or several codes separated by commas.
	OCode string `json:"o_code,omitempty"`
	// NCode is the new stock code, a single code or several codes separated by commas.
	NCode string `json:"n_code,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockBSEMappingParams) validate() error {
	if p.OCode != "" && !stockBSEMappingCodePattern.MatchString(p.OCode) {
		return fmt.Errorf("bse_mapping: invalid o_code %q", p.OCode)
	}
	if p.NCode != "" && !stockBSEMappingCodePattern.MatchString(p.NCode) {
		return fmt.Errorf("bse_mapping: invalid n_code %q", p.NCode)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockBSEMappingFields, field) {
			return fmt.Errorf("bse_mapping: unknown field %q", field)
		}
	}

	return nil
}

// StockBSEMappingItem is one row of the bse_mapping response.
type StockBSEMappingItem struct {
	Name     string `json:"name"`
	OCode    string `json:"o_code"`
	NCode    string `json:"n_code"`
	ListDate string `json:"list_date"`
}

// StockBSEMappingList is a list of bse_mapping rows.
type StockBSEMappingList []*StockBSEMappingItem

// BSEMapping returns the mapping between the old and the new codes of the
// stocks of the Beijing Stock Exchange. Every parameter is optional, the whole
// table is returned when none is set.
//
// API: bse_mapping, see https://tushare.pro/document/2?doc_id=375.
// The API requires 2000 points and returns at most 1000 rows per call, the
// whole table holds less than 300 rows, so the request is not paginated. It
// documents no frequency limit and falls back to the base rate limit of the
// client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) BSEMapping(ctx context.Context, params *StockBSEMappingParams, opts ...*RequestOption) (StockBSEMappingList, error) {
	if params == nil {
		params = &StockBSEMappingParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockBSEMappingAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockBSEMappingList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
