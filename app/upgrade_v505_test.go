package app

import (
	"testing"

	upgradetypes "cosmossdk.io/x/upgrade/types"
	"github.com/stretchr/testify/require"
)

// TestV505HandlerRegisteredAndKeepsModuleVersions proves the v5.0.5 handler is
// registered, runs without error and leaves every module consensus version
// unchanged (the release is binary-only).
func TestV505HandlerRegisteredAndKeepsModuleVersions(t *testing.T) {
	a := v503App(t)
	ctx := v503Finalize(a, 100)

	require.True(t, a.UpgradeKeeper.HasHandler(UpgradeNameV505))
	require.Equal(t, "v5.0.5", UpgradeNameV505)

	before := a.ModuleManager.GetVersionMap()
	after, err := a.upgradeHandlerV505(ctx, upgradetypes.Plan{Name: UpgradeNameV505, Height: ctx.BlockHeight()}, before)
	require.NoError(t, err)
	require.Equal(t, before, after)

	// Idempotent: a second run changes nothing either.
	again, err := a.upgradeHandlerV505(ctx, upgradetypes.Plan{Name: UpgradeNameV505, Height: ctx.BlockHeight()}, after)
	require.NoError(t, err)
	require.Equal(t, after, again)
}
