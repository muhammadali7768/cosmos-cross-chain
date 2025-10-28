package vault

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	"stablecoin-chain/testutil/sample"
	vaultsimulation "stablecoin-chain/x/vault/simulation"
	"stablecoin-chain/x/vault/types"
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	vaultGenesis := types.GenesisState{
		Params:    types.DefaultParams(),
		VaultList: []types.Vault{{Id: 0, Creator: sample.AccAddress()}, {Id: 1, Creator: sample.AccAddress()}}, VaultCount: 2,
	}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&vaultGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)
	const (
		opWeightMsgLockCollateral          = "op_weight_msg_vault"
		defaultWeightMsgLockCollateral int = 100
	)

	var weightMsgLockCollateral int
	simState.AppParams.GetOrGenerate(opWeightMsgLockCollateral, &weightMsgLockCollateral, nil,
		func(_ *rand.Rand) {
			weightMsgLockCollateral = defaultWeightMsgLockCollateral
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgLockCollateral,
		vaultsimulation.SimulateMsgLockCollateral(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgUnlockCollateral          = "op_weight_msg_vault"
		defaultWeightMsgUnlockCollateral int = 100
	)

	var weightMsgUnlockCollateral int
	simState.AppParams.GetOrGenerate(opWeightMsgUnlockCollateral, &weightMsgUnlockCollateral, nil,
		func(_ *rand.Rand) {
			weightMsgUnlockCollateral = defaultWeightMsgUnlockCollateral
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgUnlockCollateral,
		vaultsimulation.SimulateMsgUnlockCollateral(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgCreateVault          = "op_weight_msg_vault"
		defaultWeightMsgCreateVault int = 100
	)

	var weightMsgCreateVault int
	simState.AppParams.GetOrGenerate(opWeightMsgCreateVault, &weightMsgCreateVault, nil,
		func(_ *rand.Rand) {
			weightMsgCreateVault = defaultWeightMsgCreateVault
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgCreateVault,
		vaultsimulation.SimulateMsgCreateVault(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))

	const (
		opWeightMsgDeleteVault          = "op_weight_msg_vault"
		defaultWeightMsgDeleteVault int = 100
	)

	var weightMsgDeleteVault int
	simState.AppParams.GetOrGenerate(opWeightMsgDeleteVault, &weightMsgDeleteVault, nil,
		func(_ *rand.Rand) {
			weightMsgDeleteVault = defaultWeightMsgDeleteVault
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgDeleteVault,
		vaultsimulation.SimulateMsgDeleteVault(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{}
}
