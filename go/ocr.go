package qdmp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/EchoTechFE/qdmp-server-sdk/go/generated"
)

// OCRGroup implements image text recognition.
type OCRGroup struct {
	client *Client
}

// Recognize extracts text from an image represented by pure Base64 data.
func (g *OCRGroup) Recognize(ctx context.Context, qdmpCtx Context, body generated.OcrRecognizeRequest) (map[string]any, error) {
	if err := requireAccessToken(qdmpCtx, "ocrRecognize"); err != nil {
		return nil, err
	}
	body.ImageBase64 = strings.TrimSpace(body.ImageBase64)
	if strings.HasPrefix(body.ImageBase64, "data:") {
		_, encoded, found := strings.Cut(body.ImageBase64, ",")
		if !found {
			return nil, fmt.Errorf("qdmp: ocr.recognize imageBase64 data URL is missing its comma separator")
		}
		body.ImageBase64 = strings.TrimSpace(encoded)
	}
	if body.ImageBase64 == "" {
		return nil, fmt.Errorf("qdmp: ocr.recognize imageBase64 is required")
	}
	data, err := g.client.doRequest(ctx, requestParams{
		method: http.MethodPost, path: "/ocr/v1/recognize", jsonBody: body,
		authScheme: authSchemeStandard, accessToken: qdmpCtx.AccessToken,
	})
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("qdmp: failed to decode ocr.recognize response: %w", err)
	}
	return result, nil
}
