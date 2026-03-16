package keeper

import (
	"context"

    "waterchain/x/crowdfunding/types"
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)


func (k msgServer) CreateCampaign(goCtx context.Context,  msg *types.MsgCreateCampaign) (*types.MsgCreateCampaignResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

    // Check if the value already exists
    _, isFound := k.GetCampaign(
        ctx,
        msg.Index,
        )
    if isFound {
        return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "index already set")
    }

    var campaign = types.Campaign{
        Creator: msg.Creator,
        Index: msg.Index,
        ProjectId: msg.ProjectId,
        Goal: msg.Goal,
        TotalFunded: msg.TotalFunded,
        Status: msg.Status,
        
    }

   k.SetCampaign(
   		ctx,
   		campaign,
   	)
	return &types.MsgCreateCampaignResponse{}, nil
}

func (k msgServer) UpdateCampaign(goCtx context.Context,  msg *types.MsgUpdateCampaign) (*types.MsgUpdateCampaignResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

    // Check if the value exists
    valFound, isFound := k.GetCampaign(
        ctx,
        msg.Index,
    )
    if !isFound {
        return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, "index not set")
    }

    // Checks if the msg creator is the same as the current owner
    if msg.Creator != valFound.Creator {
        return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
    }

    var campaign = types.Campaign{
		Creator: msg.Creator,
		Index: msg.Index,
        ProjectId: msg.ProjectId,
		Goal: msg.Goal,
		TotalFunded: msg.TotalFunded,
		Status: msg.Status,
		
	}

	k.SetCampaign(ctx, campaign)

	return &types.MsgUpdateCampaignResponse{}, nil
}

func (k msgServer) DeleteCampaign(goCtx context.Context,  msg *types.MsgDeleteCampaign) (*types.MsgDeleteCampaignResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

    // Check if the value exists
    valFound, isFound := k.GetCampaign(
        ctx,
        msg.Index,
    )
    if !isFound {
        return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, "index not set")
    }

    // Checks if the msg creator is the same as the current owner
    if msg.Creator != valFound.Creator {
        return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
    }

	k.RemoveCampaign(
	    ctx,
	msg.Index,
    )

	return &types.MsgDeleteCampaignResponse{}, nil
}
