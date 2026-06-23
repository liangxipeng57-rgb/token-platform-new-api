package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMigrateLegacyOneAPITokenFields(t *testing.T) {
	truncateTables(t)
	if !DB.Migrator().HasColumn("tokens", "models") {
		require.NoError(t, DB.Exec(`ALTER TABLE tokens ADD COLUMN models text`).Error)
	}
	if !DB.Migrator().HasColumn("tokens", "subnet") {
		require.NoError(t, DB.Exec(`ALTER TABLE tokens ADD COLUMN subnet text`).Error)
	}
	require.NoError(t, DB.Exec(`INSERT INTO tokens (id, models, subnet) VALUES (1, 'gpt-4o', '203.0.113.0/24')`).Error)

	require.NoError(t, migrateLegacyOneAPITokenFields())
	require.NoError(t, migrateLegacyOneAPITokenFields())

	var row struct {
		ModelLimits        string
		ModelLimitsEnabled bool
		AllowIps           string
	}
	require.NoError(t, DB.Table("tokens").Where("id = 1").Take(&row).Error)
	require.Equal(t, "gpt-4o", row.ModelLimits)
	require.True(t, row.ModelLimitsEnabled)
	require.Equal(t, "203.0.113.0/24", row.AllowIps)
}
