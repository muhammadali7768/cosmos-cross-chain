package types

import (
	"context"

	vaulttypes "stablecoin-chain/x/vault/types"

	"cosmossdk.io/core/address"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// AuthKeeper defines the expected interface for the Auth module.
type AuthKeeper interface {
	AddressCodec() address.Codec
	GetAccount(context.Context, sdk.AccAddress) sdk.AccountI // only used for simulation
	// Methods imported from account should be defined here
}

// BankKeeper defines the expected interface for the Bank module.
type BankKeeper interface {
	SpendableCoins(context.Context, sdk.AccAddress) sdk.Coins
	// Methods imported from bank should be defined here
}

// ParamSubspace defines the expected Subspace interface for parameters.
type ParamSubspace interface {
	Get(context.Context, []byte, interface{})
	Set(context.Context, []byte, interface{})
}

type VaultKeeper interface {
	// Get a vault by ID
	GetVault(ctx context.Context, id uint64) (vaulttypes.Vault, error)

	// Set (update) a vault
	SetVault(ctx context.Context, id uint64, vault vaulttypes.Vault) error
}
