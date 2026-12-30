package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cn_pmi response.
const (
	CNPMIFieldMonth     = "month"
	CNPMIFieldPmi010000 = "pmi010000"
	CNPMIFieldPmi010100 = "pmi010100"
	CNPMIFieldPmi010200 = "pmi010200"
	CNPMIFieldPmi010300 = "pmi010300"
	CNPMIFieldPmi010400 = "pmi010400"
	CNPMIFieldPmi010401 = "pmi010401"
	CNPMIFieldPmi010402 = "pmi010402"
	CNPMIFieldPmi010403 = "pmi010403"
	CNPMIFieldPmi010500 = "pmi010500"
	CNPMIFieldPmi010501 = "pmi010501"
	CNPMIFieldPmi010502 = "pmi010502"
	CNPMIFieldPmi010503 = "pmi010503"
	CNPMIFieldPmi010600 = "pmi010600"
	CNPMIFieldPmi010601 = "pmi010601"
	CNPMIFieldPmi010602 = "pmi010602"
	CNPMIFieldPmi010603 = "pmi010603"
	CNPMIFieldPmi010700 = "pmi010700"
	CNPMIFieldPmi010701 = "pmi010701"
	CNPMIFieldPmi010702 = "pmi010702"
	CNPMIFieldPmi010703 = "pmi010703"
	CNPMIFieldPmi010800 = "pmi010800"
	CNPMIFieldPmi010801 = "pmi010801"
	CNPMIFieldPmi010802 = "pmi010802"
	CNPMIFieldPmi010803 = "pmi010803"
	CNPMIFieldPmi010900 = "pmi010900"
	CNPMIFieldPmi011000 = "pmi011000"
	CNPMIFieldPmi011100 = "pmi011100"
	CNPMIFieldPmi011200 = "pmi011200"
	CNPMIFieldPmi011300 = "pmi011300"
	CNPMIFieldPmi011400 = "pmi011400"
	CNPMIFieldPmi011500 = "pmi011500"
	CNPMIFieldPmi011600 = "pmi011600"
	CNPMIFieldPmi011700 = "pmi011700"
	CNPMIFieldPmi011800 = "pmi011800"
	CNPMIFieldPmi011900 = "pmi011900"
	CNPMIFieldPmi012000 = "pmi012000"
	CNPMIFieldPmi020100 = "pmi020100"
	CNPMIFieldPmi020101 = "pmi020101"
	CNPMIFieldPmi020102 = "pmi020102"
	CNPMIFieldPmi020200 = "pmi020200"
	CNPMIFieldPmi020201 = "pmi020201"
	CNPMIFieldPmi020202 = "pmi020202"
	CNPMIFieldPmi020300 = "pmi020300"
	CNPMIFieldPmi020301 = "pmi020301"
	CNPMIFieldPmi020302 = "pmi020302"
	CNPMIFieldPmi020400 = "pmi020400"
	CNPMIFieldPmi020401 = "pmi020401"
	CNPMIFieldPmi020402 = "pmi020402"
	CNPMIFieldPmi020500 = "pmi020500"
	CNPMIFieldPmi020501 = "pmi020501"
	CNPMIFieldPmi020502 = "pmi020502"
	CNPMIFieldPmi020600 = "pmi020600"
	CNPMIFieldPmi020601 = "pmi020601"
	CNPMIFieldPmi020602 = "pmi020602"
	CNPMIFieldPmi020700 = "pmi020700"
	CNPMIFieldPmi020800 = "pmi020800"
	CNPMIFieldPmi020900 = "pmi020900"
	CNPMIFieldPmi021000 = "pmi021000"
	CNPMIFieldPmi030000 = "pmi030000"
)

// Values accepted by the cn_pmi API.
var CnpmiFields = []string{
	CNPMIFieldMonth,
	CNPMIFieldPmi010000,
	CNPMIFieldPmi010100,
	CNPMIFieldPmi010200,
	CNPMIFieldPmi010300,
	CNPMIFieldPmi010400,
	CNPMIFieldPmi010401,
	CNPMIFieldPmi010402,
	CNPMIFieldPmi010403,
	CNPMIFieldPmi010500,
	CNPMIFieldPmi010501,
	CNPMIFieldPmi010502,
	CNPMIFieldPmi010503,
	CNPMIFieldPmi010600,
	CNPMIFieldPmi010601,
	CNPMIFieldPmi010602,
	CNPMIFieldPmi010603,
	CNPMIFieldPmi010700,
	CNPMIFieldPmi010701,
	CNPMIFieldPmi010702,
	CNPMIFieldPmi010703,
	CNPMIFieldPmi010800,
	CNPMIFieldPmi010801,
	CNPMIFieldPmi010802,
	CNPMIFieldPmi010803,
	CNPMIFieldPmi010900,
	CNPMIFieldPmi011000,
	CNPMIFieldPmi011100,
	CNPMIFieldPmi011200,
	CNPMIFieldPmi011300,
	CNPMIFieldPmi011400,
	CNPMIFieldPmi011500,
	CNPMIFieldPmi011600,
	CNPMIFieldPmi011700,
	CNPMIFieldPmi011800,
	CNPMIFieldPmi011900,
	CNPMIFieldPmi012000,
	CNPMIFieldPmi020100,
	CNPMIFieldPmi020101,
	CNPMIFieldPmi020102,
	CNPMIFieldPmi020200,
	CNPMIFieldPmi020201,
	CNPMIFieldPmi020202,
	CNPMIFieldPmi020300,
	CNPMIFieldPmi020301,
	CNPMIFieldPmi020302,
	CNPMIFieldPmi020400,
	CNPMIFieldPmi020401,
	CNPMIFieldPmi020402,
	CNPMIFieldPmi020500,
	CNPMIFieldPmi020501,
	CNPMIFieldPmi020502,
	CNPMIFieldPmi020600,
	CNPMIFieldPmi020601,
	CNPMIFieldPmi020602,
	CNPMIFieldPmi020700,
	CNPMIFieldPmi020800,
	CNPMIFieldPmi020900,
	CNPMIFieldPmi021000,
	CNPMIFieldPmi030000,
}

