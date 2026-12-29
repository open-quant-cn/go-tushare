package tushare

// MacroAPI groups the macroeconomic APIs of Tushare, every macroeconomic API
// is a method of it.
type MacroAPI struct {
	c *Client
}

// NewMacroAPI creates a MacroAPI that sends its requests with the given
// client.
func NewMacroAPI(client *Client) MacroAPI {
	return MacroAPI{
		c: client,
	}
}
