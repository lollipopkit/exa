package exa

import (
	"context"
	"errors"
	"strings"
)

// Search executes POST /search.
func (c *Client) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	if strings.TrimSpace(req.Query) == "" {
		return nil, errors.New("query is required")
	}

	var resp SearchResponse
	if err := c.doJSON(ctx, httpMethodPost, "/search", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SearchAndContents convenience method enabling contents.text=true.
func (c *Client) SearchAndContents(ctx context.Context, query string) (*SearchResponse, error) {
	req := SearchRequest{
		Query:    query,
		Contents: &ContentsRequest{Text: BoolValue[TextOptions](true)},
	}
	return c.Search(ctx, req)
}

