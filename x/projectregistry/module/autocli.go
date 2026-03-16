package projectregistry

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	modulev1 "waterchain/api/waterchain/projectregistry"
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
			RpcMethod: "ProjectAll",
			Use: "list-project",
			Short: "List all project",
		},
		{
			RpcMethod: "Project",
			Use: "show-project [id]",
			Short: "Shows a project by id",
			PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}},
		},
		{
					RpcMethod: "ListProjects",
					Use: "list-projects",
					Short: "Query list-projects",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{},
				},

				{
					RpcMethod: "ShowProject",
					Use: "show-project [id]",
					Short: "Query show-project",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"},},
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
			RpcMethod: "CreateProject",
			Use: "create-project [name] [location] [funding-goal] [water-capacity] [people-served]",
			Short: "Send a create-project tx",
			PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "name"}, {ProtoField: "location"}, {ProtoField: "fundingGoal"}, {ProtoField: "waterCapacity"}, {ProtoField: "peopleServed"},},
		},
		// this line is used by ignite scaffolding # autocli/tx
			},
		},
	}
}