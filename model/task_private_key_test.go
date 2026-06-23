package model

import (
	"testing"

	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/stretchr/testify/require"
)

func TestInitTaskStoresSelectedVideoChannelKey(t *testing.T) {
	for name, channelType := range map[string]int{
		"openai": constant.ChannelTypeOpenAI,
		"sora":   constant.ChannelTypeSora,
	} {
		t.Run(name, func(t *testing.T) {
			task := InitTask(constant.TaskPlatform("video"), &relaycommon.RelayInfo{
				ChannelMeta: &relaycommon.ChannelMeta{
					ChannelType: channelType,
					ApiKey:      "selected-multi-key",
				},
			})

			require.Equal(t, "selected-multi-key", task.PrivateData.Key)
		})
	}
}
