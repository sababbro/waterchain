package types

import (
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var _ sdk.Msg = &MsgContribute{}

func NewMsgContribute(creator string, campaignId string, amount sdk.Coin) *MsgContribute {
  return &MsgContribute{
		Creator: creator,
    CampaignId: campaignId,
    Amount: amount,
	}
}

func (msg *MsgContribute) ValidateBasic() error {
  _, err := sdk.AccAddressFromBech32(msg.Creator)
  	if err != nil {
  		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
  	}
  return nil
}

