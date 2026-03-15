package keeper

import (
	"context"

    "waterchain/x/watertoken/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)


func (k msgServer) Burn(goCtx context.Context, msg *types.MsgBurn) (*types.MsgBurnResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// Send coins from the creator to the module
	creatorAddr, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, err
	}

	if err := k.bankKeeper.SendCoinsFromAccountToModule(ctx, creatorAddr, types.ModuleName, sdk.NewCoins(msg.Amount)); err != nil {
		return nil, err
	}

	// Burn coins from the module
	if err := k.bankKeeper.BurnCoins(ctx, types.ModuleName, sdk.NewCoins(msg.Amount)); err != nil {
		return nil, err
	}

	return &types.MsgBurnResponse{}, nil
}
