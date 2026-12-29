package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the idx_factor_pro response.
const (
	IndexDailyTechnicalFactorsFieldTSCode       = "ts_code"
	IndexDailyTechnicalFactorsFieldTradeDate    = "trade_date"
	IndexDailyTechnicalFactorsFieldOpen         = "open"
	IndexDailyTechnicalFactorsFieldHigh         = "high"
	IndexDailyTechnicalFactorsFieldLow          = "low"
	IndexDailyTechnicalFactorsFieldClose        = "close"
	IndexDailyTechnicalFactorsFieldPreClose     = "pre_close"
	IndexDailyTechnicalFactorsFieldChange       = "change"
	IndexDailyTechnicalFactorsFieldPctChange    = "pct_change"
	IndexDailyTechnicalFactorsFieldVol          = "vol"
	IndexDailyTechnicalFactorsFieldAmount       = "amount"
	IndexDailyTechnicalFactorsFieldAsiBfq       = "asi_bfq"
	IndexDailyTechnicalFactorsFieldAsitBfq      = "asit_bfq"
	IndexDailyTechnicalFactorsFieldAtrBfq       = "atr_bfq"
	IndexDailyTechnicalFactorsFieldBbiBfq       = "bbi_bfq"
	IndexDailyTechnicalFactorsFieldBias1Bfq     = "bias1_bfq"
	IndexDailyTechnicalFactorsFieldBias2Bfq     = "bias2_bfq"
	IndexDailyTechnicalFactorsFieldBias3Bfq     = "bias3_bfq"
	IndexDailyTechnicalFactorsFieldBollLowerBfq = "boll_lower_bfq"
	IndexDailyTechnicalFactorsFieldBollMidBfq   = "boll_mid_bfq"
	IndexDailyTechnicalFactorsFieldBollUpperBfq = "boll_upper_bfq"
	IndexDailyTechnicalFactorsFieldBrarArBfq    = "brar_ar_bfq"
	IndexDailyTechnicalFactorsFieldBrarBrBfq    = "brar_br_bfq"
	IndexDailyTechnicalFactorsFieldCciBfq       = "cci_bfq"
	IndexDailyTechnicalFactorsFieldCrBfq        = "cr_bfq"
	IndexDailyTechnicalFactorsFieldDfmaDifBfq   = "dfma_dif_bfq"
	IndexDailyTechnicalFactorsFieldDfmaDifmaBfq = "dfma_difma_bfq"
	IndexDailyTechnicalFactorsFieldDmiAdxBfq    = "dmi_adx_bfq"
	IndexDailyTechnicalFactorsFieldDmiAdxrBfq   = "dmi_adxr_bfq"
	IndexDailyTechnicalFactorsFieldDmiMdiBfq    = "dmi_mdi_bfq"
	IndexDailyTechnicalFactorsFieldDmiPdiBfq    = "dmi_pdi_bfq"
	IndexDailyTechnicalFactorsFieldDowndays     = "downdays"
	IndexDailyTechnicalFactorsFieldUpdays       = "updays"
	IndexDailyTechnicalFactorsFieldDpoBfq       = "dpo_bfq"
	IndexDailyTechnicalFactorsFieldMadpoBfq     = "madpo_bfq"
	IndexDailyTechnicalFactorsFieldEmaBfq10     = "ema_bfq_10"
	IndexDailyTechnicalFactorsFieldEmaBfq20     = "ema_bfq_20"
	IndexDailyTechnicalFactorsFieldEmaBfq250    = "ema_bfq_250"
	IndexDailyTechnicalFactorsFieldEmaBfq30     = "ema_bfq_30"
	IndexDailyTechnicalFactorsFieldEmaBfq5      = "ema_bfq_5"
	IndexDailyTechnicalFactorsFieldEmaBfq60     = "ema_bfq_60"
	IndexDailyTechnicalFactorsFieldEmaBfq90     = "ema_bfq_90"
	IndexDailyTechnicalFactorsFieldEmvBfq       = "emv_bfq"
	IndexDailyTechnicalFactorsFieldMaemvBfq     = "maemv_bfq"
	IndexDailyTechnicalFactorsFieldExpma12Bfq   = "expma_12_bfq"
	IndexDailyTechnicalFactorsFieldExpma50Bfq   = "expma_50_bfq"
	IndexDailyTechnicalFactorsFieldKdjBfq       = "kdj_bfq"
	IndexDailyTechnicalFactorsFieldKdjDBfq      = "kdj_d_bfq"
	IndexDailyTechnicalFactorsFieldKdjKBfq      = "kdj_k_bfq"
	IndexDailyTechnicalFactorsFieldKtnDownBfq   = "ktn_down_bfq"
	IndexDailyTechnicalFactorsFieldKtnMidBfq    = "ktn_mid_bfq"
	IndexDailyTechnicalFactorsFieldKtnUpperBfq  = "ktn_upper_bfq"
	IndexDailyTechnicalFactorsFieldLowdays      = "lowdays"
	IndexDailyTechnicalFactorsFieldTopdays      = "topdays"
	IndexDailyTechnicalFactorsFieldMaBfq10      = "ma_bfq_10"
	IndexDailyTechnicalFactorsFieldMaBfq20      = "ma_bfq_20"
	IndexDailyTechnicalFactorsFieldMaBfq250     = "ma_bfq_250"
	IndexDailyTechnicalFactorsFieldMaBfq30      = "ma_bfq_30"
	IndexDailyTechnicalFactorsFieldMaBfq5       = "ma_bfq_5"
	IndexDailyTechnicalFactorsFieldMaBfq60      = "ma_bfq_60"
	IndexDailyTechnicalFactorsFieldMaBfq90      = "ma_bfq_90"
	IndexDailyTechnicalFactorsFieldMacdBfq      = "macd_bfq"
	IndexDailyTechnicalFactorsFieldMacdDeaBfq   = "macd_dea_bfq"
	IndexDailyTechnicalFactorsFieldMacdDifBfq   = "macd_dif_bfq"
	IndexDailyTechnicalFactorsFieldMassBfq      = "mass_bfq"
	IndexDailyTechnicalFactorsFieldMaMassBfq    = "ma_mass_bfq"
	IndexDailyTechnicalFactorsFieldMfiBfq       = "mfi_bfq"
	IndexDailyTechnicalFactorsFieldMtmBfq       = "mtm_bfq"
	IndexDailyTechnicalFactorsFieldMtmmaBfq     = "mtmma_bfq"
	IndexDailyTechnicalFactorsFieldObvBfq       = "obv_bfq"
	IndexDailyTechnicalFactorsFieldPsyBfq       = "psy_bfq"
	IndexDailyTechnicalFactorsFieldPsymaBfq     = "psyma_bfq"
	IndexDailyTechnicalFactorsFieldRocBfq       = "roc_bfq"
	IndexDailyTechnicalFactorsFieldMarocBfq     = "maroc_bfq"
	IndexDailyTechnicalFactorsFieldRsiBfq12     = "rsi_bfq_12"
	IndexDailyTechnicalFactorsFieldRsiBfq24     = "rsi_bfq_24"
	IndexDailyTechnicalFactorsFieldRsiBfq6      = "rsi_bfq_6"
	IndexDailyTechnicalFactorsFieldTaqDownBfq   = "taq_down_bfq"
	IndexDailyTechnicalFactorsFieldTaqMidBfq    = "taq_mid_bfq"
	IndexDailyTechnicalFactorsFieldTaqUpBfq     = "taq_up_bfq"
	IndexDailyTechnicalFactorsFieldTrixBfq      = "trix_bfq"
	IndexDailyTechnicalFactorsFieldTrmaBfq      = "trma_bfq"
	IndexDailyTechnicalFactorsFieldVrBfq        = "vr_bfq"
	IndexDailyTechnicalFactorsFieldWrBfq        = "wr_bfq"
	IndexDailyTechnicalFactorsFieldWr1Bfq       = "wr1_bfq"
	IndexDailyTechnicalFactorsFieldXsiiTd1Bfq   = "xsii_td1_bfq"
	IndexDailyTechnicalFactorsFieldXsiiTd2Bfq   = "xsii_td2_bfq"
	IndexDailyTechnicalFactorsFieldXsiiTd3Bfq   = "xsii_td3_bfq"
	IndexDailyTechnicalFactorsFieldXsiiTd4Bfq   = "xsii_td4_bfq"
)

