package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMediaAssetOwnershipIsScopedByUser(t *testing.T) {
	require.NoError(t, SaveMediaAsset(&MediaAsset{
		UserID: 1, TokenID: 10, ResourceID: "upload_1", AssetID: "asset_1", Kind: MediaAssetKindUpload, Status: "ready",
	}))

	owned, err := UserOwnsMediaAssets(1, []string{"asset_1"})
	require.NoError(t, err)
	require.True(t, owned)

	owned, err = UserOwnsMediaAssets(2, []string{"asset_1"})
	require.NoError(t, err)
	require.False(t, owned)

	_, exists, err := GetUserMediaAsset(2, "upload_1", MediaAssetKindUpload)
	require.NoError(t, err)
	require.False(t, exists)
}
