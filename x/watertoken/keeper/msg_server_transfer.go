package keeper

import (
	"context"

    "waterchain/x/watertoken/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)


func (k msgServer) Transfer(goCtx context.Context, msg *types.MsgTransfer) (*types.MsgTransferResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	creatorAddr, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, err
	}

	receiverAddr, err := sdk.AccAddressFromBech32(msg.Receiver)
	if err != nil {
		return nil, err
	}

	if err := k.bankKeeper.SendCoins(ctx, creatorAddr, receiverAddr, sdk.NewCoins(msg.Amount)); err != nil {
		return nil, err
	}

	return &types.MsgTransferResponse{}, nil
}
