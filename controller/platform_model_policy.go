package controller

import (
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/ratio_setting"

	"github.com/gin-gonic/gin"
)

type PlatformModelPolicyRequest struct {
	EnabledModels       []string `json:"enabled_models"`
	Model               string   `json:"model,omitempty"`
	BillingMode         string   `json:"billing_mode,omitempty"`
	InputUSDPerMillion  float64  `json:"input_usd_per_million,omitempty"`
	OutputUSDPerMillion float64  `json:"output_usd_per_million,omitempty"`
	UnitUSD             float64  `json:"unit_usd,omitempty"`
}

func UpdatePlatformModelPolicy(c *gin.Context) {
	var request PlatformModelPolicyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		common.ApiErrorMsg(c, "invalid platform model policy")
		return
	}
	options, err := buildPlatformModelPolicyOptions(request)
	if err != nil {
		common.ApiErrorMsg(c, err.Error())
		return
	}
	if err := model.UpdateOptionsBulk(options); err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAudit(c, "platform_model_policy.update", map[string]interface{}{
		"model":         request.Model,
		"billing_mode":  request.BillingMode,
		"enabled_count": len(request.EnabledModels),
	})
	c.JSON(http.StatusOK, gin.H{"success": true, "message": ""})
}

func buildPlatformModelPolicyOptions(request PlatformModelPolicyRequest) (map[string]string, error) {
	enabledSet := make(map[string]struct{}, len(request.EnabledModels))
	for _, name := range request.EnabledModels {
		name = strings.TrimSpace(name)
		if name != "" {
			enabledSet[name] = struct{}{}
		}
	}
	enabled := make([]string, 0, len(enabledSet))
	for name := range enabledSet {
		enabled = append(enabled, name)
	}
	sort.Strings(enabled)
	enabledJSON, _ := common.Marshal(enabled)
	options := map[string]string{"PlatformEnabledModels": string(enabledJSON)}

	name := strings.TrimSpace(request.Model)
	if name == "" {
		return options, nil
	}
	if len(name) > 191 {
		return nil, fmt.Errorf("model name is too long")
	}
	priceMap := ratio_setting.GetModelPriceCopy()
	ratioMap := ratio_setting.GetModelRatioCopy()
	completionMap := ratio_setting.GetCompletionRatioCopy()
	switch request.BillingMode {
	case "token":
		if request.InputUSDPerMillion <= 0 || request.OutputUSDPerMillion <= 0 {
			return nil, fmt.Errorf("token pricing must be positive")
		}
		delete(priceMap, name)
		ratioMap[name] = request.InputUSDPerMillion / 2
		completionMap[name] = request.OutputUSDPerMillion / request.InputUSDPerMillion
	case "per_call", "per_second":
		if request.UnitUSD <= 0 {
			return nil, fmt.Errorf("unit pricing must be positive")
		}
		priceMap[name] = request.UnitUSD
		delete(ratioMap, name)
		delete(completionMap, name)
	default:
		return nil, fmt.Errorf("unsupported billing mode")
	}
	priceJSON, _ := common.Marshal(priceMap)
	ratioJSON, _ := common.Marshal(ratioMap)
	completionJSON, _ := common.Marshal(completionMap)
	options["ModelPrice"] = string(priceJSON)
	options["ModelRatio"] = string(ratioJSON)
	options["CompletionRatio"] = string(completionJSON)
	return options, nil
}
