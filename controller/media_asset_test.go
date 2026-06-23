package controller

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExtractMediaIDs(t *testing.T) {
	resourceID, assetID := extractMediaIDs([]byte(`{
		"id":"audit_123",
		"suggested_content_block":{"type":"image_url","image_url":{"url":"asset://asset_456"}}
	}`))
	require.Equal(t, "audit_123", resourceID)
	require.Equal(t, "asset_456", assetID)
}

func TestCollectAssetReferences(t *testing.T) {
	payload := map[string]any{
		"content": []any{
			map[string]any{"image_url": map[string]any{"url": "asset://asset_owner"}},
			map[string]any{"video_url": map[string]any{"url": "https://cdn.example/video.mp4"}},
		},
	}
	found := map[string]struct{}{}
	collectAssetReferences(payload, found)
	require.Equal(t, map[string]struct{}{"asset_owner": {}}, found)
}

func TestSanitizeMediaResponseRemovesPrivateFields(t *testing.T) {
	sanitized := sanitizeMediaResponse([]byte(`{
		"id":"upload_1","asset_id":"asset_1","held_usd":"1.25",
		"nested":{"api_key":"secret","url":"asset://asset_1"}
	}`))
	require.JSONEq(t, `{"id":"upload_1","asset_id":"asset_1","nested":{"url":"asset://asset_1"}}`, string(sanitized))
}
