package tushare

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Fields of the cb_factor_pro response.
const (
	ConvertibleBondDailyTechnicalFactorsFieldTSCode       = "ts_code"
	ConvertibleBondDailyTechnicalFactorsFieldTradeDate    = "trade_date"
	ConvertibleBondDailyTechnicalFactorsFieldOpen         = "open"
	ConvertibleBondDailyTechnicalFactorsFieldHigh         = "high"
	ConvertibleBondDailyTechnicalFactorsFieldLow          = "low"
	ConvertibleBondDailyTechnicalFactorsFieldClose        = "close"
	ConvertibleBondDailyTechnicalFactorsFieldPreClose     = "pre_close"
	ConvertibleBondDailyTechnicalFactorsFieldChange       = "change"
	ConvertibleBondDailyTechnicalFactorsFieldPctChange    = "pct_change"
	ConvertibleBondDailyTechnicalFactorsFieldVol          = "vol"
	ConvertibleBondDailyTechnicalFactorsFieldAmount       = "amount"
	ConvertibleBondDailyTechnicalFactorsFieldAsiBfq       = "asi_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldAsitBfq      = "asit_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldAtrBfq       = "atr_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldBbiBfq       = "bbi_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldBias1Bfq     = "bias1_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldBias2Bfq     = "bias2_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldBias3Bfq     = "bias3_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldBollLowerBfq = "boll_lower_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldBollMidBfq   = "boll_mid_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldBollUpperBfq = "boll_upper_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldBrarArBfq    = "brar_ar_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldBrarBrBfq    = "brar_br_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldCciBfq       = "cci_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldCrBfq        = "cr_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldDfmaDifBfq   = "dfma_dif_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldDfmaDifmaBfq = "dfma_difma_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldDmiAdxBfq    = "dmi_adx_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldDmiAdxrBfq   = "dmi_adxr_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldDmiMdiBfq    = "dmi_mdi_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldDmiPdiBfq    = "dmi_pdi_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldDowndays     = "downdays"
	ConvertibleBondDailyTechnicalFactorsFieldUpdays       = "updays"
	ConvertibleBondDailyTechnicalFactorsFieldDpoBfq       = "dpo_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldMadpoBfq     = "madpo_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldEmaBfq10     = "ema_bfq_10"
	ConvertibleBondDailyTechnicalFactorsFieldEmaBfq20     = "ema_bfq_20"
	ConvertibleBondDailyTechnicalFactorsFieldEmaBfq250    = "ema_bfq_250"
	ConvertibleBondDailyTechnicalFactorsFieldEmaBfq30     = "ema_bfq_30"
	ConvertibleBondDailyTechnicalFactorsFieldEmaBfq5      = "ema_bfq_5"
	ConvertibleBondDailyTechnicalFactorsFieldEmaBfq60     = "ema_bfq_60"
	ConvertibleBondDailyTechnicalFactorsFieldEmaBfq90     = "ema_bfq_90"
	ConvertibleBondDailyTechnicalFactorsFieldEmvBfq       = "emv_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldMaemvBfq     = "maemv_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldExpma12Bfq   = "expma_12_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldExpma50Bfq   = "expma_50_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldKdjBfq       = "kdj_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldKdjDBfq      = "kdj_d_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldKdjKBfq      = "kdj_k_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldKtnDownBfq   = "ktn_down_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldKtnMidBfq    = "ktn_mid_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldKtnUpperBfq  = "ktn_upper_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldLowdays      = "lowdays"
	ConvertibleBondDailyTechnicalFactorsFieldTopdays      = "topdays"
	ConvertibleBondDailyTechnicalFactorsFieldMaBfq10      = "ma_bfq_10"
	ConvertibleBondDailyTechnicalFactorsFieldMaBfq20      = "ma_bfq_20"
	ConvertibleBondDailyTechnicalFactorsFieldMaBfq250     = "ma_bfq_250"
	ConvertibleBondDailyTechnicalFactorsFieldMaBfq30      = "ma_bfq_30"
	ConvertibleBondDailyTechnicalFactorsFieldMaBfq5       = "ma_bfq_5"
	ConvertibleBondDailyTechnicalFactorsFieldMaBfq60      = "ma_bfq_60"
	ConvertibleBondDailyTechnicalFactorsFieldMaBfq90      = "ma_bfq_90"
	ConvertibleBondDailyTechnicalFactorsFieldMacdBfq      = "macd_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldMacdDeaBfq   = "macd_dea_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldMacdDifBfq   = "macd_dif_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldMassBfq      = "mass_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldMaMassBfq    = "ma_mass_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldMfiBfq       = "mfi_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldMtmBfq       = "mtm_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldMtmmaBfq     = "mtmma_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldObvBfq       = "obv_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldPsyBfq       = "psy_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldPsymaBfq     = "psyma_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldRocBfq       = "roc_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldMarocBfq     = "maroc_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldRsiBfq12     = "rsi_bfq_12"
	ConvertibleBondDailyTechnicalFactorsFieldRsiBfq24     = "rsi_bfq_24"
	ConvertibleBondDailyTechnicalFactorsFieldRsiBfq6      = "rsi_bfq_6"
	ConvertibleBondDailyTechnicalFactorsFieldTaqDownBfq   = "taq_down_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldTaqMidBfq    = "taq_mid_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldTaqUpBfq     = "taq_up_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldTrixBfq      = "trix_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldTrmaBfq      = "trma_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldVrBfq        = "vr_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldWrBfq        = "wr_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldWr1Bfq       = "wr1_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldXsiiTd1Bfq   = "xsii_td1_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldXsiiTd2Bfq   = "xsii_td2_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldXsiiTd3Bfq   = "xsii_td3_bfq"
	ConvertibleBondDailyTechnicalFactorsFieldXsiiTd4Bfq   = "xsii_td4_bfq"
)

