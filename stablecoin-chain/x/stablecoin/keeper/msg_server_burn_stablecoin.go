package keeper

import (
	"context"

	"stablecoin-chain/x/stablecoin/types"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) BurnStablecoin(ctx context.Context, msg *types.MsgBurnStablecoin) (*types.MsgBurnStablecoinResponse, error) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	vault, err := k.vaultKeeper.GetVault(ctx, msg.VaultId)
	if err != nil {
		return nil, errorsmod.Wrap(err, "vault not found")
	}

	if vault.Creator != msg.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "not your vault")
	}

	// Transfer stablecoin from user to module
	creatorAddr, _ := sdk.AccAddressFromBech32(msg.Creator)
	if err := k.bankKeeper.SendCoinsFromAccountToModule(sdkCtx, creatorAddr, types.ModuleName, sdk.NewCoins(msg.Amount)); err != nil {
		return nil, err
	}

	// Burn it
	if err := k.bankKeeper.BurnCoins(sdkCtx, types.ModuleName, sdk.NewCoins(msg.Amount)); err != nil {
		return nil, err
	}

	// Decrease vault debt
	vault.Debts = vault.Debts.Sub(msg.Amount)
	if err := k.vaultKeeper.SetVault(ctx, msg.VaultId, vault); err != nil {
		return nil, err
	}

	return &types.MsgBurnStablecoinResponse{}, nil
}
