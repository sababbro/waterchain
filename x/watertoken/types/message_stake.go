package types

import (
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var _ sdk.Msg = &MsgStake{}

func NewMsgStake(creator string, amount sdk.Coin, validatorAddress string) *MsgStake {
  return &MsgStake{
		Creator: creator,
    Amount: amount,
    ValidatorAddress: validatorAddress,
	}
}

func (msg *MsgStake) ValidateBasic() error {
  _, err := sdk.AccAddressFromBech32(msg.Creator)
  	if err != nil {
  		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
  	}
  return nil
}

