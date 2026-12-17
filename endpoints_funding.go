// Code generated from internal/spec/endpoints.json; DO NOT EDIT.

package hyblock

import "context"

// Funding-rate endpoints.

// FundingRate retrieves Funding Rate.
//
// Endpoint: GET /fundingRate
// Documentation: https://docs.hyblockcapital.com/funding-rate
func (c *Client) FundingRate(ctx context.Context, params FundingRateParams) (*FundingRateResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out FundingRateResponse
	if err := c.getJSON(ctx, "/fundingRate", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
