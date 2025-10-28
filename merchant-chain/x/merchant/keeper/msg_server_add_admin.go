package keeper

import (
	"context"

	"merchant-chain/x/merchant/types"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) AddAdmin(ctx context.Context, msg *types.MsgAddAdmin) (*types.MsgAddAdminResponse, error) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	params, err := k.Params.Get(sdkCtx)
	if err != nil {
		return nil, err
	}

	// Prevent duplicates
	for _, admin := range params.Admins {
		if admin == msg.NewAdminAddress {
			return nil, errorsmod.Wrapf(sdkerrors.ErrInvalidRequest, "address %s is already an admin", msg.NewAdminAddress)
		}
	}

	if len(params.Admins) == 0 {
		// First admin — allow bootstrap
		params.Admins = []string{msg.NewAdminAddress}
		params.DefaultAdmin = msg.NewAdminAddress
	} else {
		// Only existing admin can add others
		isAdmin, _ := k.IsAdmin(ctx, msg.Creator)
		if !isAdmin {
			return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "only admin can add new admin")
		}

		params.Admins = append(params.Admins, msg.NewAdminAddress)
	}

	if err := k.Params.Set(ctx, params); err != nil {
		return nil, err
	}

	return &types.MsgAddAdminResponse{}, nil
}
