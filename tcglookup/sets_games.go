package tcglookup

import (
	"context"
	"net/url"
)

// SetsResource provides operations on sets.
type SetsResource struct {
	client *Client
}

// List returns a paginated list of sets, optionally filtered by game.
func (r *SetsResource) List(ctx context.Context, params *SetListParams) (*SetListResponse, error) {
	q := url.Values{}
	if params != nil {
		addQuery(q, "game", params.Game)
		addQueryInt(q, "limit", params.Limit)
		addQueryInt(q, "offset", params.Offset)
	}
	var resp SetListResponse
	if err := r.client.request(ctx, "/sets", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GamesResource provides operations on games.
type GamesResource struct {
	client *Client
}

// List returns every supported trading card game.
func (r *GamesResource) List(ctx context.Context, params *GameListParams) (*GameListResponse, error) {
	q := url.Values{}
	if params != nil {
		addQueryInt(q, "limit", params.Limit)
		addQueryInt(q, "offset", params.Offset)
	}
	var resp GameListResponse
	if err := r.client.request(ctx, "/games", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
