package tushare

// BondAPI groups the bond APIs of Tushare, every bond API is a method of it.
type BondAPI struct {
	c *Client
}

// NewBondAPI creates a BondAPI that sends its requests with the given client.
func NewBondAPI(client *Client) BondAPI {
	return BondAPI{
		c: client,
	}
}
