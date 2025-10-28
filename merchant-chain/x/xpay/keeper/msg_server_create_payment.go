package keeper

import (
	"context"
	"fmt"

	merchanttypes "merchant-chain/x/merchant/types"
	"merchant-chain/x/xpay/types"

	errorsmod "cosmossdk.io/errors"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

func (k msgServer) CreatePayment(ctx context.Context, msg *types.MsgCreatePayment) (*types.MsgCreatePaymentResponse, error) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	// Validate payer address
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(err, "invalid creator address")
	}

	// Validate merchant
	merchant, err := k.merchantKeeper.GetMerchant(sdkCtx, msg.MerchantId)
	if err != nil {
		return nil, errorsmod.Wrap(sdkerrors.ErrNotFound, "merchant not found")
	}
	if merchant.Status != merchanttypes.VERIFIED {
		return nil, errorsmod.Wrap(sdkerrors.ErrUnauthorized, "merchant not verified")
	}

	// Validate amount
	if !msg.Amount.IsValid() || msg.Amount.IsZero() {
		return nil, errorsmod.Wrap(sdkerrors.ErrInvalidCoins, "invalid payment amount")
	}

	// Generate payment ID
	paymentId, err := k.PaymentCounter.Next(ctx)
	if err != nil {
		return nil, errorsmod.Wrap(err, "failed to generate payment ID")
	}

	// Create pending payment
	payment := types.Payment{
		Id:         paymentId,
		MerchantId: merchant.Id,
		Payer:      msg.Payer,
		Amount:     msg.Amount,
		CreatedAt:  sdkCtx.BlockTime().Unix(),
		Status:     types.PENDING,
	}
	if err := k.Keeper.Payment.Set(ctx, paymentId, payment); err != nil {
		return nil, errorsmod.Wrap(err, "failed to store payment")
	}

	sdkCtx.Logger().Info("Payment created (pending IBC)",
		"payment_id", paymentId,
		"merchant_id", merchant.Id,
		"payer", msg.Payer,
		"amount", msg.Amount,
	)

	// IBC Packet Preparation
	packetData := types.PaymentPacketData{
		PaymentId:         paymentId,
		Payer:             msg.Payer,
		MerchantId:        merchant.Id,
		StablecoinAddress: merchant.StablecoinAddress,
		Amount:            msg.Amount,
	}

	sourcePort := types.PortID
	sourceChannel, err := k.GetDefaultChannel(sdkCtx)

	if err != nil || sourceChannel == "" {
		// return nil, errorsmod.Wrap(err, "no default IBC channel set for payment module")
		sourceChannel = "channel-0"
	}

	fmt.Printf(" ibcKeeperFn in CreatePayment %t \n", k.ibcKeeperFn == nil)
	if err := k.SendPaymentPacket(sdkCtx, sourcePort, sourceChannel, packetData); err != nil {
		payment.Status = types.FAILED
		_ = k.Payment.Set(ctx, paymentId, payment)
		return nil, errorsmod.Wrap(err, "failed to send IBC payment packet")
	}

	return &types.MsgCreatePaymentResponse{PaymentId: paymentId}, nil
}
