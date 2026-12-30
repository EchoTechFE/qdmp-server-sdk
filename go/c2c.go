package qdmp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/EchoTechFE/qdmp-server-sdk/go/generated"
)

// C2CGroup implements partner game price operations.
type C2CGroup struct {
	client *Client
}

// GamePriceLine queries the price history of a supported game SPU. Callers
// must verify the SPU's category and IP against the official supported list.
func (g *C2CGroup) GamePriceLine(ctx context.Context, qdmpCtx Context, body generated.C2cGamePriceLineRequest) (*generated.C2cGamePriceLineData, error) {
	data, err := g.post(ctx, qdmpCtx, "c2cGamePriceLine", "/c2c-openapi/v1/gamePriceLine", body, body.Id, body.SpecIDs)
	if err != nil {
		return nil, err
	}
	var result generated.C2cGamePriceLineData
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("qdmp: failed to decode c2c.gamePriceLine response: %w", err)
	}
	return &result, nil
}

// GamePriceModule queries the price summary of a supported game SPU. Callers
// must verify the SPU's category and IP against the official supported list.
func (g *C2CGroup) GamePriceModule(ctx context.Context, qdmpCtx Context, body generated.C2cGamePriceModuleRequest) (*generated.C2cGamePriceModuleData, error) {
	data, err := g.post(ctx, qdmpCtx, "c2cGamePriceModule", "/c2c-openapi/v1/gamePriceModule", body, body.Id, body.SpecIDs)
	if err != nil {
		return nil, err
	}
	var result generated.C2cGamePriceModuleData
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("qdmp: failed to decode c2c.gamePriceModule response: %w", err)
	}
	return &result, nil
}

// Ping checks whether the C2C API is reachable.
func (g *C2CGroup) Ping(ctx context.Context, qdmpCtx Context) (*generated.C2cPingData, error) {
	if err := requireAccessToken(qdmpCtx, "c2cPing"); err != nil {
		return nil, err
	}
	data, err := g.client.doRequest(ctx, requestParams{
		method: http.MethodGet, path: "/c2c-openapi/v1/ping",
		authScheme: authSchemeStandard, accessToken: qdmpCtx.AccessToken,
	})
	if err != nil {
		return nil, err
	}
	var result generated.C2cPingData
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("qdmp: failed to decode c2c.ping response: %w", err)
	}
	return &result, nil
}

func (g *C2CGroup) post(ctx context.Context, qdmpCtx Context, operationID, path string, body any, id string, specIDs *[]string) (json.RawMessage, error) {
	if err := requireAccessToken(qdmpCtx, operationID); err != nil {
		return nil, err
	}
	if err := validatePositiveID("id", id); err != nil {
		return nil, err
	}
	if specIDs != nil {
		for _, specID := range *specIDs {
			if err := validatePositiveID("specID", specID); err != nil {
				return nil, err
			}
		}
	}
	return g.client.doRequest(ctx, requestParams{
		method: http.MethodPost, path: path, jsonBody: body,
		authScheme: authSchemeStandard, accessToken: qdmpCtx.AccessToken,
	})
}
