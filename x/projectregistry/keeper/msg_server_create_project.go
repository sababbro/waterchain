package keeper

import (
	"context"

    "waterchain/x/projectregistry/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)


func (k msgServer) CreateProject(goCtx context.Context, msg *types.MsgCreateProject) (*types.MsgCreateProjectResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)

	var project = types.Project{
		Name:          msg.Name,
		Location:      msg.Location,
		FundingGoal:   msg.FundingGoal,
		FundsRaised:   0,
		WaterCapacity: msg.WaterCapacity,
		PeopleServed:  msg.PeopleServed,
		Status:        "Proposed",
		Creator:       msg.Creator,
	}

	id := k.AppendProject(ctx, project)

	return &types.MsgCreateProjectResponse{
		Id: id,
	}, nil
}
