package tushare

// APIClient groups the Tushare APIs by domain.
type APIClient struct {
	// Stock holds the stock APIs.
	Stock StockAPI
	// Fund holds the fund APIs.
	Fund FundAPI
	// Index holds the index APIs.
	Index IndexAPI
	// Bond holds the bond APIs.
	Bond BondAPI
	// Macro holds the macroeconomic APIs.
	Macro MacroAPI
	// Forex holds the foreign exchange APIs.
	Forex ForexAPI

	client *Client
}

// New creates an APIClient with the provided configuration and options.
func New(config ClientConfig, opts ...ClientOption) (*APIClient, error) {
	client, err := NewClient(config, opts...)
	if err != nil {
		return nil, err
	}

	return &APIClient{
		Stock:  NewStockAPI(client),
		Fund:   NewFundAPI(client),
		Index:  NewIndexAPI(client),
		Bond:   NewBondAPI(client),
		Macro:  NewMacroAPI(client),
		Forex:  NewForexAPI(client),
		client: client,
	}, nil
}

// Close closes the HTTP client shared by every API of the APIClient. It is
// safe to call it more than once.
func (a *APIClient) Close() error {
	return a.client.Transport.Close()
}
