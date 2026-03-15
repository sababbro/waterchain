package keeper

import (
	"waterchain/x/projectregistry/types"
)

var _ types.QueryServer = Keeper{}
