package keeper

import (
	"context"
	"fmt"

	"merchant-chain/x/merchant/types"

	errorsmod "cosmossdk.io/errors"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) ApproveMerchant(ctx context.Context, msg *types.MsgApproveMerchant) (*types.MsgApproveMerchantResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	isAdmin, err := k.Keeper.IsAdmin(ctx, msg.Creator)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to check admin status")
	}
	if !isAdmin {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "only admin can approve merchants")
	}

	merchant, err := k.Merchant.Get(ctx, msg.Id)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrNotFound, fmt.Sprintf("merchant %d not found", msg.Id))
	}

	merchant.Status = types.VERIFIED
	k.Merchant.Set(ctx, msg.Id, merchant)
	return &types.MsgApproveMerchantResponse{}, nil
}
