// Code generated from internal/spec/endpoints.json; DO NOT EDIT.

package hyblock

import "context"

// Catalog and system endpoints.

// Catalog retrieves Catalog.
//
// Endpoint: GET /catalog
// Documentation: https://docs.hyblockcapital.com/catalog
func (c *Client) Catalog(ctx context.Context, params CatalogParams) (*CatalogResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out CatalogResponse
	if err := c.getJSON(ctx, "/catalog", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DataAvailability retrieves Data Availability.
//
// Endpoint: GET /dataAvailability
// Documentation: https://docs.hyblockcapital.com/data-availability
func (c *Client) DataAvailability(ctx context.Context, params DataAvailabilityParams) (*DataAvailabilityResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out DataAvailabilityResponse
	if err := c.getJSON(ctx, "/dataAvailability", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EndpointInfo retrieves Endpoint info.
//
// Endpoint: GET /endpointInfo
// Documentation: https://docs.hyblockcapital.com/endpoint-info-47699977e0
func (c *Client) EndpointInfo(ctx context.Context, params EndpointInfoParams) (*EndpointInfoResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out EndpointInfoResponse
	if err := c.getJSON(ctx, "/endpointInfo", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Ping retrieves Health Check.
//
// Endpoint: GET /ping
// Documentation: https://docs.hyblockcapital.com/health-check
func (c *Client) Ping(ctx context.Context) (string, error) {
	return c.getText(ctx, "/ping", nil)
}
