package merchant

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"merchant-chain/x/merchant/types"
)

// AutoCLIOptions implements the autocli.HasAutoCLIConfig interface.
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Shows the parameters of the module",
				},
				{
					RpcMethod:      "ListMerchants",
					Use:            "list-merchants ",
					Short:          "Query list-merchants",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{},
				},

				{
					RpcMethod:      "GetMerchant",
					Use:            "get-merchant [id]",
					Short:          "Query get-merchant",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}},
				},

				// this line is used by ignite scaffolding # autocli/query
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service:              types.Msg_serviceDesc.ServiceName,
			EnhanceCustomCommand: true, // only required if you want to use the custom command
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "UpdateParams",
					Skip:      true, // skipped because authority gated
				},
				{
					RpcMethod:      "RegisterMerchant",
					Use:            "register-merchant [name] [website] [address] [city] [country] [stablecoin_address]",
					Short:          "Send a register-merchant tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "name"}, {ProtoField: "website"}, {ProtoField: "address"}, {ProtoField: "city"}, {ProtoField: "country"}, {ProtoField: "stablecoin_address"}},
				},
				{
					RpcMethod:      "ApproveMerchant",
					Use:            "approve-merchant [id]",
					Short:          "Send a approve-merchant tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}},
				},
				{
					RpcMethod:      "RejectMerchant",
					Use:            "reject-merchant [id] [reason]",
					Short:          "Send a reject-merchant tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "id"}, {ProtoField: "reason"}},
				},
				{
					RpcMethod:      "AddAdmin",
					Use:            "add-admin [new-admin-address]",
					Short:          "Send a add-admin tx",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{{ProtoField: "new_admin_address"}},
				},
				// this line is used by ignite scaffolding # autocli/tx
			},
		},
	}
}
