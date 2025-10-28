package keeper

import (
	"context"
	"fmt"

	"merchant-chain/x/merchant/types"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"cosmossdk.io/errors"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

type Keeper struct {
	storeService corestore.KVStoreService
	cdc          codec.Codec
	addressCodec address.Codec
	// Address capable of executing a MsgUpdateParams message.
	// Typically, this should be the x/gov module account.
	authority []byte

	Schema collections.Schema
	Params collections.Item[types.Params]

	Merchant        collections.Map[uint64, types.Merchant]
	MerchantCounter collections.Sequence

	bankKeeper types.BankKeeper
	authKeeper types.AuthKeeper
}

func NewKeeper(
	storeService corestore.KVStoreService,
	cdc codec.Codec,
	addressCodec address.Codec,
	authority []byte,

	bankKeeper types.BankKeeper,
	authKeeper types.AuthKeeper,
) Keeper {
	if _, err := addressCodec.BytesToString(authority); err != nil {
		panic(fmt.Sprintf("invalid authority address %s: %s", authority, err))
	}

	sb := collections.NewSchemaBuilder(storeService)

	k := Keeper{
		storeService: storeService,
		cdc:          cdc,
		addressCodec: addressCodec,
		authority:    authority,

		Merchant: collections.NewMap(
			sb,
			types.MerchantKey,
			"merchant",
			collections.Uint64Key,
			codec.CollValue[types.Merchant](cdc),
		),
		MerchantCounter: collections.NewSequence(
			sb,
			types.MerchantCountKey,
			"merchantSequence",
		),
		bankKeeper: bankKeeper,
		authKeeper: authKeeper,

		Params: collections.NewItem(sb, types.ParamsKey, "params", codec.CollValue[types.Params](cdc)),
	}

	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema

	return k
}

// GetAuthority returns the module's authority.
func (k Keeper) GetAuthority() []byte {
	return k.authority
}

func (k Keeper) IsAdmin(ctx context.Context, sender string) (bool, error) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	// Get current params
	params, err := k.Params.Get(sdkCtx)
	if err != nil {
		return false, err
	}

	// Validate sender address format
	if _, err := k.addressCodec.StringToBytes(sender); err != nil {
		return false, errors.Wrapf(sdkerrors.ErrInvalidAddress, "invalid sender address: %s", sender)
	}

	// Check if sender is in admin list
	for _, admin := range params.Admins {
		adminAddr, err := k.addressCodec.StringToBytes(admin)
		if err != nil {
			continue // Skip invalid admin addresses
		}

		senderAddr, err := k.addressCodec.StringToBytes(sender)
		if err != nil {
			return false, err
		}

		if string(senderAddr) == string(adminAddr) {
			return true, nil
		}
	}

	return false, nil
}

func (k Keeper) GetMerchant(ctx sdk.Context, id uint64) (types.Merchant, error) {
	merchant, err := k.Merchant.Get(ctx, id)
	if err != nil {
		return types.Merchant{}, err
	}
	return merchant, nil
}
