package exa

import (
	"context"
	"errors"
)

// FindSimilar retrieves links similar to the provided URL/ID/text via POST /similar.
func (c *Client) FindSimilar(ctx context.Context, req SimilarRequest) (*SimilarResponse, error) {
	if req.URL == "" && req.ID == "" && req.Text == "" {
		return nil, errors.New("url, id, or text is required")
	}

	var resp SimilarResponse
	if err := c.doJSON(ctx, httpMethodPost, "/findSimilar", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
