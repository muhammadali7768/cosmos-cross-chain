package keeper

import (
	"context"

	"merchant-chain/x/merchant/types"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k msgServer) RegisterMerchant(ctx context.Context, msg *types.MsgRegisterMerchant) (*types.MsgRegisterMerchantResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(err, "invalid creator address")
	}

	if _, err := sdk.AccAddressFromBech32(msg.StablecoinAddress); err != nil {
		return nil, errorsmod.Wrap(err, "invalid stablecoin-chain address")
	}

	id, err := k.Keeper.MerchantCounter.Next(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to increment merchant counter")
	}

	merchant := types.Merchant{
		Id:                id,
		Creator:           msg.Creator,
		Name:              msg.Name,
		Website:           msg.Website,
		Address:           msg.Address,
		City:              msg.City,
		Country:           msg.Country,
		Status:            types.PENDING,
		StablecoinAddress: msg.StablecoinAddress,
	}

	// Save merchant in KV store
	if err := k.Keeper.Merchant.Set(ctx, id, merchant); err != nil {
		return nil, errorsmod.Wrap(err, "failed to store merchant")
	}

	return &types.MsgRegisterMerchantResponse{
		MerchantId: id,
	}, nil
}
