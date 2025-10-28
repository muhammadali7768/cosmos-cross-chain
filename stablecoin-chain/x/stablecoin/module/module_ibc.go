package stablecoin

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"

	errorsmod "cosmossdk.io/errors"

	"stablecoin-chain/x/stablecoin/keeper"
	"stablecoin-chain/x/stablecoin/types"

	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	channeltypes "github.com/cosmos/ibc-go/v10/modules/core/04-channel/types"
	ibcexported "github.com/cosmos/ibc-go/v10/modules/core/exported"
)

// IBCModule implements the ICS26 interface for interchain accounts host chains
type IBCModule struct {
	cdc    codec.Codec
	keeper keeper.Keeper
}

// NewIBCModule creates a new IBCModule given the associated keeper
func NewIBCModule(cdc codec.Codec, k keeper.Keeper) IBCModule {
	return IBCModule{
		cdc:    cdc,
		keeper: k,
	}
}

// OnChanOpenInit implements the IBCModule interface
func (im IBCModule) OnChanOpenInit(
	ctx sdk.Context,
	order channeltypes.Order,
	connectionHops []string,
	portID string,
	channelID string,
	counterparty channeltypes.Counterparty,
	version string,
) (string, error) {
	if version != types.Version {
		return "", errorsmod.Wrapf(types.ErrInvalidVersion, "got %s, expected %s", version, types.Version)
	}

	return version, nil
}

// OnChanOpenTry implements the IBCModule interface
func (im IBCModule) OnChanOpenTry(
	ctx sdk.Context,
	order channeltypes.Order,
	connectionHops []string,
	portID,
	channelID string,
	counterparty channeltypes.Counterparty,
	counterpartyVersion string,
) (string, error) {
	if counterpartyVersion != types.Version {
		return "", errorsmod.Wrapf(types.ErrInvalidVersion, "invalid counterparty version: got: %s, expected %s", counterpartyVersion, types.Version)
	}

	return counterpartyVersion, nil
}

// OnChanOpenAck implements the IBCModule interface
func (im IBCModule) OnChanOpenAck(
	ctx sdk.Context,
	portID,
	channelID,
	counterpartyChannelID,
	counterpartyVersion string,
) error {
	if counterpartyVersion != types.Version {
		return errorsmod.Wrapf(types.ErrInvalidVersion, "invalid counterparty version: %s, expected %s", counterpartyVersion, types.Version)
	}
	return nil
}

// OnChanOpenConfirm implements the IBCModule interface
func (im IBCModule) OnChanOpenConfirm(
	ctx sdk.Context,
	portID,
	channelID string,
) error {
	return nil
}

// OnChanCloseInit implements the IBCModule interface
func (im IBCModule) OnChanCloseInit(
	ctx sdk.Context,
	portID,
	channelID string,
) error {
	// Disallow user-initiated channel closing for channels
	return errorsmod.Wrap(sdkerrors.ErrInvalidRequest, "user cannot close channel")
}

// OnChanCloseConfirm implements the IBCModule interface
func (im IBCModule) OnChanCloseConfirm(
	ctx sdk.Context,
	portID,
	channelID string,
) error {
	return nil
}

// OnRecvPacket implements the IBCModule interface
// func (im IBCModule) OnRecvPacket(
// 	ctx sdk.Context,
// 	channelVersion string,
// 	modulePacket channeltypes.Packet,
// 	relayer sdk.AccAddress,
// ) ibcexported.Acknowledgement {
// 	var ack channeltypes.Acknowledgement

// 	var modulePacketData types.StablecoinPacketData
// 	if err := modulePacketData.Unmarshal(modulePacket.GetData()); err != nil {
// 		return channeltypes.NewErrorAcknowledgement(errorsmod.Wrapf(sdkerrors.ErrUnknownRequest, "cannot unmarshal packet data: %s", err.Error()))
// 	}

// 	// Dispatch packet
// 	switch packet := modulePacketData.Packet.(type) {
// 	default:
// 		err := fmt.Errorf("unrecognized %s packet type: %T", types.ModuleName, packet)
// 		return channeltypes.NewErrorAcknowledgement(err)
// 	}

