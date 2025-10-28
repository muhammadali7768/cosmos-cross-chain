package keeper

import (
	"context"

	"merchant-chain/x/merchant/types"

	errorsmod "cosmossdk.io/errors"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (q queryServer) ListMerchants(ctx context.Context, req *types.QueryListMerchantsRequest) (*types.QueryListMerchantsResponse, error) {
	if req == nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "invalid request")
	}

	var merchants []*types.Merchant

	// Iterate over merchants collection
	err := q.k.Merchant.Walk(ctx, nil, func(key uint64, merchant types.Merchant) (stop bool, err error) {
		merchants = append(merchants, &merchant)
		return false, nil
	})
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to iterate merchants")
	}

	return &types.QueryListMerchantsResponse{
		Merchants: merchants,
	}, nil
}
