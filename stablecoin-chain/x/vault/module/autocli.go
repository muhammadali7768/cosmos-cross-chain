package vault

import (
	autocliv1 "cosmossdk.io/api/cosmos/autocli/v1"

	"stablecoin-chain/x/vault/types"
)

// AutoCLIOptions enables CLI commands for the vault module
func (am AppModule) AutoCLIOptions() *autocliv1.ModuleOptions {
	return &autocliv1.ModuleOptions{
		Query: &autocliv1.ServiceCommandDescriptor{
			Service: types.Query_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "Params",
					Use:       "params",
					Short:     "Shows the parameters of the vault module",
				},
				{
					RpcMethod: "GetVault",
					Use:       "get-vault [id]",
					Short:     "Get a vault by id",
					Alias:     []string{"show-vault"},
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "id"},
					},
				},
				{
					RpcMethod: "ListVault",
					Use:       "list-vault",
					Short:     "List all vaults",
				},
				// this line is used by ignite scaffolding # autocli/query
			},
		},
		Tx: &autocliv1.ServiceCommandDescriptor{
			Service: types.Msg_serviceDesc.ServiceName,
			RpcCommandOptions: []*autocliv1.RpcCommandOptions{
				{
					RpcMethod: "UpdateParams",
					Skip:      true, // skip because only gov/authority can update
				},
				{
					RpcMethod: "CreateVault",
					Use:       "create-vault [collateral_denom]",
					Short:     "Create a new vault with collateral_denom",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "collateral_denom"},
					},
				},
				// If you kept LockCollateral / UnlockCollateral:
				{
					RpcMethod: "LockCollateral",
					Use:       "lock-collateral [vault-id] [amount]",
					Short:     "Lock collateral into a vault",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "vault_id"},
						{ProtoField: "amount"},
					},
				},
				{
					RpcMethod: "UnlockCollateral",
					Use:       "unlock-collateral [vault-id] [amount]",
					Short:     "Unlock collateral from a vault",
					PositionalArgs: []*autocliv1.PositionalArgDescriptor{
						{ProtoField: "vault_id"},
						{ProtoField: "amount"},
					},
				},
				// this line is used by ignite scaffolding # autocli/tx
			},
		},
	}
}
