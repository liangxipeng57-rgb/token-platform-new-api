package controller

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestBuildPlatformModelPolicyOptions(t *testing.T) {
	options, err := buildPlatformModelPolicyOptions(PlatformModelPolicyRequest{
		EnabledModels:       []string{"gpt-4o", "gpt-4o", ""},
		Model:               "gpt-4o",
		BillingMode:         "token",
		InputUSDPerMillion:  2,
		OutputUSDPerMillion: 8,
	})
	require.NoError(t, err)
	require.JSONEq(t, `["gpt-4o"]`, options["PlatformEnabledModels"])
	require.Equal(t, 1.0, gjson.Get(options["ModelRatio"], "gpt-4o").Float())
	require.Equal(t, 4.0, gjson.Get(options["CompletionRatio"], "gpt-4o").Float())
}
