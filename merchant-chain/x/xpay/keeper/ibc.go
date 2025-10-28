package keeper

import (
	"errors"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	clienttypes "github.com/cosmos/ibc-go/v10/modules/core/02-client/types"

	"merchant-chain/x/xpay/types"
)

// SendPaymentPacket sends a payment IBC packet to the stablecoin chain
func (k *Keeper) SendPaymentPacket(
	ctx sdk.Context,
	sourcePort string,
	sourceChannel string,
	data types.PaymentPacketData,
) error {
	// --- Get the IBC Keeper dynamically ---
	// fmt.Printf(" ibcKeeperFn in SendPaymentPacker %t \n", k.ibcKeeperFn == nil)
	if k.ibcKeeperFn() == nil {
		return errors.New("ibc keeper is nil")
	}

	ibcKeeper := k.ibcKeeperFn()
	if ibcKeeper == nil {
		return types.ErrIBCKeeperNotFound
	}
	channelKeeper := ibcKeeper.ChannelKeeper
	//channelKeeper := k.ibcKeeper.ChannelKeeper
	bz, err := k.cdc.MarshalJSON(&data)
	if err != nil {
		return err
	}

	// Retrieve channel info
	channel, found := channelKeeper.GetChannel(ctx, sourcePort, sourceChannel)
	if !found {
		return types.ErrChannelNotFound
	}

	// Determine destination info
	destPort := channel.Counterparty.PortId
	destChannel := channel.Counterparty.ChannelId

	// Define timeout height and timestamp using the correct concrete type
	timeoutHeight := clienttypes.NewHeight(0, uint64(ctx.BlockHeight()+1000))
	timeoutTimestamp := uint64(ctx.BlockTime().Add(10 * time.Minute).UnixNano())
	seq, err := channelKeeper.SendPacket(ctx, sourcePort, sourceChannel, timeoutHeight, timeoutTimestamp, bz)
	if err != nil {
		return err
	}

	ctx.Logger().Info("IBC Payment packet sent",
		"source_port", sourcePort,
		"source_channel", sourceChannel,
		"dest_port", destPort,
		"dest_channel", destChannel,
		"sequence", seq,
	)

	return nil
}

func (k *Keeper) UpdatePaymentStatus(ctx sdk.Context, paymentID uint64, status types.Status, tx_hash string) error {
	payment, err := k.Payment.Get(ctx, paymentID)
	if err != nil {
		return types.ErrPaymentNotFound
	}

	payment.Status = status
	payment.TxHash = tx_hash

	if err := k.Payment.Set(ctx, paymentID, payment); err != nil {
		return err
	}

	ctx.Logger().Info("Payment status updated",
		"payment_id", paymentID,
		"new_status", status.String(),
	)

	return nil
}

func (k *Keeper) SetDefaultChannel(ctx sdk.Context, channelID string) error {
	return k.Channel.Set(ctx, channelID)
}
func (k *Keeper) GetDefaultChannel(ctx sdk.Context) (string, error) {
	return k.Channel.Get(ctx)
}
