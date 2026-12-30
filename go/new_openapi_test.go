package qdmp_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	qdmp "github.com/EchoTechFE/qdmp-server-sdk/go"
	"github.com/EchoTechFE/qdmp-server-sdk/go/generated"
)

func TestNewOfficialOperations(t *testing.T) {
	const token = "new-openapi-token"
	var calls int
	server := startServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if got := r.Header.Get("access-token"); got != token {
			t.Errorf("access-token = %q, want %q", got, token)
		}
		if got := r.Header.Get("x-echo-qdmp-version"); got != "1.0" {
			t.Errorf("x-echo-qdmp-version = %q, want 1.0", got)
		}

		switch calls {
		case 1:
			if r.Method != http.MethodGet || r.URL.Path != "/island/v1/search" ||
				r.URL.Query().Get("keyword") != "手办" ||
				r.URL.Query().Get("limit") != "20" ||
				r.URL.Query().Get("offset") != "5" {
				t.Errorf("island.search request = %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			}
			businessEnvelope(w, http.StatusOK, 0, "ok", "", map[string]any{
				"items":      []map[string]any{{"id": "island-1", "name": "岛", "image": "img", "joined": true, "joinCount": "8"}},
				"totalCount": "1",
			})
		case 2:
			if r.Method != http.MethodGet || r.URL.Path != "/island/v1/isJoined" || r.URL.Query().Get("islandId") != "island-1" {
				t.Errorf("island.isJoined request = %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			}
			businessEnvelope(w, http.StatusOK, "0", "ok", "", map[string]any{"joined": true})
		case 3:
			if r.Method != http.MethodGet || r.URL.Path != "/island/v1/joined" ||
				r.URL.Query().Get("limit") != "20" || r.URL.Query().Get("offset") != "3" ||
				r.URL.Query().Get("orderBy") != "LAST_POST_TIME" {
				t.Errorf("island.joined request = %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			}
			businessEnvelope(w, http.StatusOK, "0", "ok", "", map[string]any{"items": []any{}, "totalCount": "0"})
		case 4:
			if r.Method != http.MethodPost || r.URL.Path != "/tag/v1/follow" || r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("tag.follow request = %s %s, content type %q", r.Method, r.URL.Path, r.Header.Get("Content-Type"))
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["tagId"] != "tag-1" {
				t.Errorf("tag.follow body = %v, decode error %v", body, err)
			}
			businessEnvelope(w, http.StatusOK, "0", "ok", "req-follow", nil)
		case 5:
			if r.Method != http.MethodGet || r.URL.Path != "/tag/v1/following" ||
				r.URL.Query().Get("limit") != "20" || r.URL.Query().Get("offset") != "40" {
				t.Errorf("tag.following request = %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			}
			businessEnvelope(w, http.StatusOK, "0", "ok", "", map[string]any{
				"items":      []map[string]any{{"id": "tag-1", "name": "tag", "image": "img", "typeId": "type-1", "typeName": "type"}},
				"totalCount": "1",
			})
		case 6, 7:
			path := "/c2c-openapi/v1/gamePriceLine"
			if calls == 7 {
				path = "/c2c-openapi/v1/gamePriceModule"
			}
			if r.Method != http.MethodPost || r.URL.Path != path || r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("c2c request = %s %s, want POST %s", r.Method, r.URL.Path, path)
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["id"] != "123456" {
				t.Errorf("c2c request body = %v, decode error %v", body, err)
			}
			if calls == 6 && (body["bucketLength"] != "day" || fmt.Sprint(body["specIDs"]) != "[7 8]") {
				t.Errorf("c2c game price line body = %v, want bucketLength and specIDs", body)
			}
			if calls == 7 && fmt.Sprint(body["specIDs"]) != "[]" {
				t.Errorf("c2c game price module body = %v, want empty specIDs", body)
			}
			if calls == 6 {
				businessEnvelope(w, http.StatusOK, 0, "ok", "", map[string]any{
					"prices":                 []map[string]any{{"bucketTimestamp": "1", "bucketStr": "today", "price": 12.5, "unit": "CNY", "tradingVolume": 3}},
					"availableBucketLengths": []string{"day"},
					"spuInfo":                map[string]any{"id": "123456", "name": "SPU", "cover": "cover", "publishPrice": "10"},
				})
			} else {
				businessEnvelope(w, http.StatusOK, 0, "ok", "", map[string]any{
					"priceSummaryList": []map[string]any{{"priceTitle": "price", "price": 12.5, "priceIncreaseRatio": 0.2, "volumeTitle": "volume", "volume": 3, "sellingCountTitle": "selling", "sellingCount": 4, "tradeType": "fixed", "currency": "CNY"}},
				})
			}
		case 8:
			if r.Method != http.MethodGet || r.URL.Path != "/c2c-openapi/v1/ping" {
				t.Errorf("c2c.ping request = %s %s", r.Method, r.URL.Path)
			}
			businessEnvelope(w, http.StatusOK, "0", "ok", "", map[string]any{"message": "pong"})
		case 9:
			if r.Method != http.MethodPost || r.URL.Path != "/ocr/v1/recognize" || r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("ocr.recognize request = %s %s, content type %q", r.Method, r.URL.Path, r.Header.Get("Content-Type"))
			}
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["imageBase64"] != "YWJj" {
				t.Errorf("OCR request body = %v, decode error %v", body, err)
			}
			businessEnvelope(w, http.StatusOK, "0", "ok", "", map[string]any{"text": "abc"})
		default:
			http.Error(w, fmt.Sprintf("unexpected request number %d", calls), http.StatusInternalServerError)
		}
	}))
	client := newTestClient(t, server.URL)
	ctx := context.Background()
	callCtx := qdmp.Context{AccessToken: token}
	limit, offset := 20, 5

	islands, err := client.Island.Search(ctx, callCtx, generated.IslandSearchParams{Keyword: "手办", Limit: &limit, Offset: &offset})
	if err != nil || islands.TotalCount != "1" || len(islands.Items) != 1 || islands.Items[0].JoinCount != "8" {
		t.Fatalf("Island.Search() = %+v, %v", islands, err)
	}
	joined, err := client.Island.IsJoined(ctx, callCtx, generated.IslandIsJoinedParams{IslandId: "island-1"})
	if err != nil || !joined.Joined {
		t.Fatalf("Island.IsJoined() = %+v, %v", joined, err)
	}
	joinedLimit, joinedOffset := 20, 3
	orderBy := generated.IslandJoinedParamsOrderBy("LAST_POST_TIME")
	page, err := client.Island.Joined(ctx, callCtx, generated.IslandJoinedParams{Limit: &joinedLimit, Offset: &joinedOffset, OrderBy: &orderBy})
	if err != nil || page.TotalCount != "0" {
		t.Fatalf("Island.Joined() = %+v, %v", page, err)
	}
	if err := client.Tag.Follow(ctx, callCtx, generated.TagFollowRequest{TagId: "tag-1"}); err != nil {
		t.Fatalf("Tag.Follow() error = %v", err)
	}
	followingLimit, followingOffset := "20", "40"
	following, err := client.Tag.Following(ctx, callCtx, generated.TagFollowingParams{Limit: &followingLimit, Offset: &followingOffset})
	if err != nil || following.TotalCount != "1" || len(following.Items) != 1 || following.Items[0].Id != "tag-1" {
		t.Fatalf("Tag.Following() = %+v, %v", following, err)
	}
	bucketLength := "day"
	specIDs := []string{"7", "8"}
	line, err := client.C2C.GamePriceLine(ctx, callCtx, generated.C2cGamePriceLineRequest{Id: "123456", BucketLength: &bucketLength, SpecIDs: &specIDs})
	if err != nil || line == nil || len(line.Prices) != 1 || line.Prices[0].Price != 12.5 || line.SpuInfo.Id != "123456" {
		t.Fatalf("C2C.GamePriceLine() = %+v, %v", line, err)
	}
	emptySpecIDs := []string{}
	module, err := client.C2C.GamePriceModule(ctx, callCtx, generated.C2cGamePriceModuleRequest{Id: "123456", SpecIDs: &emptySpecIDs})
	if err != nil || module == nil || len(module.PriceSummaryList) != 1 || module.PriceSummaryList[0].Price != 12.5 {
		t.Fatalf("C2C.GamePriceModule() = %+v, %v", module, err)
	}
	ping, err := client.C2C.Ping(ctx, callCtx)
	if err != nil || ping.Message != "pong" {
		t.Fatalf("C2C.Ping() = %+v, %v", ping, err)
	}
	ocr, err := client.OCR.Recognize(ctx, callCtx, generated.OcrRecognizeRequest{ImageBase64: "data:image/png;base64,YWJj"})
	if err != nil || ocr["text"] != "abc" {
		t.Fatalf("OCR.Recognize() = %+v, %v", ocr, err)
	}
	if calls != 9 {
		t.Fatalf("server hit %d times, want 9", calls)
	}
}

func TestGamePriceRejectsHTTPAndBusinessFailures(t *testing.T) {
	for _, failure := range []struct {
		status int
		code   string
	}{
		{http.StatusForbidden, "0"},
		{http.StatusOK, "10009"},
	} {
		server := startServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			businessEnvelope(w, failure.status, failure.code, "denied", "", nil)
		}))
		client := newTestClient(t, server.URL)
		_, err := client.C2C.GamePriceLine(context.Background(), qdmp.Context{AccessToken: "app"},
			generated.C2cGamePriceLineRequest{Id: "123"})
		var apiErr *qdmp.QdmpApiError
		if !errors.As(err, &apiErr) || apiErr.HTTPStatus != failure.status || apiErr.Code != failure.code {
			t.Fatalf("HTTP %d, code %s: got %v", failure.status, failure.code, err)
		}
	}
}

func TestNewOfficialOperations_RejectInvalidParametersBeforeRequest(t *testing.T) {
	counter := newRequestCounter(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("invalid arguments reached the server: %s %s", r.Method, r.URL.Path)
		businessEnvelope(w, http.StatusOK, "0", "ok", "", map[string]any{})
	})
	client := newTestClient(t, startServer(t, counter).URL)
	ctx := context.Background()
	callCtx := qdmp.Context{AccessToken: "new-openapi-token"}
	negative, zero, tooLarge := -1, 0, 51
	invalidOrder := generated.IslandJoinedParamsOrderBy("RECENT")
	blank := "  "
	tooLargeOffset, tooSmallLimit := "999", "0"
	invalidID := "0"
	invalidSpecIDs := []string{"12x"}
	dataURLWithoutPayload := "data:image/png;base64,"
	checks := []struct {
		name string
		call func() error
	}{
		{"island keyword empty", func() error { _, err := client.Island.Search(ctx, callCtx, generated.IslandSearchParams{}); return err }},
		{"island keyword unicode length", func() error {
			_, err := client.Island.Search(ctx, callCtx, generated.IslandSearchParams{Keyword: strings.Repeat("岛", 33)})
			return err
		}},
		{"island limit zero", func() error {
			_, err := client.Island.Search(ctx, callCtx, generated.IslandSearchParams{Keyword: "岛", Limit: &zero})
			return err
		}},
		{"island limit over maximum", func() error {
			_, err := client.Island.Search(ctx, callCtx, generated.IslandSearchParams{Keyword: "岛", Limit: &tooLarge})
			return err
		}},
		{"joined limit zero", func() error {
			_, err := client.Island.Joined(ctx, callCtx, generated.IslandJoinedParams{Limit: &zero})
			return err
		}},
		{"island offset negative", func() error {
			_, err := client.Island.Search(ctx, callCtx, generated.IslandSearchParams{Keyword: "岛", Offset: &negative})
			return err
		}},
		{"island ID empty", func() error {
			_, err := client.Island.IsJoined(ctx, callCtx, generated.IslandIsJoinedParams{})
			return err
		}},
		{"joined offset negative", func() error {
			_, err := client.Island.Joined(ctx, callCtx, generated.IslandJoinedParams{Offset: &negative})
			return err
		}},
		{"joined orderBy invalid", func() error {
			_, err := client.Island.Joined(ctx, callCtx, generated.IslandJoinedParams{OrderBy: &invalidOrder})
			return err
		}},
		{"tag ID empty", func() error { return client.Tag.Follow(ctx, callCtx, generated.TagFollowRequest{}) }},
		{"tag ID blank", func() error { return client.Tag.Follow(ctx, callCtx, generated.TagFollowRequest{TagId: " "}) }},
		{"island ID blank", func() error {
			_, err := client.Island.IsJoined(ctx, callCtx, generated.IslandIsJoinedParams{IslandId: " "})
			return err
		}},
		{"following invalid integer", func() error {
			_, err := client.Tag.Following(ctx, callCtx, generated.TagFollowingParams{Limit: &blank})
			return err
		}},
		{"following offset plus limit over maximum", func() error {
			_, err := client.Tag.Following(ctx, callCtx, generated.TagFollowingParams{Limit: &tooSmallLimit, Offset: &tooLargeOffset})
			return err
		}},
		{"C2C ID is zero", func() error {
			_, err := client.C2C.GamePriceLine(ctx, callCtx, generated.C2cGamePriceLineRequest{Id: invalidID})
			return err
		}},
		{"C2C spec ID is malformed", func() error {
			_, err := client.C2C.GamePriceModule(ctx, callCtx, generated.C2cGamePriceModuleRequest{Id: "1", SpecIDs: &invalidSpecIDs})
			return err
		}},
		{"OCR data URL is empty", func() error {
			_, err := client.OCR.Recognize(ctx, callCtx, generated.OcrRecognizeRequest{ImageBase64: dataURLWithoutPayload})
			return err
		}},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			if err := check.call(); err == nil {
				t.Fatal("call error = nil, want validation error")
			}
		})
	}
	if counter.Count() != 0 {
		t.Fatalf("server hit %d times, want no requests for invalid arguments", counter.Count())
	}
}
