package tushare

// StockAPI groups the stock APIs of Tushare, every stock API is a method of
// it.
type StockAPI struct {
	c *Client
}

// NewStockAPI creates a StockAPI that sends its requests with the given
// client.
func NewStockAPI(client *Client) StockAPI {
	return StockAPI{
		c: client,
	}
}

// Exchange is the exchange code of a Tushare API. Every API accepts its own
// subset of the codes, the parameters of an API reject the codes it does not
// support.
type Exchange string

const (
	// ExchangeSSE is the Shanghai Stock Exchange.
	ExchangeSSE Exchange = "SSE"
	// ExchangeSZSE is the Shenzhen Stock Exchange.
	ExchangeSZSE Exchange = "SZSE"
	// ExchangeBSE is the Beijing Stock Exchange.
	ExchangeBSE Exchange = "BSE"
	// ExchangeCFFEX is the China Financial Futures Exchange.
	ExchangeCFFEX Exchange = "CFFEX"
	// ExchangeSHFE is the Shanghai Futures Exchange.
	ExchangeSHFE Exchange = "SHFE"
	// ExchangeCZCE is the Zhengzhou Commodity Exchange.
	ExchangeCZCE Exchange = "CZCE"
	// ExchangeDCE is the Dalian Commodity Exchange.
	ExchangeDCE Exchange = "DCE"
	// ExchangeINE is the Shanghai International Energy Exchange.
	ExchangeINE Exchange = "INE"
)