// Values accepted by the idx_factor_pro API.
var indexDailyTechnicalFactorsFields = []string{
	IndexDailyTechnicalFactorsFieldTSCode,
	IndexDailyTechnicalFactorsFieldTradeDate,
	IndexDailyTechnicalFactorsFieldOpen,
	IndexDailyTechnicalFactorsFieldHigh,
	IndexDailyTechnicalFactorsFieldLow,
	IndexDailyTechnicalFactorsFieldClose,
	IndexDailyTechnicalFactorsFieldPreClose,
	IndexDailyTechnicalFactorsFieldChange,
	IndexDailyTechnicalFactorsFieldPctChange,
	IndexDailyTechnicalFactorsFieldVol,
	IndexDailyTechnicalFactorsFieldAmount,
	IndexDailyTechnicalFactorsFieldAsiBfq,
	IndexDailyTechnicalFactorsFieldAsitBfq,
	IndexDailyTechnicalFactorsFieldAtrBfq,
	IndexDailyTechnicalFactorsFieldBbiBfq,
	IndexDailyTechnicalFactorsFieldBias1Bfq,
	IndexDailyTechnicalFactorsFieldBias2Bfq,
	IndexDailyTechnicalFactorsFieldBias3Bfq,
	IndexDailyTechnicalFactorsFieldBollLowerBfq,
	IndexDailyTechnicalFactorsFieldBollMidBfq,
	IndexDailyTechnicalFactorsFieldBollUpperBfq,
	IndexDailyTechnicalFactorsFieldBrarArBfq,
	IndexDailyTechnicalFactorsFieldBrarBrBfq,
	IndexDailyTechnicalFactorsFieldCciBfq,
	IndexDailyTechnicalFactorsFieldCrBfq,
	IndexDailyTechnicalFactorsFieldDfmaDifBfq,
	IndexDailyTechnicalFactorsFieldDfmaDifmaBfq,
	IndexDailyTechnicalFactorsFieldDmiAdxBfq,
	IndexDailyTechnicalFactorsFieldDmiAdxrBfq,
	IndexDailyTechnicalFactorsFieldDmiMdiBfq,
	IndexDailyTechnicalFactorsFieldDmiPdiBfq,
	IndexDailyTechnicalFactorsFieldDowndays,
	IndexDailyTechnicalFactorsFieldUpdays,
	IndexDailyTechnicalFactorsFieldDpoBfq,
	IndexDailyTechnicalFactorsFieldMadpoBfq,
	IndexDailyTechnicalFactorsFieldEmaBfq10,
	IndexDailyTechnicalFactorsFieldEmaBfq20,
	IndexDailyTechnicalFactorsFieldEmaBfq250,
	IndexDailyTechnicalFactorsFieldEmaBfq30,
	IndexDailyTechnicalFactorsFieldEmaBfq5,
	IndexDailyTechnicalFactorsFieldEmaBfq60,
	IndexDailyTechnicalFactorsFieldEmaBfq90,
	IndexDailyTechnicalFactorsFieldEmvBfq,
	IndexDailyTechnicalFactorsFieldMaemvBfq,
	IndexDailyTechnicalFactorsFieldExpma12Bfq,
	IndexDailyTechnicalFactorsFieldExpma50Bfq,
	IndexDailyTechnicalFactorsFieldKdjBfq,
	IndexDailyTechnicalFactorsFieldKdjDBfq,
	IndexDailyTechnicalFactorsFieldKdjKBfq,
	IndexDailyTechnicalFactorsFieldKtnDownBfq,
	IndexDailyTechnicalFactorsFieldKtnMidBfq,
	IndexDailyTechnicalFactorsFieldKtnUpperBfq,
	IndexDailyTechnicalFactorsFieldLowdays,
	IndexDailyTechnicalFactorsFieldTopdays,
	IndexDailyTechnicalFactorsFieldMaBfq10,
	IndexDailyTechnicalFactorsFieldMaBfq20,
	IndexDailyTechnicalFactorsFieldMaBfq250,
	IndexDailyTechnicalFactorsFieldMaBfq30,
	IndexDailyTechnicalFactorsFieldMaBfq5,
	IndexDailyTechnicalFactorsFieldMaBfq60,
	IndexDailyTechnicalFactorsFieldMaBfq90,
	IndexDailyTechnicalFactorsFieldMacdBfq,
	IndexDailyTechnicalFactorsFieldMacdDeaBfq,
	IndexDailyTechnicalFactorsFieldMacdDifBfq,
	IndexDailyTechnicalFactorsFieldMassBfq,
	IndexDailyTechnicalFactorsFieldMaMassBfq,
	IndexDailyTechnicalFactorsFieldMfiBfq,
	IndexDailyTechnicalFactorsFieldMtmBfq,
	IndexDailyTechnicalFactorsFieldMtmmaBfq,
	IndexDailyTechnicalFactorsFieldObvBfq,
	IndexDailyTechnicalFactorsFieldPsyBfq,
	IndexDailyTechnicalFactorsFieldPsymaBfq,
	IndexDailyTechnicalFactorsFieldRocBfq,
	IndexDailyTechnicalFactorsFieldMarocBfq,
	IndexDailyTechnicalFactorsFieldRsiBfq12,
	IndexDailyTechnicalFactorsFieldRsiBfq24,
	IndexDailyTechnicalFactorsFieldRsiBfq6,
	IndexDailyTechnicalFactorsFieldTaqDownBfq,
	IndexDailyTechnicalFactorsFieldTaqMidBfq,
	IndexDailyTechnicalFactorsFieldTaqUpBfq,
	IndexDailyTechnicalFactorsFieldTrixBfq,
	IndexDailyTechnicalFactorsFieldTrmaBfq,
	IndexDailyTechnicalFactorsFieldVrBfq,
	IndexDailyTechnicalFactorsFieldWrBfq,
	IndexDailyTechnicalFactorsFieldWr1Bfq,
	IndexDailyTechnicalFactorsFieldXsiiTd1Bfq,
	IndexDailyTechnicalFactorsFieldXsiiTd2Bfq,
	IndexDailyTechnicalFactorsFieldXsiiTd3Bfq,
	IndexDailyTechnicalFactorsFieldXsiiTd4Bfq,
}

