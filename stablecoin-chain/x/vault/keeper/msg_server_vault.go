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

func (k msgServer) CreateVault(ctx context.Context, msg *types.MsgCreateVault) (*types.MsgCreateVaultResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid address: %s", err))
	}

	nextId, err := k.VaultSeq.Next(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "failed to get next id")
	}

	var vault = types.Vault{
		Id:              nextId,
		Creator:         msg.Creator,
		CollateralDenom: msg.CollateralDenom,
		Collateral:      sdk.NewCoin(msg.CollateralDenom, math.ZeroInt()),
		Debts:           sdk.NewCoin("usct", math.ZeroInt()),
	}

	if err = k.Vault.Set(
		ctx,
		nextId,
		vault,
	); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to set vault")
	}

	return &types.MsgCreateVaultResponse{
		Id: vault.Id,
	}, nil
}

func (k msgServer) DeleteVault(ctx context.Context, msg *types.MsgDeleteVault) (*types.MsgDeleteVaultResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidAddress, fmt.Sprintf("invalid address: %s", err))
	}

	// Checks that the element exists
	val, err := k.Vault.Get(ctx, msg.Id)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, errorsmod.Wrap(sdkerrors.ErrKeyNotFound, fmt.Sprintf("key %d doesn't exist", msg.Id))
		}

		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to get vault")
	}

	// Checks if the msg creator is the same as the current owner
	if msg.Creator != val.Creator {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "incorrect owner")
	}

	if err := k.Vault.Remove(ctx, msg.Id); err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrLogic, "failed to delete vault")
	}

	return &types.MsgDeleteVaultResponse{}, nil
}

// GetVault retrieves a vault by ID
func (k Keeper) GetVault(ctx context.Context, id uint64) (types.Vault, error) {
	vault, err := k.Vault.Get(ctx, id)
	if err != nil {
		return types.Vault{}, err
	}
	return vault, nil
}

// SetVault updates a vault entry
func (k Keeper) SetVault(ctx context.Context, id uint64, vault types.Vault) error {
	return k.Vault.Set(ctx, id, vault)
}
