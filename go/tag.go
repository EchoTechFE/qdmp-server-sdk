package qdmp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/EchoTechFE/qdmp-server-sdk/go/generated"
)

// TagInfo is the tag/v1/detail data.tag shape, also reused by
// tag/v1/search's data.items[].
type TagInfo struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Image    string      `json:"image"`
	TypeID   string      `json:"typeId"`
	TypeName string      `json:"typeName"`
	Island   *IslandInfo `json:"island"`
}

// TagDetailResult is the response of tag.detail.
type TagDetailResult struct {
	Tag TagInfo `json:"tag"`
}

// TagSearchResult is the response of tag.search.
type TagSearchResult struct {
	Items      []TagInfo `json:"items"`
	TotalCount string    `json:"totalCount"`
}

// TagGroup implements the "tag" operation group.
type TagGroup struct {
	client *Client
}

// Detail fetches a single Tag's details by ID.
func (g *TagGroup) Detail(ctx context.Context, qdmpCtx Context, params generated.TagDetailParams) (*TagDetailResult, error) {
	if err := requireAccessToken(qdmpCtx, "tag.detail"); err != nil {
		return nil, err
	}

	query := url.Values{}
	query.Set("id", params.Id)

	data, err := g.client.doRequest(ctx, requestParams{
		method:      http.MethodGet,
		path:        "/tag/v1/detail",
		query:       query,
		authScheme:  authSchemeStandard,
		accessToken: qdmpCtx.AccessToken,
	})
	if err != nil {
		return nil, err
	}

	var result TagDetailResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("qdmp: failed to decode tag.detail response: %w", err)
	}
	return &result, nil
}

// Search searches Tags by keyword/category filters.
func (g *TagGroup) Search(ctx context.Context, qdmpCtx Context, params generated.TagSearchParams) (*TagSearchResult, error) {
	if err := requireAccessToken(qdmpCtx, "tag.search"); err != nil {
		return nil, err
	}

	query := url.Values{}
	setIfNotNil(query, "keyword", params.Keyword)
	setIfNotNil(query, "typeId", params.TypeId)
	setIfNotNil(query, "classification", params.Classification)
	addAllIfNotNil(query, "filterOptions", params.FilterOptions)
	setIfNotNil(query, "offset", params.Offset)
	setIfNotNil(query, "limit", params.Limit)

	data, err := g.client.doRequest(ctx, requestParams{
		method:      http.MethodGet,
		path:        "/tag/v1/search",
		query:       query,
		authScheme:  authSchemeStandard,
		accessToken: qdmpCtx.AccessToken,
	})
	if err != nil {
		return nil, err
	}

	var result TagSearchResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("qdmp: failed to decode tag.search response: %w", err)
	}
	return &result, nil
}

// Follow follows a tag for the authorized user.
func (g *TagGroup) Follow(ctx context.Context, qdmpCtx Context, body generated.TagFollowRequest) error {
	if err := requireAccessToken(qdmpCtx, "tag.follow"); err != nil {
		return err
	}
	if strings.TrimSpace(body.TagId) == "" {
		return fmt.Errorf("qdmp: tag.follow tagId is required")
	}
	_, err := g.client.doRequest(ctx, requestParams{
		method: http.MethodPost, path: "/tag/v1/follow", jsonBody: body,
		authScheme: authSchemeStandard, accessToken: qdmpCtx.AccessToken,
	})
	return err
}

// Following returns the authorized user's followed tags.
func (g *TagGroup) Following(ctx context.Context, qdmpCtx Context, params generated.TagFollowingParams) (*generated.TagFollowingPage, error) {
	if err := requireAccessToken(qdmpCtx, "tag.following"); err != nil {
		return nil, err
	}
	limit, err := parseFollowingPageValue("limit", params.Limit, 20)
	if err != nil {
		return nil, err
	}
	offset, err := parseFollowingPageValue("offset", params.Offset, 0)
	if err != nil {
		return nil, err
	}
	if limit < 1 || offset < 0 || offset > 1000 || limit > 1000-offset {
		return nil, fmt.Errorf("qdmp: tag.following requires limit >= 1, offset >= 0, and limit + offset <= 1000")
	}
	query := url.Values{}
	setIfNotNil(query, "limit", params.Limit)
	setIfNotNil(query, "offset", params.Offset)
	data, err := g.client.doRequest(ctx, requestParams{
		method: http.MethodGet, path: "/tag/v1/following", query: query,
		authScheme: authSchemeStandard, accessToken: qdmpCtx.AccessToken,
	})
	if err != nil {
		return nil, err
	}
	var result generated.TagFollowingPage
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("qdmp: failed to decode tag.following response: %w", err)
	}
	return &result, nil
}

func parseFollowingPageValue(name string, value *string, defaultValue int64) (int64, error) {
	if value == nil {
		return defaultValue, nil
	}
	parsed, err := strconv.ParseInt(*value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("qdmp: tag.following %s must be an integer", name)
	}
	return parsed, nil
}
