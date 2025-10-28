package keeper

import (
	"context"
	"errors"
	"fmt"

	"stablecoin-chain/x/vault/types"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) LockCollateral(ctx context.Context, msg *types.MsgLockCollateral) (*types.MsgLockCollateralResponse, error) {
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

	// Validate incoming coin
	if !msg.Amount.IsValid() {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidCoins, "invalid amount coin")
	}
	// ensure denom not empty and positive amount
	if msg.Amount.Denom == "" {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidCoins, "amount denom required")
	}
	if msg.Amount.Amount.IsZero() || msg.Amount.Amount.IsNegative() {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidCoins, "amount must be positive")
	}

	if vault.CollateralDenom != msg.Amount.Denom {
		return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidCoins, "expected denom %s, got %s", vault.CollateralDenom, msg.Amount.Denom)
	}

	if err := k.bankKeeper.SendCoinsFromAccountToModule(
		sdkCtx,
		creatorAddr,
		types.ModuleName,
		sdk.NewCoins(msg.Amount),
	); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to send coins from account to module")
	}

	updated := vault.Collateral.Add(msg.Amount)
	vault.Collateral = updated

	if err := k.Vault.Set(ctx, msg.VaultId, vault); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("collateral_locked",
			sdk.NewAttribute("vault_id", fmt.Sprintf("%d", msg.VaultId)),
			sdk.NewAttribute("creator", msg.Creator),
			sdk.NewAttribute("amount", msg.Amount.String()),
		),
	)

	return &types.MsgLockCollateralResponse{}, nil
}
