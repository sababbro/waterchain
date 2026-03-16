package keeper

import (
	"context"

    "waterchain/x/projectregistry/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (k Keeper) ShowProject(goCtx context.Context, req *types.QueryShowProjectRequest) (*types.QueryShowProjectResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	ctx := sdk.UnwrapSDKContext(goCtx)

	project, found := k.GetProject(ctx, req.Id)
	if !found {
		return nil, status.Error(codes.NotFound, "project not found")
	}

	return &types.QueryShowProjectResponse{Project: project}, nil
}
