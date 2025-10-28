package keeper

import (
	"context"
	"errors"
	"fmt"

	"stablecoin-chain/x/vault/types"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) UnlockCollateral(ctx context.Context, msg *types.MsgUnlockCollateral) (*types.MsgUnlockCollateralResponse, error) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	creatorAddr, err := k.addressCodec.StringToBytes(msg.Creator)
	if err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	vault, err := k.Vault.Get(ctx, msg.VaultId)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, fmt.Sprintf("key %d doesn't exist", msg.VaultId))
		}

		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to get vault")
	}

	if vault.Creator != msg.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "not your vault")
	}

	// Check if vault has no debts
	var ErrVaultHasDebt = errorsmod.Register(types.ModuleName, 1201, "vault has uncleared debts")
	if vault.Debts.Amount.GT(math.ZeroInt()) {
		return nil, errorsmod.Wrap(ErrVaultHasDebt, "cannot unlock collateral while debt exists")
	}

	// Check if vault has enough collateral
	if vault.Collateral.Denom == "" || vault.Collateral.Amount.LT(msg.Amount.Amount) {
		return nil, errorsmod.Wrap(sdkerrors.ErrInsufficientFunds, "not enough collateral to unlock")
	}

	if vault.Collateral.Denom != msg.Amount.Denom {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidCoins, "collateral denom mismatch")
	}

	if err := k.bankKeeper.SendCoinsFromModuleToAccount(
		sdkCtx,
		types.ModuleName,
		creatorAddr,
		sdk.NewCoins(msg.Amount),
	); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to send coins from module to account")
	}

	// Update vault collateral
	newAmt := vault.Collateral.Amount.Sub(msg.Amount.Amount)
	vault.Collateral = sdk.NewCoin(vault.Collateral.Denom, newAmt)
	if err := k.Vault.Set(ctx, msg.VaultId, vault); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("collateral_unlocked",
			sdk.NewAttribute("vault_id", fmt.Sprintf("%d", msg.VaultId)),
			sdk.NewAttribute("creator", msg.Creator),
			sdk.NewAttribute("amount", msg.Amount.String()),
		),
	)

	return &types.MsgUnlockCollateralResponse{}, nil
}
