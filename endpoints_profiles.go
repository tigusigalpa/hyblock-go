// Code generated from internal/spec/endpoints.json; DO NOT EDIT.

package hyblock

import "context"

// Profile-tool and position-heatmap endpoints.

// NetPositionsHeatmapData retrieves Position Heatmap Data.
//
// Endpoint: GET /positionHeatmap
// Documentation: https://docs.hyblockcapital.com/net-positions-heatmap-data
func (c *Client) NetPositionsHeatmapData(ctx context.Context, params NetPositionsHeatmapDataParams) (*PositionHeatmapResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out PositionHeatmapResponse
	if err := c.getJSON(ctx, "/positionHeatmap", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ProfilesToolData retrieves Profiles Tool Data.
//
// Endpoint: GET /profilesTool
// Documentation: https://docs.hyblockcapital.com/profiles-tool-data
func (c *Client) ProfilesToolData(ctx context.Context, params ProfilesToolDataParams) (*ProfileToolResponse, error) {
	q, err := validateAndValues(params)
	if err != nil {
		return nil, err
	}
	var out ProfileToolResponse
	if err := c.getJSON(ctx, "/profilesTool", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
