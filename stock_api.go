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
