package service

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/require"
)

func TestPlatformModelPolicy(t *testing.T) {
	t.Setenv("PLATFORM_MODEL_POLICY_BYPASS_USER_ID", "1")
	common.OptionMapRWMutex.Lock()
	original := common.OptionMap
	common.OptionMap = map[string]string{"PlatformEnabledModels": `["gpt-4o"]`}
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		common.OptionMap = original
		common.OptionMapRWMutex.Unlock()
	})
	require.True(t, IsPlatformModelEnabled(2, "gpt-4o"))
	require.False(t, IsPlatformModelEnabled(2, "gpt-4.1"))
	require.True(t, IsPlatformModelEnabled(1, "gpt-4.1"))
}
