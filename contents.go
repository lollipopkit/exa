package exa

import (
	"context"
	"errors"
)

// Contents retrieves page contents for the provided URLs or IDs via POST /contents.
func (c *Client) Contents(ctx context.Context, req ContentsRequestBody) (*ContentsResponse, error) {
	if len(req.URLs) == 0 && len(req.IDs) == 0 {
		return nil, errors.New("at least one url or id is required")
	}

	var resp ContentsResponse
	if err := c.doJSON(ctx, httpMethodPost, "/contents", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
