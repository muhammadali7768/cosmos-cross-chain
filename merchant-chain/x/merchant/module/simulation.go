package merchant

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	merchantsimulation "merchant-chain/x/merchant/simulation"
	"merchant-chain/x/merchant/types"
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	merchantGenesis := types.GenesisState{
		Params: types.DefaultParams(),
	}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&merchantGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)
	const (
		opWeightMsgRegisterMerchant          = "op_weight_msg_merchant"
		defaultWeightMsgRegisterMerchant int = 100
	)

	var weightMsgRegisterMerchant int
	simState.AppParams.GetOrGenerate(opWeightMsgRegisterMerchant, &weightMsgRegisterMerchant, nil,
		func(_ *rand.Rand) {
			weightMsgRegisterMerchant = defaultWeightMsgRegisterMerchant
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgRegisterMerchant,
		merchantsimulation.SimulateMsgRegisterMerchant(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgApproveMerchant          = "op_weight_msg_merchant"
		defaultWeightMsgApproveMerchant int = 100
	)

	var weightMsgApproveMerchant int
	simState.AppParams.GetOrGenerate(opWeightMsgApproveMerchant, &weightMsgApproveMerchant, nil,
		func(_ *rand.Rand) {
			weightMsgApproveMerchant = defaultWeightMsgApproveMerchant
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgApproveMerchant,
		merchantsimulation.SimulateMsgApproveMerchant(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgRejectMerchant          = "op_weight_msg_merchant"
		defaultWeightMsgRejectMerchant int = 100
	)

	var weightMsgRejectMerchant int
	simState.AppParams.GetOrGenerate(opWeightMsgRejectMerchant, &weightMsgRejectMerchant, nil,
		func(_ *rand.Rand) {
			weightMsgRejectMerchant = defaultWeightMsgRejectMerchant
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgRejectMerchant,
		merchantsimulation.SimulateMsgRejectMerchant(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))
	const (
		opWeightMsgAddAdmin          = "op_weight_msg_merchant"
		defaultWeightMsgAddAdmin int = 100
	)

	var weightMsgAddAdmin int
	simState.AppParams.GetOrGenerate(opWeightMsgAddAdmin, &weightMsgAddAdmin, nil,
		func(_ *rand.Rand) {
			weightMsgAddAdmin = defaultWeightMsgAddAdmin
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgAddAdmin,
		merchantsimulation.SimulateMsgAddAdmin(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{}
}
