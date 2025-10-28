package xpay

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	xpaysimulation "merchant-chain/x/xpay/simulation"
	"merchant-chain/x/xpay/types"
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	xpayGenesis := types.GenesisState{
		Params: types.DefaultParams(),
		PortId: types.PortID,
	}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&xpayGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)
	const (
		opWeightMsgCheckIbc          = "op_weight_msg_xpay"
		defaultWeightMsgCheckIbc int = 100
	)

	var weightMsgCheckIbc int
	simState.AppParams.GetOrGenerate(opWeightMsgCheckIbc, &weightMsgCheckIbc, nil,
		func(_ *rand.Rand) {
			weightMsgCheckIbc = defaultWeightMsgCheckIbc
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgCheckIbc,
		xpaysimulation.SimulateMsgCheckIbc(am.authKeeper, am.bankKeeper, *am.keeper, simState.TxConfig),
	))

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{}
}
