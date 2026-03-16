package types

import (
	"context"

	
	sdk "github.com/cosmos/cosmos-sdk/types"
	
)


    
        type WatertokenKeeper interface {
        	// TODO Add methods imported from watertoken should be defined here
	IsWatertokenKeeper() bool
        }
    

    
        type ProjectregistryKeeper interface {
        	// TODO Add methods imported from projectregistry should be defined here
	IsProjectregistryKeeper() bool
        }
    


// AccountKeeper defines the expected interface for the Account module.
type AccountKeeper interface {
    GetAccount(context.Context, sdk.AccAddress) sdk.AccountI // only used for simulation
    // Methods imported from account should be defined here
}

// BankKeeper defines the expected interface for the Bank module.
type BankKeeper interface {
	SpendableCoins(context.Context, sdk.AccAddress) sdk.Coins
	SendCoinsFromAccountToModule(ctx context.Context, senderAddr sdk.AccAddress, recipientModule string, amt sdk.Coins) error
}

// ParamSubspace defines the expected Subspace interface for parameters.
type ParamSubspace interface {
	Get(context.Context, []byte, interface{})
	Set(context.Context, []byte, interface{})
}