// Values accepted by the cb_factor_pro API.
var convertibleBondDailyTechnicalFactorsFields = []string{
	ConvertibleBondDailyTechnicalFactorsFieldTSCode,
	ConvertibleBondDailyTechnicalFactorsFieldTradeDate,
	ConvertibleBondDailyTechnicalFactorsFieldOpen,
	ConvertibleBondDailyTechnicalFactorsFieldHigh,
	ConvertibleBondDailyTechnicalFactorsFieldLow,
	ConvertibleBondDailyTechnicalFactorsFieldClose,
	ConvertibleBondDailyTechnicalFactorsFieldPreClose,
	ConvertibleBondDailyTechnicalFactorsFieldChange,
	ConvertibleBondDailyTechnicalFactorsFieldPctChange,
	ConvertibleBondDailyTechnicalFactorsFieldVol,
	ConvertibleBondDailyTechnicalFactorsFieldAmount,
	ConvertibleBondDailyTechnicalFactorsFieldAsiBfq,
	ConvertibleBondDailyTechnicalFactorsFieldAsitBfq,
	ConvertibleBondDailyTechnicalFactorsFieldAtrBfq,
	ConvertibleBondDailyTechnicalFactorsFieldBbiBfq,
	ConvertibleBondDailyTechnicalFactorsFieldBias1Bfq,
	ConvertibleBondDailyTechnicalFactorsFieldBias2Bfq,
	ConvertibleBondDailyTechnicalFactorsFieldBias3Bfq,
	ConvertibleBondDailyTechnicalFactorsFieldBollLowerBfq,
	ConvertibleBondDailyTechnicalFactorsFieldBollMidBfq,
	ConvertibleBondDailyTechnicalFactorsFieldBollUpperBfq,
	ConvertibleBondDailyTechnicalFactorsFieldBrarArBfq,
	ConvertibleBondDailyTechnicalFactorsFieldBrarBrBfq,
	ConvertibleBondDailyTechnicalFactorsFieldCciBfq,
	ConvertibleBondDailyTechnicalFactorsFieldCrBfq,
	ConvertibleBondDailyTechnicalFactorsFieldDfmaDifBfq,
	ConvertibleBondDailyTechnicalFactorsFieldDfmaDifmaBfq,
	ConvertibleBondDailyTechnicalFactorsFieldDmiAdxBfq,
	ConvertibleBondDailyTechnicalFactorsFieldDmiAdxrBfq,
	ConvertibleBondDailyTechnicalFactorsFieldDmiMdiBfq,
	ConvertibleBondDailyTechnicalFactorsFieldDmiPdiBfq,
	ConvertibleBondDailyTechnicalFactorsFieldDowndays,
	ConvertibleBondDailyTechnicalFactorsFieldUpdays,
	ConvertibleBondDailyTechnicalFactorsFieldDpoBfq,
	ConvertibleBondDailyTechnicalFactorsFieldMadpoBfq,
	ConvertibleBondDailyTechnicalFactorsFieldEmaBfq10,
	ConvertibleBondDailyTechnicalFactorsFieldEmaBfq20,
	ConvertibleBondDailyTechnicalFactorsFieldEmaBfq250,
	ConvertibleBondDailyTechnicalFactorsFieldEmaBfq30,
	ConvertibleBondDailyTechnicalFactorsFieldEmaBfq5,
	ConvertibleBondDailyTechnicalFactorsFieldEmaBfq60,
	ConvertibleBondDailyTechnicalFactorsFieldEmaBfq90,
	ConvertibleBondDailyTechnicalFactorsFieldEmvBfq,
	ConvertibleBondDailyTechnicalFactorsFieldMaemvBfq,
	ConvertibleBondDailyTechnicalFactorsFieldExpma12Bfq,
	ConvertibleBondDailyTechnicalFactorsFieldExpma50Bfq,
	ConvertibleBondDailyTechnicalFactorsFieldKdjBfq,
	ConvertibleBondDailyTechnicalFactorsFieldKdjDBfq,
	ConvertibleBondDailyTechnicalFactorsFieldKdjKBfq,
	ConvertibleBondDailyTechnicalFactorsFieldKtnDownBfq,
	ConvertibleBondDailyTechnicalFactorsFieldKtnMidBfq,
	ConvertibleBondDailyTechnicalFactorsFieldKtnUpperBfq,
	ConvertibleBondDailyTechnicalFactorsFieldLowdays,
	ConvertibleBondDailyTechnicalFactorsFieldTopdays,
	ConvertibleBondDailyTechnicalFactorsFieldMaBfq10,
	ConvertibleBondDailyTechnicalFactorsFieldMaBfq20,
	ConvertibleBondDailyTechnicalFactorsFieldMaBfq250,
	ConvertibleBondDailyTechnicalFactorsFieldMaBfq30,
	ConvertibleBondDailyTechnicalFactorsFieldMaBfq5,
	ConvertibleBondDailyTechnicalFactorsFieldMaBfq60,
	ConvertibleBondDailyTechnicalFactorsFieldMaBfq90,
	ConvertibleBondDailyTechnicalFactorsFieldMacdBfq,
	ConvertibleBondDailyTechnicalFactorsFieldMacdDeaBfq,
	ConvertibleBondDailyTechnicalFactorsFieldMacdDifBfq,
	ConvertibleBondDailyTechnicalFactorsFieldMassBfq,
	ConvertibleBondDailyTechnicalFactorsFieldMaMassBfq,
	ConvertibleBondDailyTechnicalFactorsFieldMfiBfq,
	ConvertibleBondDailyTechnicalFactorsFieldMtmBfq,
	ConvertibleBondDailyTechnicalFactorsFieldMtmmaBfq,
	ConvertibleBondDailyTechnicalFactorsFieldObvBfq,
	ConvertibleBondDailyTechnicalFactorsFieldPsyBfq,
	ConvertibleBondDailyTechnicalFactorsFieldPsymaBfq,
	ConvertibleBondDailyTechnicalFactorsFieldRocBfq,
	ConvertibleBondDailyTechnicalFactorsFieldMarocBfq,
	ConvertibleBondDailyTechnicalFactorsFieldRsiBfq12,
	ConvertibleBondDailyTechnicalFactorsFieldRsiBfq24,
	ConvertibleBondDailyTechnicalFactorsFieldRsiBfq6,
	ConvertibleBondDailyTechnicalFactorsFieldTaqDownBfq,
	ConvertibleBondDailyTechnicalFactorsFieldTaqMidBfq,
	ConvertibleBondDailyTechnicalFactorsFieldTaqUpBfq,
	ConvertibleBondDailyTechnicalFactorsFieldTrixBfq,
	ConvertibleBondDailyTechnicalFactorsFieldTrmaBfq,
	ConvertibleBondDailyTechnicalFactorsFieldVrBfq,
	ConvertibleBondDailyTechnicalFactorsFieldWrBfq,
	ConvertibleBondDailyTechnicalFactorsFieldWr1Bfq,
	ConvertibleBondDailyTechnicalFactorsFieldXsiiTd1Bfq,
	ConvertibleBondDailyTechnicalFactorsFieldXsiiTd2Bfq,
	ConvertibleBondDailyTechnicalFactorsFieldXsiiTd3Bfq,
	ConvertibleBondDailyTechnicalFactorsFieldXsiiTd4Bfq,
}

