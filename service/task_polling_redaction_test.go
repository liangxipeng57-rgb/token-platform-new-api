package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRedactVideoResponseBodyMovesCostOutOfPublicData(t *testing.T) {
	public, cost := redactVideoResponseBody([]byte(`{
		"id":"upstream-task","held_usd":"0.42",
		"result":{"cost_usd":0.5,"video_url":"https://example.com/video.mp4"}
	}`), "")
	require.Equal(t, "0.42", cost)
	require.JSONEq(t, `{
		"id":"upstream-task",
		"result":{"video_url":"https://example.com/video.mp4"}
	}`, string(public))
}
