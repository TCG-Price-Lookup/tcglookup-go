package tcglookup

import (
	"context"
	"errors"
	"net/url"
	"strings"
)

// SearchIDsChunkSize is the backend hard cap on the ids parameter
// per request. Search auto-chunks larger arrays.
const SearchIDsChunkSize = 20

// CardsResource provides operations on cards.
type CardsResource struct {
	client *Client
}

// Search returns cards matching the given parameters.
//
// Passing more than 20 IDs auto-chunks into multiple requests and
// merges the results.
func (r *CardsResource) Search(ctx context.Context, params *CardSearchParams) (*CardSearchResponse, error) {
	if params == nil {
		params = &CardSearchParams{}
	}
	if len(params.IDs) == 0 {
		return r.searchOnce(ctx, params, "")
	}
	if len(params.IDs) <= SearchIDsChunkSize {
		return r.searchOnce(ctx, params, strings.Join(params.IDs, ","))
	}
	return r.searchChunked(ctx, params)
}

// Get fetches a single card by its UUID.
func (r *CardsResource) Get(ctx context.Context, id string) (*Card, error) {
	if id == "" {
		return nil, errors.New("tcglookup: card id is required")
	}
	var card Card
	if err := r.client.request(ctx, "/cards/"+url.PathEscape(id), nil, &card); err != nil {
		return nil, err
	}
	return &card, nil
}

// History returns the daily price history for a card.
//
// Trader plan and above. Free-tier API keys receive a *PlanAccessError.
func (r *CardsResource) History(ctx context.Context, id string, params *HistoryParams) (*HistoryResponse, error) {
	if id == "" {
		return nil, errors.New("tcglookup: card id is required")
	}
	q := url.Values{}
	if params != nil {
		addQuery(q, "period", params.Period)
	}
	var hist HistoryResponse
	if err := r.client.request(ctx, "/cards/"+url.PathEscape(id)+"/history", q, &hist); err != nil {
		return nil, err
	}
	return &hist, nil
}

func (r *CardsResource) searchOnce(ctx context.Context, params *CardSearchParams, ids string) (*CardSearchResponse, error) {
	q := url.Values{}
	addQuery(q, "q", params.Q)
	addQuery(q, "ids", ids)
	addQuery(q, "game", params.Game)
	addQuery(q, "set", params.Set)
	addQueryInt(q, "limit", params.Limit)
	addQueryInt(q, "offset", params.Offset)
	var resp CardSearchResponse
	if err := r.client.request(ctx, "/cards/search", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (r *CardsResource) searchChunked(ctx context.Context, params *CardSearchParams) (*CardSearchResponse, error) {
	merged := &CardSearchResponse{Limit: params.Limit, Offset: params.Offset}
	for i := 0; i < len(params.IDs); i += SearchIDsChunkSize {
		end := i + SearchIDsChunkSize
		if end > len(params.IDs) {
			end = len(params.IDs)
		}
		page, err := r.searchOnce(ctx, params, strings.Join(params.IDs[i:end], ","))
		if err != nil {
			return nil, err
		}
		merged.Data = append(merged.Data, page.Data...)
	}
	merged.Total = len(merged.Data)
	if merged.Limit == 0 {
		merged.Limit = len(merged.Data)
	}
	return merged, nil
}
