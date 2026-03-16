package keeper

import (
	"context"
	"fmt"

    "waterchain/x/crowdfunding/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)


func (k msgServer) Contribute(goCtx context.Context, msg *types.MsgContribute) (*types.MsgContributeResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	// Get the campaign
	campaign, found := k.GetCampaign(ctx, msg.CampaignId)
	if !found {
		return nil, fmt.Errorf("campaign %s not found", msg.CampaignId)
	}

	// Move funds from user to module
	creatorAddr, err := sdk.AccAddressFromBech32(msg.Creator)
	if err != nil {
		return nil, err
	}

	if err := k.bankKeeper.SendCoinsFromAccountToModule(ctx, creatorAddr, types.ModuleName, sdk.NewCoins(msg.Amount)); err != nil {
		return nil, err
	}

	// Update campaign
	campaign.TotalFunded = campaign.TotalFunded.Add(msg.Amount)

	k.SetCampaign(ctx, campaign)

	return &types.MsgContributeResponse{}, nil
}
