package keeper

import (
	"waterchain/x/watertoken/types"
)

var _ types.QueryServer = Keeper{}
