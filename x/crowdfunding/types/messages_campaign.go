package types

import (
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var _ sdk.Msg = &MsgCreateCampaign{}

func NewMsgCreateCampaign(
    creator string,
    index string,
    projectId string,
    goal sdk.Coin,
    totalFunded sdk.Coin,
    status string,
    
) *MsgCreateCampaign {
  return &MsgCreateCampaign{
		Creator : creator,
		Index: index,
		ProjectId: projectId,
        Goal: goal,
        TotalFunded: totalFunded,
        Status: status,
        
	}
}

func (msg *MsgCreateCampaign) ValidateBasic() error {
  _, err := sdk.AccAddressFromBech32(msg.Creator)
  	if err != nil {
  		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
  	}
  return nil
}

var _ sdk.Msg = &MsgUpdateCampaign{}

func NewMsgUpdateCampaign(
    creator string,
    index string,
    projectId string,
    goal sdk.Coin,
    totalFunded sdk.Coin,
    status string,
    
) *MsgUpdateCampaign {
  return &MsgUpdateCampaign{
		Creator: creator,
        Index: index,
        ProjectId: projectId,
        Goal: goal,
        TotalFunded: totalFunded,
        Status: status,
        
	}
}

func (msg *MsgUpdateCampaign) ValidateBasic() error {
  _, err := sdk.AccAddressFromBech32(msg.Creator)
  if err != nil {
    return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
  }
   return nil
}

var _ sdk.Msg = &MsgDeleteCampaign{}

func NewMsgDeleteCampaign(
    creator string,
    index string,
    
) *MsgDeleteCampaign {
  return &MsgDeleteCampaign{
		Creator: creator,
		Index: index,
        
	}
}

func (msg *MsgDeleteCampaign) ValidateBasic() error {
  _, err := sdk.AccAddressFromBech32(msg.Creator)
  if err != nil {
    return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
  }
  return nil
}
