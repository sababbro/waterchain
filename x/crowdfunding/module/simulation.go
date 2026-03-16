package crowdfunding

import (
	"math/rand"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	"waterchain/testutil/sample"
	crowdfundingsimulation "waterchain/x/crowdfunding/simulation"
	"waterchain/x/crowdfunding/types"
)

// avoid unused import issue
var (
	_ = crowdfundingsimulation.FindAccount
	_ = rand.Rand{}
	_ = sample.AccAddress
	_ = sdk.AccAddress{}
	_ = simulation.MsgEntryKind
)

const (
    opWeightMsgCreateCampaign = "op_weight_msg_campaign"
	// TODO: Determine the simulation weight value
	defaultWeightMsgCreateCampaign int = 100

	opWeightMsgUpdateCampaign = "op_weight_msg_campaign"
	// TODO: Determine the simulation weight value
	defaultWeightMsgUpdateCampaign int = 100

	opWeightMsgDeleteCampaign = "op_weight_msg_campaign"
	// TODO: Determine the simulation weight value
	defaultWeightMsgDeleteCampaign int = 100

	opWeightMsgContribute = "op_weight_msg_contribute"
	// TODO: Determine the simulation weight value
	defaultWeightMsgContribute int = 100

	// this line is used by starport scaffolding # simapp/module/const
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	crowdfundingGenesis := types.GenesisState{
		Params:	types.DefaultParams(),
		CampaignList: []types.Campaign{
		{
			Creator: sample.AccAddress(),
Index: "0",
},
		{
			Creator: sample.AccAddress(),
Index: "1",
},
	},
	// this line is used by starport scaffolding # simapp/module/genesisState
	}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&crowdfundingGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)

	var weightMsgCreateCampaign int
	simState.AppParams.GetOrGenerate(opWeightMsgCreateCampaign, &weightMsgCreateCampaign, nil,
		func(_ *rand.Rand) {
			weightMsgCreateCampaign = defaultWeightMsgCreateCampaign
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgCreateCampaign,
		crowdfundingsimulation.SimulateMsgCreateCampaign(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgUpdateCampaign int
	simState.AppParams.GetOrGenerate(opWeightMsgUpdateCampaign, &weightMsgUpdateCampaign, nil,
		func(_ *rand.Rand) {
			weightMsgUpdateCampaign = defaultWeightMsgUpdateCampaign
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgUpdateCampaign,
		crowdfundingsimulation.SimulateMsgUpdateCampaign(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgDeleteCampaign int
	simState.AppParams.GetOrGenerate(opWeightMsgDeleteCampaign, &weightMsgDeleteCampaign, nil,
		func(_ *rand.Rand) {
			weightMsgDeleteCampaign = defaultWeightMsgDeleteCampaign
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgDeleteCampaign,
		crowdfundingsimulation.SimulateMsgDeleteCampaign(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	var weightMsgContribute int
	simState.AppParams.GetOrGenerate(opWeightMsgContribute, &weightMsgContribute, nil,
		func(_ *rand.Rand) {
			weightMsgContribute = defaultWeightMsgContribute
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgContribute,
		crowdfundingsimulation.SimulateMsgContribute(am.accountKeeper, am.bankKeeper, am.keeper),
	))

	// this line is used by starport scaffolding # simapp/module/operation

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{
	    simulation.NewWeightedProposalMsg(
	opWeightMsgCreateCampaign,
	defaultWeightMsgCreateCampaign,
	func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
		crowdfundingsimulation.SimulateMsgCreateCampaign(am.accountKeeper, am.bankKeeper, am.keeper)
		return nil
	},
),
simulation.NewWeightedProposalMsg(
	opWeightMsgUpdateCampaign,
	defaultWeightMsgUpdateCampaign,
	func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
		crowdfundingsimulation.SimulateMsgUpdateCampaign(am.accountKeeper, am.bankKeeper, am.keeper)
		return nil
	},
),
simulation.NewWeightedProposalMsg(
	opWeightMsgDeleteCampaign,
	defaultWeightMsgDeleteCampaign,
	func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
		crowdfundingsimulation.SimulateMsgDeleteCampaign(am.accountKeeper, am.bankKeeper, am.keeper)
		return nil
	},
),
simulation.NewWeightedProposalMsg(
	opWeightMsgContribute,
	defaultWeightMsgContribute,
	func(r *rand.Rand, ctx sdk.Context, accs []simtypes.Account) sdk.Msg {
		crowdfundingsimulation.SimulateMsgContribute(am.accountKeeper, am.bankKeeper, am.keeper)
		return nil
	},
),
// this line is used by starport scaffolding # simapp/module/OpMsg
	}
}