// indexDailyTechnicalFactorsAPIName is the name of the idx_factor_pro API, it also keys the
// rate limit declared by the API in apiRateLimits.
const indexDailyTechnicalFactorsAPIName = "idx_factor_pro"

// IndexDailyTechnicalFactorsParams holds the input parameters of the idx_factor_pro API.
// Every parameter is optional.
type IndexDailyTechnicalFactorsParams struct {
	// TSCode is the TS index code of the main, the Shenwan and the CITIC indexes, the API does not document its format, so it is sent as is.
	TSCode string `json:"ts_code,omitempty"`
	// StartDate is the first trading day of the range, formatted as YYYYMMDD.
	StartDate string `json:"start_date,omitempty"`
	// EndDate is the last trading day of the range, formatted as YYYYMMDD.
	EndDate string `json:"end_date,omitempty"`
	// TradeDate is the trading day, formatted as YYYYMMDD.
	TradeDate string `json:"trade_date,omitempty"`
	// Fields limits the returned columns, all default columns are returned when empty.
	Fields []string `json:"-"`
}

// validate checks the parameters against the values accepted by the API.
func (p *IndexDailyTechnicalFactorsParams) validate() error {
	if err := validateDate(indexDailyTechnicalFactorsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(indexDailyTechnicalFactorsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if err := validateDate(indexDailyTechnicalFactorsAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(indexDailyTechnicalFactorsFields, field) {
			return fmt.Errorf("idx_factor_pro: unknown field %q", field)
		}
	}

	return nil
}

// IndexDailyTechnicalFactorsItem is one row of the idx_factor_pro response.
type IndexDailyTechnicalFactorsItem struct {
	TSCode       string  `json:"ts_code"`
	TradeDate    string  `json:"trade_date"`
	Open         float64 `json:"open"`
	High         float64 `json:"high"`
	Low          float64 `json:"low"`
	Close        float64 `json:"close"`
	PreClose     float64 `json:"pre_close"`
	Change       float64 `json:"change"`
	PctChange    float64 `json:"pct_change"`
	Vol          float64 `json:"vol"`
	Amount       float64 `json:"amount"`
	AsiBfq       float64 `json:"asi_bfq"`
	AsitBfq      float64 `json:"asit_bfq"`
	AtrBfq       float64 `json:"atr_bfq"`
	BbiBfq       float64 `json:"bbi_bfq"`
	Bias1Bfq     float64 `json:"bias1_bfq"`
	Bias2Bfq     float64 `json:"bias2_bfq"`
	Bias3Bfq     float64 `json:"bias3_bfq"`
	BollLowerBfq float64 `json:"boll_lower_bfq"`
	BollMidBfq   float64 `json:"boll_mid_bfq"`
	BollUpperBfq float64 `json:"boll_upper_bfq"`
	BrarArBfq    float64 `json:"brar_ar_bfq"`
	BrarBrBfq    float64 `json:"brar_br_bfq"`
	CciBfq       float64 `json:"cci_bfq"`
	CrBfq        float64 `json:"cr_bfq"`
	DfmaDifBfq   float64 `json:"dfma_dif_bfq"`
	DfmaDifmaBfq float64 `json:"dfma_difma_bfq"`
	DmiAdxBfq    float64 `json:"dmi_adx_bfq"`
	DmiAdxrBfq   float64 `json:"dmi_adxr_bfq"`
	DmiMdiBfq    float64 `json:"dmi_mdi_bfq"`
	DmiPdiBfq    float64 `json:"dmi_pdi_bfq"`
	Downdays     float64 `json:"downdays"`
	Updays       float64 `json:"updays"`
	DpoBfq       float64 `json:"dpo_bfq"`
	MadpoBfq     float64 `json:"madpo_bfq"`
	EmaBfq10     float64 `json:"ema_bfq_10"`
	EmaBfq20     float64 `json:"ema_bfq_20"`
	EmaBfq250    float64 `json:"ema_bfq_250"`
	EmaBfq30     float64 `json:"ema_bfq_30"`
	EmaBfq5      float64 `json:"ema_bfq_5"`
	EmaBfq60     float64 `json:"ema_bfq_60"`
	EmaBfq90     float64 `json:"ema_bfq_90"`
	EmvBfq       float64 `json:"emv_bfq"`
	MaemvBfq     float64 `json:"maemv_bfq"`
	Expma12Bfq   float64 `json:"expma_12_bfq"`
	Expma50Bfq   float64 `json:"expma_50_bfq"`
	KdjBfq       float64 `json:"kdj_bfq"`
	KdjDBfq      float64 `json:"kdj_d_bfq"`
	KdjKBfq      float64 `json:"kdj_k_bfq"`
	KtnDownBfq   float64 `json:"ktn_down_bfq"`
	KtnMidBfq    float64 `json:"ktn_mid_bfq"`
	KtnUpperBfq  float64 `json:"ktn_upper_bfq"`
	Lowdays      float64 `json:"lowdays"`
	Topdays      float64 `json:"topdays"`
	MaBfq10      float64 `json:"ma_bfq_10"`
	MaBfq20      float64 `json:"ma_bfq_20"`
	MaBfq250     float64 `json:"ma_bfq_250"`
	MaBfq30      float64 `json:"ma_bfq_30"`
	MaBfq5       float64 `json:"ma_bfq_5"`
	MaBfq60      float64 `json:"ma_bfq_60"`
	MaBfq90      float64 `json:"ma_bfq_90"`
	MacdBfq      float64 `json:"macd_bfq"`
	MacdDeaBfq   float64 `json:"macd_dea_bfq"`
	MacdDifBfq   float64 `json:"macd_dif_bfq"`
	MassBfq      float64 `json:"mass_bfq"`
	MaMassBfq    float64 `json:"ma_mass_bfq"`
	MfiBfq       float64 `json:"mfi_bfq"`
	MtmBfq       float64 `json:"mtm_bfq"`
	MtmmaBfq     float64 `json:"mtmma_bfq"`
	ObvBfq       float64 `json:"obv_bfq"`
	PsyBfq       float64 `json:"psy_bfq"`
	PsymaBfq     float64 `json:"psyma_bfq"`
	RocBfq       float64 `json:"roc_bfq"`
	MarocBfq     float64 `json:"maroc_bfq"`
	RsiBfq12     float64 `json:"rsi_bfq_12"`
	RsiBfq24     float64 `json:"rsi_bfq_24"`
	RsiBfq6      float64 `json:"rsi_bfq_6"`
	TaqDownBfq   float64 `json:"taq_down_bfq"`
	TaqMidBfq    float64 `json:"taq_mid_bfq"`
	TaqUpBfq     float64 `json:"taq_up_bfq"`
	TrixBfq      float64 `json:"trix_bfq"`
	TrmaBfq      float64 `json:"trma_bfq"`
	VrBfq        float64 `json:"vr_bfq"`
	WrBfq        float64 `json:"wr_bfq"`
	Wr1Bfq       float64 `json:"wr1_bfq"`
	XsiiTd1Bfq   float64 `json:"xsii_td1_bfq"`
	XsiiTd2Bfq   float64 `json:"xsii_td2_bfq"`
	XsiiTd3Bfq   float64 `json:"xsii_td3_bfq"`
	XsiiTd4Bfq   float64 `json:"xsii_td4_bfq"`
}

// IndexDailyTechnicalFactorsList is a list of idx_factor_pro rows.
type IndexDailyTechnicalFactorsList []*IndexDailyTechnicalFactorsItem

// DailyTechnicalFactors returns the daily technical factors of the indexes,
// the factors suffixed with _bfq are computed on the unadjusted quotes and
// the data covers the whole history.
//
// API: idx_factor_pro, see https://tushare.pro/document/2?doc_id=358.
// The API requires 5000 points, which allows 30 requests per minute, 8000
// points allow 500 requests per minute. It returns at most 8000 rows per
// request. It documents no limit and offset, so the request is not paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *IndexAPI) DailyTechnicalFactors(ctx context.Context, params *IndexDailyTechnicalFactorsParams, opts ...*RequestOption) (IndexDailyTechnicalFactorsList, error) {
	if params == nil {
		params = &IndexDailyTechnicalFactorsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: indexDailyTechnicalFactorsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(IndexDailyTechnicalFactorsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
