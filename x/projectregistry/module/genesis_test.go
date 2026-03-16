package projectregistry_test

import (
	"testing"

	keepertest "waterchain/testutil/keeper"
	"waterchain/testutil/nullify"
	projectregistry "waterchain/x/projectregistry/module"
	"waterchain/x/projectregistry/types"
	"github.com/stretchr/testify/require"
)

func TestGenesis(t *testing.T) {
	genesisState := types.GenesisState{
		Params:	types.DefaultParams(),
		
		ProjectList: []types.Project{
		{
			Id: 0,
		},
		{
			Id: 1,
		},
	},
	ProjectCount: 2,
	// this line is used by starport scaffolding # genesis/test/state
	}

	k, ctx := keepertest.ProjectregistryKeeper(t)
	projectregistry.InitGenesis(ctx, k, genesisState)
	got := projectregistry.ExportGenesis(ctx, k)
	require.NotNil(t, got)

	nullify.Fill(&genesisState)
	nullify.Fill(got)

	

	require.ElementsMatch(t, genesisState.ProjectList, got.ProjectList)
require.Equal(t, genesisState.ProjectCount, got.ProjectCount)
// this line is used by starport scaffolding # genesis/test/assert
}
