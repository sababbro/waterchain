package keeper

import (
	"context"

	"cosmossdk.io/store/prefix"
	storetypes "cosmossdk.io/store/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	"waterchain/x/crowdfunding/types"
)

// SetCampaign set a specific campaign in the store from its index
func (k Keeper) SetCampaign(ctx context.Context, campaign types.Campaign) {
    storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store :=  prefix.NewStore(storeAdapter, types.KeyPrefix(types.CampaignKeyPrefix))
	b := k.cdc.MustMarshal(&campaign)
	store.Set(types.CampaignKey(
        campaign.Index,
    ), b)
}

// GetCampaign returns a campaign from its index
func (k Keeper) GetCampaign(
    ctx context.Context,
    index string,
    
) (val types.Campaign, found bool) {
    storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.CampaignKeyPrefix))

	b := store.Get(types.CampaignKey(
        index,
    ))
    if b == nil {
        return val, false
    }

	k.cdc.MustUnmarshal(b, &val)
	return val, true
}

// RemoveCampaign removes a campaign from the store
func (k Keeper) RemoveCampaign(
    ctx context.Context,
    index string,
    
) {
    storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
	store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.CampaignKeyPrefix))
	store.Delete(types.CampaignKey(
	    index,
    ))
}

// GetAllCampaign returns all campaign
func (k Keeper) GetAllCampaign(ctx context.Context) (list []types.Campaign) {
    storeAdapter := runtime.KVStoreAdapter(k.storeService.OpenKVStore(ctx))
    store := prefix.NewStore(storeAdapter, types.KeyPrefix(types.CampaignKeyPrefix))
	iterator := storetypes.KVStorePrefixIterator(store, []byte{})

	defer iterator.Close()

	for ; iterator.Valid(); iterator.Next() {
		var val types.Campaign
		k.cdc.MustUnmarshal(iterator.Value(), &val)
        list = append(list, val)
	}

    return
}
