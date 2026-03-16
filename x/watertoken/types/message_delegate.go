package types

import (
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var _ sdk.Msg = &MsgDelegate{}

func NewMsgDelegate(creator string, validator string, amount sdk.Coin) *MsgDelegate {
  return &MsgDelegate{
		Creator: creator,
    Validator: validator,
    Amount: amount,
	}
}

func (msg *MsgDelegate) ValidateBasic() error {
  _, err := sdk.AccAddressFromBech32(msg.Creator)
  	if err != nil {
  		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
  	}
  return nil
}

