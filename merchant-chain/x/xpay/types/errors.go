package types

// DONTCOVER

import (
	"cosmossdk.io/errors"
)

// x/xpay module sentinel errors
var (
	ErrInvalidSigner        = errors.Register(ModuleName, 1100, "expected gov account as only signer for proposal message")
	ErrInvalidPacketTimeout = errors.Register(ModuleName, 1500, "invalid packet timeout")
	ErrInvalidVersion       = errors.Register(ModuleName, 1501, "invalid version")

	ErrIBCKeeperNotFound    = errors.Register(ModuleName, 1200, "IBC keeper not available")
	ErrChannelNotFound      = errors.Register(ModuleName, 1201, "IBC channel not found")
	ErrSequenceSendNotFound = errors.Register(ModuleName, 1202, "IBC send sequence not found")
	ErrPaymentNotFound      = errors.Register(ModuleName, 1203, "payment not found")
)
