package crowdfunding_test

import (
	"testing"

	keepertest "waterchain/testutil/keeper"
	"waterchain/testutil/nullify"
	crowdfunding "waterchain/x/crowdfunding/module"
	"waterchain/x/crowdfunding/types"
	"github.com/stretchr/testify/require"
)

func TestGenesis(t *testing.T) {
	genesisState := types.GenesisState{
		Params:	types.DefaultParams(),
		
		// this line is used by starport scaffolding # genesis/test/state
	}

	k, ctx := keepertest.CrowdfundingKeeper(t)
	crowdfunding.InitGenesis(ctx, k, genesisState)
	got := crowdfunding.ExportGenesis(ctx, k)
	require.NotNil(t, got)

	nullify.Fill(&genesisState)
	nullify.Fill(got)

	

	// this line is used by starport scaffolding # genesis/test/assert
}
