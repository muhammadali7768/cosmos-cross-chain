package keeper

import (
	"context"

	"stablecoin-chain/x/stablecoin/types"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) MintStablecoin(ctx context.Context, msg *types.MsgMintStablecoin) (*types.MsgMintStablecoinResponse, error) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	vault, err := k.vaultKeeper.GetVault(ctx, msg.VaultId)
	if err != nil {
		return nil, errorsmod.Wrap(err, "vault not found")
	}

	if vault.Creator != msg.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "not your vault")
	}

	// check collateralization (simple example: collateral >= debt + amount)
	if vault.Collateral.Amount.LT(vault.Debts.Amount.Add(msg.Amount.Amount)) {
		return nil, errorsmod.Wrap(sdkerrors.ErrInsufficientFunds, "not enough collateral backing")
	}

	// Mint stablecoin
	if err := k.bankKeeper.MintCoins(sdkCtx, types.ModuleName, sdk.NewCoins(msg.Amount)); err != nil {
		return nil, err
	}

	creatorAddr, _ := sdk.AccAddressFromBech32(msg.Creator)
	if err := k.bankKeeper.SendCoinsFromModuleToAccount(sdkCtx, types.ModuleName, creatorAddr, sdk.NewCoins(msg.Amount)); err != nil {
		return nil, err
	}

	// Update vault debt
	vault.Debts = vault.Debts.Add(msg.Amount)
	if err := k.vaultKeeper.SetVault(ctx, msg.VaultId, vault); err != nil {
		return nil, err
	}

	return &types.MsgMintStablecoinResponse{}, nil
}
