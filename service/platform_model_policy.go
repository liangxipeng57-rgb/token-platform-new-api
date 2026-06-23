package service

import (
	"strings"

	"github.com/QuantumNous/new-api/common"
)

// IsPlatformModelEnabled enforces the business catalog once the policy option
// exists. A missing option keeps standalone New API installations compatible.
func IsPlatformModelEnabled(userID int, modelName string) bool {
	if userID == common.GetEnvOrDefault("PLATFORM_MODEL_POLICY_BYPASS_USER_ID", 1) {
		return true
	}
	common.OptionMapRWMutex.RLock()
	raw, configured := common.OptionMap["PlatformEnabledModels"]
	common.OptionMapRWMutex.RUnlock()
	if !configured {
		return true
	}
	var enabled []string
	if err := common.UnmarshalJsonStr(raw, &enabled); err != nil {
		return false
	}
	requested := strings.TrimSpace(modelName)
	for _, name := range enabled {
		if strings.TrimSpace(name) == requested {
			return true
		}
	}
	return false
}
