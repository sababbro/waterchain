package crowdfunding

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	modulev1 "waterchain/api/waterchain/crowdfunding"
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
				{
			RpcMethod: "CampaignAll",
			Use: "list-campaign",
			Short: "List all campaign",
		},
		{
			RpcMethod: "Campaign",
			Use: "show-campaign [id]",
			Short: "Shows a campaign",
			PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "index"},},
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
			RpcMethod: "CreateCampaign",
			Use: "create-campaign [index] [projectId] [goal] [totalFunded] [status]",
			Short: "Create a new campaign",
			PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "index"}, {ProtoField: "projectId"}, {ProtoField: "goal"}, {ProtoField: "totalFunded"}, {ProtoField: "status"},},
		},
		{
			RpcMethod: "UpdateCampaign",
			Use: "update-campaign [index] [projectId] [goal] [totalFunded] [status]",
			Short: "Update campaign",
			PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "index"}, {ProtoField: "projectId"}, {ProtoField: "goal"}, {ProtoField: "totalFunded"}, {ProtoField: "status"},},
		},
		{
			RpcMethod: "DeleteCampaign",
			Use: "delete-campaign [index]",
			Short: "Delete campaign",
			PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "index"},},
		},
		{
			RpcMethod: "Contribute",
			Use: "contribute [campaign-id] [amount]",
			Short: "Send a contribute tx",
			PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "campaignId"}, {ProtoField: "amount"},},
		},
		// this line is used by ignite scaffolding # autocli/tx
			},
		},
	}
}
