package types

import (
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var _ sdk.Msg = &MsgCreateProject{}

func NewMsgCreateProject(creator string, name string, location string, fundingGoal uint64, waterCapacity uint64, peopleServed uint64) *MsgCreateProject {
  return &MsgCreateProject{
		Creator: creator,
    Name: name,
    Location: location,
    FundingGoal: fundingGoal,
    WaterCapacity: waterCapacity,
    PeopleServed: peopleServed,
	}
}

func (msg *MsgCreateProject) ValidateBasic() error {
  _, err := sdk.AccAddressFromBech32(msg.Creator)
  	if err != nil {
  		return errorsmod.Wrapf(sdkerrors.ErrInvalidAddress, "invalid creator address (%s)", err)
  	}
  return nil
}

