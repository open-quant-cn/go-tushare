package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the factor_list response.
const (
	StockFactorListFieldFactorName = "factor_name"
	StockFactorListFieldAssetType  = "asset_type"
	StockFactorListFieldFactorType = "factor_type"
	StockFactorListFieldFactorDesc = "factor_desc"
)

// Values accepted by the factor_list API.
var (
	stockFactorListAssetTypes  = []StockFactorListAssetType{StockFactorListAssetTypeStock, StockFactorListAssetTypeIndex, StockFactorListAssetTypeETF, StockFactorListAssetTypeConvertibleBond}
	stockFactorListFactorTypes = []StockFactorListFactorType{StockFactorListFactorTypeAlpha101, StockFactorListFactorTypeGrowth, StockFactorListFactorTypeLiquidity, StockFactorListFactorTypeMomentum, StockFactorListFactorTypeQuality, StockFactorListFactorTypeReversal, StockFactorListFactorTypeRisk, StockFactorListFactorTypeSize, StockFactorListFactorTypeValue}
	stockFactorListFields      = []string{
		StockFactorListFieldFactorName,
		StockFactorListFieldAssetType,
		StockFactorListFieldFactorType,
		StockFactorListFieldFactorDesc,
	}
)

// stockFactorListAPIName is the name of the factor_list API, it also keys the
// rate limit declared by the API in apiRateLimits.
const stockFactorListAPIName = "factor_list"

// StockFactorListAssetType is the type of the securities a factor applies to.
type StockFactorListAssetType string

// Values accepted by StockFactorListAssetType.
const (
	// StockFactorListAssetTypeStock is a stock.
	StockFactorListAssetTypeStock StockFactorListAssetType = "STK"
	// StockFactorListAssetTypeIndex is an index.
	StockFactorListAssetTypeIndex StockFactorListAssetType = "IDX"
	// StockFactorListAssetTypeETF is an ETF.
	StockFactorListAssetTypeETF StockFactorListAssetType = "ETF"
	// StockFactorListAssetTypeConvertibleBond is a convertible bond.
	StockFactorListAssetTypeConvertibleBond StockFactorListAssetType = "CB"
)

// StockFactorListFactorType is the category of a factor.
type StockFactorListFactorType string

// Values accepted by StockFactorListFactorType.
const (
	// StockFactorListFactorTypeAlpha101 is a WorldQuant Alpha101 factor.
	StockFactorListFactorTypeAlpha101 StockFactorListFactorType = "Alpha101"
	// StockFactorListFactorTypeGrowth is a growth factor.
	StockFactorListFactorTypeGrowth StockFactorListFactorType = "Growth"
	// StockFactorListFactorTypeLiquidity is a liquidity factor.
	StockFactorListFactorTypeLiquidity StockFactorListFactorType = "Liquidity"
	// StockFactorListFactorTypeMomentum is a momentum factor.
	StockFactorListFactorTypeMomentum StockFactorListFactorType = "Momentum"
	// StockFactorListFactorTypeQuality is a quality factor.
	StockFactorListFactorTypeQuality StockFactorListFactorType = "Quality"
	// StockFactorListFactorTypeReversal is a reversal factor.
	StockFactorListFactorTypeReversal StockFactorListFactorType = "Reversal"
	// StockFactorListFactorTypeRisk is a risk factor.
	StockFactorListFactorTypeRisk StockFactorListFactorType = "Risk"
	// StockFactorListFactorTypeSize is a size factor.
	StockFactorListFactorTypeSize StockFactorListFactorType = "Size"
	// StockFactorListFactorTypeValue is a value factor.
	StockFactorListFactorTypeValue StockFactorListFactorType = "Value"
)

// StockFactorListParams holds the input parameters of the factor_list API.
// Every parameter is optional.
type StockFactorListParams struct {
	// FactorName is the name of the factor.
	FactorName string `json:"factor_name,omitempty"`
	// AssetType selects the type of the securities.
	AssetType StockFactorListAssetType `json:"asset_type,omitempty"`
	// FactorType selects the category of the factors.
	FactorType StockFactorListFactorType `json:"factor_type,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *StockFactorListParams) validate() error {
	if p.AssetType != "" && !slices.Contains(stockFactorListAssetTypes, p.AssetType) {
		return fmt.Errorf("factor_list: invalid asset_type %q", p.AssetType)
	}
	if p.FactorType != "" && !slices.Contains(stockFactorListFactorTypes, p.FactorType) {
		return fmt.Errorf("factor_list: invalid factor_type %q", p.FactorType)
	}
	for _, field := range p.Fields {
		if !slices.Contains(stockFactorListFields, field) {
			return fmt.Errorf("factor_list: unknown field %q", field)
		}
	}

	return nil
}

// StockFactorListItem is one row of the factor_list response.
type StockFactorListItem struct {
	FactorName string `json:"factor_name"`
	AssetType  string `json:"asset_type"`
	FactorType string `json:"factor_type"`
	FactorDesc string `json:"factor_desc"`
}

// StockFactorListList is a list of factor_list rows.
type StockFactorListList []*StockFactorListItem

// FactorList returns the factors of the Tushare factor library, including
// their category and their calculation.
//
// API: factor_list, see https://tushare.pro/document/2?doc_id=486.
// The API requires a separately granted permission and documents no row
// limit. It documents no limit and offset, so the request is not paginated.
// It documents no frequency limit, so it falls back to the base rate limit of
// the client.
//
// The API currently provides the factors of the stocks only.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *StockAPI) FactorList(ctx context.Context, params *StockFactorListParams, opts ...*RequestOption) (StockFactorListList, error) {
	if params == nil {
		params = &StockFactorListParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: stockFactorListAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(StockFactorListList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
