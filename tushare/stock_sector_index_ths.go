package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the ths_index response.
const (
	StockSectorIndexTHSFieldTSCode   = "ts_code"
	StockSectorIndexTHSFieldName     = "name"
	StockSectorIndexTHSFieldCount    = "count"
	StockSectorIndexTHSFieldExchange = "exchange"
	StockSectorIndexTHSFieldListDate = "list_date"
	StockSectorIndexTHSFieldType     = "type"
)

// Values accepted by the ths_index API.
var stockSectorIndexTHSFields = []string{
	StockSectorIndexTHSFieldTSCode,
	StockSectorIndexTHSFieldName,
	StockSectorIndexTHSFieldCount,
	StockSectorIndexTHSFieldExchange,
	StockSectorIndexTHSFieldListDate,
	StockSectorIndexTHSFieldType,
}

// stockSectorIndexTHSAPIName is the name of the ths_index API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockSectorIndexTHSAPIName = "ths_index"

// StockSectorIndexTHSExchange is the market of the index of the ths_index API.
type StockSectorIndexTHSExchange string

// Values accepted by StockSectorIndexTHSExchange.
const (
	StockSectorIndexTHSExchangeA  StockSectorIndexTHSExchange = "A"
	StockSectorIndexTHSExchangeHK StockSectorIndexTHSExchange = "HK"
	StockSectorIndexTHSExchangeUS StockSectorIndexTHSExchange = "US"
)

// stockSectorIndexTHSExchanges are the markets accepted by the ths_index API.
var stockSectorIndexTHSExchanges = []StockSectorIndexTHSExchange{
	StockSectorIndexTHSExchangeA,
	StockSectorIndexTHSExchangeHK,
	StockSectorIndexTHSExchangeUS,
}

// StockSectorIndexTHSType is the type of the index of the ths_index API.
type StockSectorIndexTHSType string

// Values accepted by StockSectorIndexTHSType.
const (
	StockSectorIndexTHSTypeConcept   StockSectorIndexTHSType = "N"
	StockSectorIndexTHSTypeIndustry  StockSectorIndexTHSType = "I"
	StockSectorIndexTHSTypeRegion    StockSectorIndexTHSType = "R"
	StockSectorIndexTHSTypeFeatured  StockSectorIndexTHSType = "S"
	StockSectorIndexTHSTypeStyle     StockSectorIndexTHSType = "ST"
	StockSectorIndexTHSTypeTheme     StockSectorIndexTHSType = "TH"
	StockSectorIndexTHSTypeBroadBase StockSectorIndexTHSType = "BB"
)

// stockSectorIndexTHSTypes are the index types accepted by the ths_index API.
var stockSectorIndexTHSTypes = []StockSectorIndexTHSType{
	StockSectorIndexTHSTypeConcept,
	StockSectorIndexTHSTypeIndustry,
	StockSectorIndexTHSTypeRegion,
	StockSectorIndexTHSTypeFeatured,
	StockSectorIndexTHSTypeStyle,
	StockSectorIndexTHSTypeTheme,
	StockSectorIndexTHSTypeBroadBase,
}

// StockSectorIndexTHSParams holds the input parameters of the ths_index API.
// Every parameter is optional.
type StockSectorIndexTHSParams struct {
	// TSCode is the code of the index, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// Exchange selects the market of the index.
	Exchange StockSectorIndexTHSExchange `json:"exchange,omitempty"`
	// Type selects the type of the index.
	Type StockSectorIndexTHSType `json:"type,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockSectorIndexTHSParams) validate() error {
	if p.Exchange != "" && !slices.Contains(stockSectorIndexTHSExchanges, p.Exchange) {
		return fmt.Errorf("ths_index: invalid exchange %q", p.Exchange)
	}
	if p.Type != "" && !slices.Contains(stockSectorIndexTHSTypes, p.Type) {
		return fmt.Errorf("ths_index: invalid type %q", p.Type)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockSectorIndexTHSFields, field) {
			return fmt.Errorf("ths_index: unknown field %q", field)
		}
	}

	return nil
}

// StockSectorIndexTHSItem is one row of the ths_index response.
type StockSectorIndexTHSItem struct {
	TSCode   string `json:"ts_code"`
	Name     string `json:"name"`
	Count    int    `json:"count"`
	Exchange string `json:"exchange"`
	ListDate string `json:"list_date"`
	Type     string `json:"type"`
}

// StockSectorIndexTHSList is a list of ths_index rows.
type StockSectorIndexTHSList []*StockSectorIndexTHSItem

// SectorIndexTHS returns the board indexes of Tonghuashun, including the
// concept, industry and featured indexes.
//
// API: ths_index, see https://tushare.pro/document/2?doc_id=259.
// The API requires 6000 points and returns at most 5000 rows per request, which
// covers every index, so the API asks not to loop over the data. It documents
// no limit and offset, so the request is not paginated, and no frequency
// limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) SectorIndexTHS(ctx context.Context, params *StockSectorIndexTHSParams, opts ...*RequestOption) (StockSectorIndexTHSList, error) {
	if params == nil {
		params = &StockSectorIndexTHSParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockSectorIndexTHSAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockSectorIndexTHSList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
