package sora

import (
	"testing"

	"github.com/QuantumNous/new-api/model"
	"github.com/stretchr/testify/require"
)

func TestParseTaskResultJojoKeyStatuses(t *testing.T) {
	tests := []struct {
		status string
		want   model.TaskStatus
	}{
		{status: "queued", want: model.TaskStatusQueued},
		{status: "in_progress", want: model.TaskStatusInProgress},
		{status: "succeeded", want: model.TaskStatusSuccess},
		{status: "failed", want: model.TaskStatusFailure},
		{status: "cancelled", want: model.TaskStatusFailure},
		{status: "expired", want: model.TaskStatusFailure},
	}

	adaptor := &TaskAdaptor{}
	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			result, err := adaptor.ParseTaskResult([]byte(`{"id":"vid_x","status":"` + tt.status + `"}`))
			require.NoError(t, err)
			require.Equal(t, tt.want, model.TaskStatus(result.Status))
		})
	}
}

func TestVideoResolutionRatioUsesConfiguredValues(t *testing.T) {
	t.Setenv("JOJOKEY_VIDEO_480P_RATIO", "0.5")
	t.Setenv("JOJOKEY_VIDEO_720P_RATIO", "1.25")
	t.Setenv("JOJOKEY_VIDEO_1080P_RATIO", "2")
	require.Equal(t, 0.5, videoResolutionRatio("480p"))
	require.Equal(t, 1.25, videoResolutionRatio("720p"))
	require.Equal(t, 2.0, videoResolutionRatio("1080p"))
}

func TestJojoKeyModelDetectionDoesNotChangeStandardSoraBilling(t *testing.T) {
	require.True(t, isJojoKeyVideoModel("video-pro"))
	require.False(t, isJojoKeyVideoModel("sora-2"))
}

func TestConvertToOpenAIVideoReplacesAllUpstreamTaskIDs(t *testing.T) {
	adaptor := &TaskAdaptor{}
	converted, err := adaptor.ConvertToOpenAIVideo(&model.Task{
		TaskID: "task_public",
		Data:   []byte(`{"id":"upstream_id","task_id":"upstream_id","held_usd":"1"}`),
	})
	require.NoError(t, err)
	require.JSONEq(t, `{"id":"task_public","task_id":"task_public"}`, string(converted))
}
