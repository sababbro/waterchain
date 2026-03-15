package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

    keepertest "waterchain/testutil/keeper"
    "waterchain/x/crowdfunding/types"
)

func TestGetParams(t *testing.T) {
	k, ctx := keepertest.CrowdfundingKeeper(t)
	params := types.DefaultParams()

	require.NoError(t, k.SetParams(ctx, params))
	require.EqualValues(t, params, k.GetParams(ctx))
}
