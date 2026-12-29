package tushare

// ForexAPI groups the foreign exchange APIs of Tushare, every foreign exchange
// API is a method of it.
type ForexAPI struct {
	c *Client
}

// NewForexAPI creates a ForexAPI that sends its requests with the given client.
func NewForexAPI(client *Client) ForexAPI {
	return ForexAPI{
		c: client,
	}
}
