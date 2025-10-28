package keeper

import (
	"context"

	"merchant-chain/x/xpay/types"

	errorsmod "cosmossdk.io/errors"
)

func (k msgServer) RefundPayment(ctx context.Context, msg *types.MsgRefundPayment) (*types.MsgRefundPaymentResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	// TODO: Handle the message

	return &types.MsgRefundPaymentResponse{}, nil
}
