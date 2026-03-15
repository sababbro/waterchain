package keeper

import (
	"context"

    "waterchain/x/watertoken/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)


func (k msgServer) Mint(goCtx context.Context, msg *types.MsgMint) (*types.MsgMintResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// Mint coins to the module
	if err := k.bankKeeper.MintCoins(ctx, types.ModuleName, sdk.NewCoins(msg.Amount)); err != nil {
		return nil, err
	}

	// Send minted coins to the creator
	creatorAddr, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, err
	}

	if err := k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, creatorAddr, sdk.NewCoins(msg.Amount)); err != nil {
		return nil, err
	}

	return &types.MsgMintResponse{}, nil
}
