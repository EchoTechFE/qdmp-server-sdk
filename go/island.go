package qdmp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/EchoTechFE/qdmp-server-sdk/go/generated"
)

// IslandInfo is the island/v1/detail data.island shape, also reused as
// tag/v1/detail's data.tag.island (a Tag's optionally-associated island).
type IslandInfo struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Image  string `json:"image"`
	Joined bool   `json:"joined"`
}

// IslandDetailResult is the response of island.detail.
type IslandDetailResult struct {
	Island IslandInfo `json:"island"`
}

// IslandGroup implements the "island" operation group.
type IslandGroup struct {
	client *Client
}

// Detail fetches an island's basic info by ID. Confirmed by real testing to
// also work with an app-level (CLIENT_CREDENTIALS) token; the SDK still
// requires the caller to explicitly pass some token (there is no silent
// app-token fallback).
func (g *IslandGroup) Detail(ctx context.Context, qdmpCtx Context, params generated.IslandDetailParams) (*IslandDetailResult, error) {
	if err := requireAccessToken(qdmpCtx, "island.detail"); err != nil {
		return nil, err
	}

	query := url.Values{}
	query.Set("id", params.Id)

	data, err := g.client.doRequest(ctx, requestParams{
		method:      http.MethodGet,
		path:        "/island/v1/detail",
		query:       query,
		authScheme:  authSchemeStandard,
		accessToken: qdmpCtx.AccessToken,
	})
	if err != nil {
		return nil, err
	}

	var result IslandDetailResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("qdmp: failed to decode island.detail response: %w", err)
	}
	return &result, nil
}

// Search searches islands by keyword.
func (g *IslandGroup) Search(ctx context.Context, qdmpCtx Context, params generated.IslandSearchParams) (*generated.IslandPage, error) {
	if err := requireAccessToken(qdmpCtx, "island.search"); err != nil {
		return nil, err
	}
	if length := utf8.RuneCountInString(params.Keyword); length < 1 || length > 32 {
		return nil, fmt.Errorf("qdmp: island.search keyword must contain 1 to 32 characters")
	}
	if params.Limit != nil && (*params.Limit < 1 || *params.Limit > 50) {
		return nil, fmt.Errorf("qdmp: island.search limit must be between 1 and 50")
	}
	if params.Offset != nil && *params.Offset < 0 {
		return nil, fmt.Errorf("qdmp: island.search offset must be zero or greater")
	}
	query := url.Values{"keyword": {params.Keyword}}
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	data, err := g.client.doRequest(ctx, requestParams{
		method: http.MethodGet, path: "/island/v1/search", query: query,
		authScheme: authSchemeStandard, accessToken: qdmpCtx.AccessToken,
	})
	if err != nil {
		return nil, err
	}
	var result generated.IslandPage
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("qdmp: failed to decode island.search response: %w", err)
	}
	return &result, nil
}

// IsJoined reports whether the authorized user has joined an island.
func (g *IslandGroup) IsJoined(ctx context.Context, qdmpCtx Context, params generated.IslandIsJoinedParams) (*generated.IslandJoinedStatus, error) {
	if err := requireAccessToken(qdmpCtx, "island.isJoined"); err != nil {
		return nil, err
	}
	if strings.TrimSpace(params.IslandId) == "" {
		return nil, fmt.Errorf("qdmp: island.isJoined islandId is required")
	}
	query := url.Values{"islandId": {params.IslandId}}
	data, err := g.client.doRequest(ctx, requestParams{
		method: http.MethodGet, path: "/island/v1/isJoined", query: query,
		authScheme: authSchemeStandard, accessToken: qdmpCtx.AccessToken,
	})
	if err != nil {
		return nil, err
	}
	var result generated.IslandJoinedStatus
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("qdmp: failed to decode island.isJoined response: %w", err)
	}
	return &result, nil
}

// Joined returns a page of islands joined by the authorized user.
func (g *IslandGroup) Joined(ctx context.Context, qdmpCtx Context, params generated.IslandJoinedParams) (*generated.IslandPage, error) {
	if err := requireAccessToken(qdmpCtx, "island.joined"); err != nil {
		return nil, err
	}
	if params.Limit != nil && (*params.Limit < 1 || *params.Limit > 50) {
		return nil, fmt.Errorf("qdmp: island.joined limit must be between 1 and 50")
	}
	if params.Offset != nil && *params.Offset < 0 {
		return nil, fmt.Errorf("qdmp: island.joined offset must be zero or greater")
	}
	if params.OrderBy != nil && *params.OrderBy != "JOIN_TIME" && *params.OrderBy != "LAST_POST_TIME" {
		return nil, fmt.Errorf("qdmp: island.joined orderBy must be JOIN_TIME or LAST_POST_TIME")
	}
	query := url.Values{}
	if params.Limit != nil {
		query.Set("limit", fmt.Sprint(*params.Limit))
	}
	if params.Offset != nil {
		query.Set("offset", fmt.Sprint(*params.Offset))
	}
	if params.OrderBy != nil {
		query.Set("orderBy", string(*params.OrderBy))
	}
	data, err := g.client.doRequest(ctx, requestParams{
		method: http.MethodGet, path: "/island/v1/joined", query: query,
		authScheme: authSchemeStandard, accessToken: qdmpCtx.AccessToken,
	})
	if err != nil {
		return nil, err
	}
	var result generated.IslandPage
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("qdmp: failed to decode island.joined response: %w", err)
	}
	return &result, nil
}
