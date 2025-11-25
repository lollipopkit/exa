package exa

import (
	"context"
	"errors"
)

// Answer returns an LLM-generated answer with citations via POST /answer.
func (c *Client) Answer(ctx context.Context, req AnswerRequest) (*AnswerResponse, error) {
	if req.Query == "" {
		return nil, errors.New("query is required")
	}

	var resp AnswerResponse
	if err := c.doJSON(ctx, httpMethodPost, "/answer", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
