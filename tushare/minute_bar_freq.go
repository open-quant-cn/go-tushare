package tushare

// MinuteBarFreq is the frequency of the bars returned by the historical
// minute bar APIs.
type MinuteBarFreq string

// Values accepted by MinuteBarFreq.
const (
	// MinuteBarFreq1Min is a one minute bar.
	MinuteBarFreq1Min MinuteBarFreq = "1min"
	// MinuteBarFreq5Min is a five minute bar.
	MinuteBarFreq5Min MinuteBarFreq = "5min"
	// MinuteBarFreq15Min is a fifteen minute bar.
	MinuteBarFreq15Min MinuteBarFreq = "15min"
	// MinuteBarFreq30Min is a thirty minute bar.
	MinuteBarFreq30Min MinuteBarFreq = "30min"
	// MinuteBarFreq60Min is a sixty minute bar.
	MinuteBarFreq60Min MinuteBarFreq = "60min"
)

// MinuteBarFreqs are the frequencies accepted by the historical minute bar APIs.
var MinuteBarFreqs = []MinuteBarFreq{
	MinuteBarFreq1Min,
	MinuteBarFreq5Min,
	MinuteBarFreq15Min,
	MinuteBarFreq30Min,
	MinuteBarFreq60Min,
}

// RealtimeMinuteBarFreq is the frequency of the bars returned by the realtime
// minute bar APIs.
type RealtimeMinuteBarFreq string

// Values accepted by RealtimeMinuteBarFreq.
const (
	// RealtimeMinuteBarFreq1Min is a one minute bar.
	RealtimeMinuteBarFreq1Min RealtimeMinuteBarFreq = "1MIN"
	// RealtimeMinuteBarFreq5Min is a five minute bar.
	RealtimeMinuteBarFreq5Min RealtimeMinuteBarFreq = "5MIN"
	// RealtimeMinuteBarFreq15Min is a fifteen minute bar.
	RealtimeMinuteBarFreq15Min RealtimeMinuteBarFreq = "15MIN"
	// RealtimeMinuteBarFreq30Min is a thirty minute bar.
	RealtimeMinuteBarFreq30Min RealtimeMinuteBarFreq = "30MIN"
	// RealtimeMinuteBarFreq60Min is a sixty minute bar.
	RealtimeMinuteBarFreq60Min RealtimeMinuteBarFreq = "60MIN"
)

// RealtimeMinuteBarFreqs are the frequencies accepted by the realtime minute bar APIs.
var RealtimeMinuteBarFreqs = []RealtimeMinuteBarFreq{
	RealtimeMinuteBarFreq1Min,
	RealtimeMinuteBarFreq5Min,
	RealtimeMinuteBarFreq15Min,
	RealtimeMinuteBarFreq30Min,
	RealtimeMinuteBarFreq60Min,
}
