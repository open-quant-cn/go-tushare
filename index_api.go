package tushare

// IndexAPI groups the index APIs of Tushare, every index API is a method of
// it.
type IndexAPI struct {
	c *Client
}

// NewIndexAPI creates an IndexAPI that sends its requests with the given
// client.
func NewIndexAPI(client *Client) IndexAPI {
	return IndexAPI{
		c: client,
	}
}
