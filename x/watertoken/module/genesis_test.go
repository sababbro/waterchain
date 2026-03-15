package watertoken_test

import (
	"testing"

	keepertest "waterchain/testutil/keeper"
	"waterchain/testutil/nullify"
	watertoken "waterchain/x/watertoken/module"
	"waterchain/x/watertoken/types"
	"github.com/stretchr/testify/require"
)

func TestGenesis(t *testing.T) {
	genesisState := types.GenesisState{
		Params:	types.DefaultParams(),
		
		// this line is used by starport scaffolding # genesis/test/state
	}

	k, ctx := keepertest.WatertokenKeeper(t)
	watertoken.InitGenesis(ctx, k, genesisState)
	got := watertoken.ExportGenesis(ctx, k)
	require.NotNil(t, got)

	nullify.Fill(&genesisState)
	nullify.Fill(got)

	

	// this line is used by starport scaffolding # genesis/test/assert
}