//		// NOTE: acknowledgement will be written synchronously during IBC handler execution.
//		return ack
//	}
//
// OnRecvPacket (called automatically)
func (im IBCModule) OnRecvPacket(
	ctx sdk.Context,
	channelVersion string,
	packet channeltypes.Packet,
	relayer sdk.AccAddress,
) ibcexported.Acknowledgement {
	var data types.PaymentPacketData

	// Decode JSON packet data
	if err := im.cdc.UnmarshalJSON(packet.GetData(), &data); err != nil {
		errAck := channeltypes.NewErrorAcknowledgement(
			fmt.Errorf("failed to unmarshal PaymentPacketData: %w", err),
		)
		return errAck
	}

	ctx.Logger().Info("Received IBC PaymentPacket on stablecoin-chain",
		"merchant", data.MerchantId,
		"payer", data.Payer,
		"amount", data.Amount.String(),
	)

	// --- Execute core business logic:  transfer stablecoins ---
	if err := im.keeper.Transfer(ctx, data.Payer, data.StablecoinAddress, data.Amount); err != nil {
		// Business-level failure -> still return structured result with success=false
		ack := types.PaymentAck{
			PaymentId:    data.PaymentId,
			Success:      false,
			ErrorMessage: err.Error(),
		}
		ackBytes, _ := json.Marshal(&ack)
		return channeltypes.NewResultAcknowledgement(ackBytes)
	}

	// Generate a unique reference using block height, timestamp, and packet sequence
	blockRef := fmt.Sprintf("%d-%d-%d",
		ctx.BlockHeight(),
		packet.GetSequence(),
		ctx.BlockTime().Unix(),
	)

	// Optional: Create a hash of the reference for consistency
	refHash := fmt.Sprintf("%X", sha256.Sum256([]byte(blockRef)))

	ack := types.PaymentAck{
		PaymentId: data.PaymentId,
		TxHash:    refHash,
		Success:   true,
	}
	ackBytes, err := json.Marshal(&ack)
	if err != nil {
		return channeltypes.NewErrorAcknowledgement(fmt.Errorf("failed to marshal ack: %w", err))
	}

	return channeltypes.NewResultAcknowledgement(ackBytes)
}

// OnAcknowledgementPacket implements the IBCModule interface
func (im IBCModule) OnAcknowledgementPacket(
	ctx sdk.Context,
	channelVersion string,
	modulePacket channeltypes.Packet,
	acknowledgement []byte,
	relayer sdk.AccAddress,
) error {
	var ack channeltypes.Acknowledgement
	if err := im.cdc.UnmarshalJSON(acknowledgement, &ack); err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrUnknownRequest, "cannot unmarshal packet acknowledgement: %v", err)
	}

	var modulePacketData types.StablecoinPacketData
	if err := modulePacketData.Unmarshal(modulePacket.GetData()); err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrUnknownRequest, "cannot unmarshal packet data: %s", err.Error())
	}

	//var eventType string

	// Dispatch packet
	// switch packet := modulePacketData.Packet.(type) {
	// default:
	// 	errMsg := fmt.Sprintf("unrecognized %s packet type: %T", types.ModuleName, packet)
	// 	return errorsmod.Wrap(sdkerrors.ErrUnknownRequest, errMsg)
	// }

	// ctx.EventManager().EmitEvent(
	// 	sdk.NewEvent(
	// 		eventType,
	// 		sdk.NewAttribute(types.AttributeKeyAck, fmt.Sprintf("%v", ack)),
	// 	),
	// )

	// switch resp := ack.Response.(type) {
	// case *channeltypes.Acknowledgement_Result:
	// 	ctx.EventManager().EmitEvent(
	// 		sdk.NewEvent(
	// 			eventType,
	// 			sdk.NewAttribute(types.AttributeKeyAckSuccess, string(resp.Result)),
	// 		),
	// 	)
	// case *channeltypes.Acknowledgement_Error:
	// 	ctx.EventManager().EmitEvent(
	// 		sdk.NewEvent(
	// 			eventType,
	// 			sdk.NewAttribute(types.AttributeKeyAckError, resp.Error),
	// 		),
	// 	)
	// }

	return nil
}

// OnTimeoutPacket implements the IBCModule interface
func (im IBCModule) OnTimeoutPacket(
	ctx sdk.Context,
	channelVersion string,
	modulePacket channeltypes.Packet,
	relayer sdk.AccAddress,
) error {
	var modulePacketData types.StablecoinPacketData
	if err := modulePacketData.Unmarshal(modulePacket.GetData()); err != nil {
		return errorsmod.Wrapf(sdkerrors.ErrUnknownRequest, "cannot unmarshal packet data: %s", err.Error())
	}

	// Dispatch packet
	// switch packet := modulePacketData.Packet.(type) {
	// default:
	// 	errMsg := fmt.Sprintf("unrecognized %s packet type: %T", types.ModuleName, packet)
	// 	return errorsmod.Wrap(sdkerrors.ErrUnknownRequest, errMsg)
	// }

	return nil
}
