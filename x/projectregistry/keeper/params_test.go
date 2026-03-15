package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

    keepertest "waterchain/testutil/keeper"
    "waterchain/x/projectregistry/types"
)

func TestGetParams(t *testing.T) {
	k, ctx := keepertest.ProjectregistryKeeper(t)
	params := types.DefaultParams()

	require.NoError(t, k.SetParams(ctx, params))
	require.EqualValues(t, params, k.GetParams(ctx))
}
