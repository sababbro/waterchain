package keeper

import (
	"waterchain/x/crowdfunding/types"
)

var _ types.QueryServer = Keeper{}
