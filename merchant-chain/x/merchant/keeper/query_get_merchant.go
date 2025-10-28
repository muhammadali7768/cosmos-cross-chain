package keeper

import (
	"context"
	"errors"
	"fmt"
	"merchant-chain/x/merchant/types"

	"cosmossdk.io/collections"
	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (q queryServer) GetMerchant(ctx context.Context, req *types.QueryGetMerchantRequest) (*types.QueryGetMerchantResponse, error) {
	if req == nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "invalid request")
	}

	merchant, err := q.k.Merchant.Get(ctx, req.Id)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, errorsmod.Wrap(sdkerrors.ErrNotFound, fmt.Sprintf("merchant %d not found", req.Id))
		}
		return nil, errorsmod.Wrap(err, "failed to get merchant")
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.Logger().Info("🔍 QUERY DEBUG: Before JSON serialization",
		"merchant_id", merchant.Id,
		"status", merchant.Status,
		"status_string", merchant.Status.String(),
	)

	return &types.QueryGetMerchantResponse{
		Merchant: &merchant,
	}, nil
}