// CnpmiAPIName is the name of the cn_pmi API, it also keys the
// rate limit declared by the API in apiRateLimits.
const CnpmiAPIName = "cn_pmi"

// CNPMIParams holds the input parameters of the cn_pmi API.
// Every parameter is optional.
type CNPMIParams struct {
	// Month is the month of the data, formatted as YYYYMM, several months separated by commas are accepted.
	Month string `json:"m,omitempty"`
	// StartMonth is the first month of the range, formatted as YYYYMM.
	StartMonth string `json:"start_m,omitempty"`
	// EndMonth is the last month of the range, formatted as YYYYMM.
	EndMonth string `json:"end_m,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *CNPMIParams) validate() error {
	for _, field := range p.Fields {
		if !slices.Contains(CnpmiFields, field) {
			return fmt.Errorf("cn_pmi: unknown field %q", field)
		}
	}

	return nil
}

// CNPMIItem is one row of the cn_pmi response.
type CNPMIItem struct {
	Month     string  `json:"month"`
	Pmi010000 float64 `json:"pmi010000"`
	Pmi010100 float64 `json:"pmi010100"`
	Pmi010200 float64 `json:"pmi010200"`
	Pmi010300 float64 `json:"pmi010300"`
	Pmi010400 float64 `json:"pmi010400"`
	Pmi010401 float64 `json:"pmi010401"`
	Pmi010402 float64 `json:"pmi010402"`
	Pmi010403 float64 `json:"pmi010403"`
	Pmi010500 float64 `json:"pmi010500"`
	Pmi010501 float64 `json:"pmi010501"`
	Pmi010502 float64 `json:"pmi010502"`
	Pmi010503 float64 `json:"pmi010503"`
	Pmi010600 float64 `json:"pmi010600"`
	Pmi010601 float64 `json:"pmi010601"`
	Pmi010602 float64 `json:"pmi010602"`
	Pmi010603 float64 `json:"pmi010603"`
	Pmi010700 float64 `json:"pmi010700"`
	Pmi010701 float64 `json:"pmi010701"`
	Pmi010702 float64 `json:"pmi010702"`
	Pmi010703 float64 `json:"pmi010703"`
	Pmi010800 float64 `json:"pmi010800"`
	Pmi010801 float64 `json:"pmi010801"`
	Pmi010802 float64 `json:"pmi010802"`
	Pmi010803 float64 `json:"pmi010803"`
	Pmi010900 float64 `json:"pmi010900"`
	Pmi011000 float64 `json:"pmi011000"`
	Pmi011100 float64 `json:"pmi011100"`
	Pmi011200 float64 `json:"pmi011200"`
	Pmi011300 float64 `json:"pmi011300"`
	Pmi011400 float64 `json:"pmi011400"`
	Pmi011500 float64 `json:"pmi011500"`
	Pmi011600 float64 `json:"pmi011600"`
	Pmi011700 float64 `json:"pmi011700"`
	Pmi011800 float64 `json:"pmi011800"`
	Pmi011900 float64 `json:"pmi011900"`
	Pmi012000 float64 `json:"pmi012000"`
	Pmi020100 float64 `json:"pmi020100"`
	Pmi020101 float64 `json:"pmi020101"`
	Pmi020102 float64 `json:"pmi020102"`
	Pmi020200 float64 `json:"pmi020200"`
	Pmi020201 float64 `json:"pmi020201"`
	Pmi020202 float64 `json:"pmi020202"`
	Pmi020300 float64 `json:"pmi020300"`
	Pmi020301 float64 `json:"pmi020301"`
	Pmi020302 float64 `json:"pmi020302"`
	Pmi020400 float64 `json:"pmi020400"`
	Pmi020401 float64 `json:"pmi020401"`
	Pmi020402 float64 `json:"pmi020402"`
	Pmi020500 float64 `json:"pmi020500"`
	Pmi020501 float64 `json:"pmi020501"`
	Pmi020502 float64 `json:"pmi020502"`
	Pmi020600 float64 `json:"pmi020600"`
	Pmi020601 float64 `json:"pmi020601"`
	Pmi020602 float64 `json:"pmi020602"`
	Pmi020700 float64 `json:"pmi020700"`
	Pmi020800 float64 `json:"pmi020800"`
	Pmi020900 float64 `json:"pmi020900"`
	Pmi021000 float64 `json:"pmi021000"`
	Pmi030000 float64 `json:"pmi030000"`
}

// CNPMIList is a list of cn_pmi rows.
type CNPMIList []*CNPMIItem

// CNPMI returns the purchasing managers index of China, the manufacturing, the
// non manufacturing and the composite indexes are returned.
//
// API: cn_pmi, see https://tushare.pro/document/2?doc_id=325.
// The API requires 5000 points and returns at most 2000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *MacroAPI) CNPMI(ctx context.Context, params *CNPMIParams, opts ...*RequestOption) (CNPMIList, error) {
	if params == nil {
		params = &CNPMIParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: CnpmiAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(CNPMIList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