// convertibleBondDailyTechnicalFactorsAPIName is the name of the cb_factor_pro API, it also keys the
// rate limit declared by the API in apiRateLimits.
const convertibleBondDailyTechnicalFactorsAPIName = "cb_factor_pro"

// ConvertibleBondDailyTechnicalFactorsParams holds the input parameters of the cb_factor_pro API.
// Every parameter is optional.
type ConvertibleBondDailyTechnicalFactorsParams struct {
	// TSCode is the TS code of a convertible bond, a single code or several codes separated by commas.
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
func (p *ConvertibleBondDailyTechnicalFactorsParams) validate() error {
	if p.TSCode != "" && !tsCodePattern.MatchString(p.TSCode) {
		return fmt.Errorf("cb_factor_pro: invalid ts_code %q", p.TSCode)
	}
	if err := validateDate(convertibleBondDailyTechnicalFactorsAPIName, "start_date", p.StartDate); err != nil {
		return err
	}
	if err := validateDate(convertibleBondDailyTechnicalFactorsAPIName, "end_date", p.EndDate); err != nil {
		return err
	}
	if err := validateDate(convertibleBondDailyTechnicalFactorsAPIName, "trade_date", p.TradeDate); err != nil {
		return err
	}
	for _, field := range p.Fields {
		if !slices.Contains(convertibleBondDailyTechnicalFactorsFields, field) {
			return fmt.Errorf("cb_factor_pro: unknown field %q", field)
		}
	}

	return nil
}

// ConvertibleBondDailyTechnicalFactorsItem is one row of the cb_factor_pro response.
type ConvertibleBondDailyTechnicalFactorsItem struct {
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

// ConvertibleBondDailyTechnicalFactorsList is a list of cb_factor_pro rows.
type ConvertibleBondDailyTechnicalFactorsList []*ConvertibleBondDailyTechnicalFactorsItem

// ConvertibleBondDailyTechnicalFactors returns the daily technical factors of
// the convertible bonds, the factors suffixed with _bfq are computed on the
// unadjusted quotes and the data covers the whole history.
//
// API: cb_factor_pro, see https://tushare.pro/document/2?doc_id=392.
// The API requires 8000 points and allows 500 requests per minute. It returns
// at most 10000 rows per request and documents no limit and offset, so the
// request is not paginated.
//
// The options of the request override the retry and rate limit configuration
// of the client.
func (s *BondAPI) ConvertibleBondDailyTechnicalFactors(ctx context.Context, params *ConvertibleBondDailyTechnicalFactorsParams, opts ...*RequestOption) (ConvertibleBondDailyTechnicalFactorsList, error) {
	if params == nil {
		params = &ConvertibleBondDailyTechnicalFactorsParams{}
	}
	if err := params.validate(); err != nil {
		return nil, err
	}

	res, err := s.c.query(ctx, Request{
		APIName: convertibleBondDailyTechnicalFactorsAPIName,
		Params:  params,
		Fields:  strings.Join(params.Fields, ","),
	}, opts...)
	if err != nil {
		return nil, err
	}

	items := make(ConvertibleBondDailyTechnicalFactorsList, 0)
	if err := res.Decode(&items); err != nil {
		return nil, err
	}

	return items, nil
}
