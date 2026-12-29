package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the etf_index response.
const (
	FundETFBenchmarkIndexFieldTSCode       = "ts_code"
	FundETFBenchmarkIndexFieldIndxName     = "indx_name"
	FundETFBenchmarkIndexFieldIndxCsname   = "indx_csname"
	FundETFBenchmarkIndexFieldPubPartyName = "pub_party_name"
	FundETFBenchmarkIndexFieldPubDate      = "pub_date"
	FundETFBenchmarkIndexFieldBaseDate     = "base_date"
	FundETFBenchmarkIndexFieldBp           = "bp"
	FundETFBenchmarkIndexFieldAdjCircle    = "adj_circle"
)

// Values accepted by the etf_index API.
var fundETFBenchmarkIndexFields = []string{
	FundETFBenchmarkIndexFieldTSCode,
	FundETFBenchmarkIndexFieldIndxName,
	FundETFBenchmarkIndexFieldIndxCsname,
	FundETFBenchmarkIndexFieldPubPartyName,
	FundETFBenchmarkIndexFieldPubDate,
	FundETFBenchmarkIndexFieldBaseDate,
	FundETFBenchmarkIndexFieldBp,
	FundETFBenchmarkIndexFieldAdjCircle,
}

// fundETFBenchmarkIndexAPIName is the name of the etf_index API, it also keys the
// rate limit declared by the API in apiRateLimits.
const fundETFBenchmarkIndexAPIName = "etf_index"

// FundETFBenchmarkIndexParams holds the input parameters of the etf_index API.
// Every parameter is optional.
type FundETFBenchmarkIndexParams struct {
	// TSCode is the code of the index, the API documents the xxxxxx.SH and xxxxxx.CSI formats, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// PubDate is the publication day of the index, formatted as YYYYMMDD.
	PubDate string `json:"pub_date,omitempty"`
	// BaseDate is the base day of the index, formatted as YYYYMMDD.
	BaseDate string `json:"base_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *FundETFBenchmarkIndexParams) validate() error {
	if err := validateDate(fundETFBenchmarkIndexAPIName, "pub_date", p.PubDate); err != nil {
		return err
	}
	if err := validateDate(fundETFBenchmarkIndexAPIName, "base_date", p.BaseDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(fundETFBenchmarkIndexFields, field) {
			return fmt.Errorf("etf_index: unknown field %q", field)
		}
	}

	return nil
}

// FundETFBenchmarkIndexItem is one row of the etf_index response.
type FundETFBenchmarkIndexItem struct {
	TSCode       string  `json:"ts_code"`
	IndxName     string  `json:"indx_name"`
	IndxCsname   string  `json:"indx_csname"`
	PubPartyName string  `json:"pub_party_name"`
	PubDate      string  `json:"pub_date"`
	BaseDate     string  `json:"base_date"`
	Bp           float64 `json:"bp"`
	AdjCircle    string  `json:"adj_circle"`
}

// FundETFBenchmarkIndexList is a list of etf_index rows.
type FundETFBenchmarkIndexList []*FundETFBenchmarkIndexItem

// ETFBenchmarkIndex returns the benchmark indexes tracked by the ETFs.
//
// API: etf_index, see https://tushare.pro/document/2?doc_id=386.
// The API requires 8000 points and returns at most 5000 rows per request. It
// documents no limit and offset, so the request is not paginated, and no
// frequency limit, so it falls back to the base rate limit of the client.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *FundAPI) ETFBenchmarkIndex(ctx context.Context, params *FundETFBenchmarkIndexParams, opts ...*RequestOption) (FundETFBenchmarkIndexList, error) {
	if params == nil {
		params = &FundETFBenchmarkIndexParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: fundETFBenchmarkIndexAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(FundETFBenchmarkIndexList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
