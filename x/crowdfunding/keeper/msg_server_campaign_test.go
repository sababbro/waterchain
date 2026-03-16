package keeper_test

import (
    "strconv"
	"testing"

	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/stretchr/testify/require"

    keepertest "waterchain/testutil/keeper"
    "waterchain/x/crowdfunding/keeper"
    "waterchain/x/crowdfunding/types"
)

// Prevent strconv unused error
var _ = strconv.IntSize

func TestCampaignMsgServerCreate(t *testing.T) {
	k, ctx := keepertest.CrowdfundingKeeper(t)
	srv := keeper.NewMsgServerImpl(k)
	creator := "A"
	for i := 0; i < 5; i++ {
		expected := &types.MsgCreateCampaign{Creator: creator,
		    Index: strconv.Itoa(i),
            
		}
		_, err := srv.CreateCampaign(ctx, expected)
		require.NoError(t, err)
		rst, found := k.GetCampaign(ctx,
		    expected.Index,
            
		)
		require.True(t, found)
		require.Equal(t, expected.Creator, rst.Creator)
	}
}

func TestCampaignMsgServerUpdate(t *testing.T) {
	creator := "A"

	tests := []struct {
		desc    string
		request *types.MsgUpdateCampaign
		err     error
	}{
		{
			desc:    "Completed",
			request: &types.MsgUpdateCampaign{Creator: creator,
			    Index: strconv.Itoa(0),
                
			},
		},
		{
			desc:    "Unauthorized",
			request: &types.MsgUpdateCampaign{Creator: "B",
			    Index: strconv.Itoa(0),
                
			},
			err:     sdkerrors.ErrUnauthorized,
		},
		{
			desc:    "KeyNotFound",
			request: &types.MsgUpdateCampaign{Creator: creator,
			    Index: strconv.Itoa(100000),
                
			},
			err:     sdkerrors.ErrKeyNotFound,
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			k, ctx := keepertest.CrowdfundingKeeper(t)
			srv := keeper.NewMsgServerImpl(k)
			expected := &types.MsgCreateCampaign{Creator: creator,
			    Index: strconv.Itoa(0),
                
			}
			_, err := srv.CreateCampaign(ctx, expected)
			require.NoError(t, err)

			_, err = srv.UpdateCampaign(ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				rst, found := k.GetCampaign(ctx,
				    expected.Index,
                    
				)
				require.True(t, found)
				require.Equal(t, expected.Creator, rst.Creator)
			}
		})
	}
}

func TestCampaignMsgServerDelete(t *testing.T) {
	creator := "A"

	tests := []struct {
		desc    string
		request *types.MsgDeleteCampaign
		err     error
	}{
		{
			desc:    "Completed",
			request: &types.MsgDeleteCampaign{Creator: creator,
			    Index: strconv.Itoa(0),
                
			},
		},
		{
			desc:    "Unauthorized",
			request: &types.MsgDeleteCampaign{Creator: "B",
			    Index: strconv.Itoa(0),
                
			},
			err:     sdkerrors.ErrUnauthorized,
		},
		{
			desc:    "KeyNotFound",
			request: &types.MsgDeleteCampaign{Creator: creator,
			    Index: strconv.Itoa(100000),
                
			},
			err:     sdkerrors.ErrKeyNotFound,
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			k, ctx := keepertest.CrowdfundingKeeper(t)
			srv := keeper.NewMsgServerImpl(k)

			_, err := srv.CreateCampaign(ctx, &types.MsgCreateCampaign{Creator: creator,
			    Index: strconv.Itoa(0),
                
			})
			require.NoError(t, err)
			_, err = srv.DeleteCampaign(ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				_, found := k.GetCampaign(ctx,
				    tc.request.Index,
                    
				)
				require.False(t, found)
			}
		})
	}
}
