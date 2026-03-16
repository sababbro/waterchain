package watertoken

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	modulev1 "waterchain/api/waterchain/watertoken"
)

// AutoCLIOptions implements the autocli.HasAutoCLIConfig interface.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: modulev1.Query_ServiceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Shows the parameters of the module",
				},
				// this line is used by ignite scaffolding # autocli/query
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service: modulev1.Msg_ServiceDesc.ServiceName,
			EnhanceCustomCommand: true, // only required if you want to use the custom command
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "UpdateParams",
					Skip:       true, // skipped because authority gated
				},
				{
			RpcMethod: "Mint",
			Use: "mint [amount]",
			Short: "Send a mint tx",
			PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "amount"},},
		},
		{
			RpcMethod: "Burn",
			Use: "burn [amount]",
			Short: "Send a burn tx",
			PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "amount"},},
		},
		{
			RpcMethod: "Transfer",
			Use: "transfer [receiver] [amount]",
			Short: "Send a transfer tx",
			PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "receiver"}, {ProtoField: "amount"},},
		},
		{
			RpcMethod: "Delegate",
			Use: "delegate [validator] [amount]",
			Short: "Send a delegate tx",
			PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "validator"}, {ProtoField: "amount"},},
		},
		{
			RpcMethod: "Stake",
			Use: "stake [amount] [validator-address]",
			Short: "Send a stake tx",
			PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "amount"}, {ProtoField: "validatorAddress"},},
		},
		// this line is used by ignite scaffolding # autocli/tx
			},
		},
	}
}
