package app

import (
	"testing"

	upgradetypes "cosmossdk.io/x/upgrade/types"
	"github.com/stretchr/testify/require"
)

// TestV506HandlerRegisteredAndKeepsModuleVersions proves the v5.0.6 handler is
// registered, runs without error and leaves every module consensus version
// unchanged (the release is binary-only).
func TestV506HandlerRegisteredAndKeepsModuleVersions(t *testing.T) {
	a := v503App(t)
	ctx := v503Finalize(a, 100)

	require.True(t, a.UpgradeKeeper.HasHandler(UpgradeNameV506))
	require.Equal(t, "v5.0.6", UpgradeNameV506)

	before := a.ModuleManager.GetVersionMap()
	after, err := a.upgradeHandlerV506(ctx, upgradetypes.Plan{Name: UpgradeNameV506, Height: ctx.BlockHeight()}, before)
	require.NoError(t, err)
	require.Equal(t, before, after)

	// Idempotent: a second run changes nothing either.
	again, err := a.upgradeHandlerV506(ctx, upgradetypes.Plan{Name: UpgradeNameV506, Height: ctx.BlockHeight()}, after)
	require.NoError(t, err)
	require.Equal(t, after, again)
}
