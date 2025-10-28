package simulation

import (
	"math/rand"

	"stablecoin-chain/x/vault/keeper"
	"stablecoin-chain/x/vault/types"

	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client"
	sdk "github.com/cosmos/cosmos-sdk/types"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
)

func SimulateMsgUnlockCollateral(
	ak types.AuthKeeper,
	bk bankkeeper.Keeper,
	k keeper.Keeper,
	txGen client.TxConfig,
) simtypes.Operation {
	return func(r *rand.Rand, app *baseapp.BaseApp, ctx sdk.Context, accs []simtypes.Account, chainID string,
	) (simtypes.OperationMsg, []simtypes.FutureOperation, error) {
		simAccount, _ := simtypes.RandomAcc(r, accs)
		msg := &types.MsgUnlockCollateral{
			Creator: simAccount.Address.String(),
		}

		// TODO: Handle the UnlockCollateral simulation

		return simtypes.NoOpMsg(types.ModuleName, sdk.MsgTypeURL(msg), "UnlockCollateral simulation not implemented"), nil, nil
	}
}
