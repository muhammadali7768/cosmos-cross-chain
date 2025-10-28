package keeper

import (
	"fmt"
	"os"

	"stablecoin-chain/x/stablecoin/types"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	ibckeeper "github.com/cosmos/ibc-go/v10/modules/core/keeper"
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

	Port        collections.Item[string]
	bankKeeper  bankkeeper.Keeper
	vaultKeeper types.VaultKeeper
	ibcKeeperFn func() *ibckeeper.Keeper
}

func NewKeeper(
	storeService corestore.KVStoreService,
	cdc codec.Codec,
	addressCodec address.Codec,
	authority []byte,
	bankKeeper bankkeeper.Keeper,
	vaultKeeper types.VaultKeeper,
	ibcKeeperFn func() *ibckeeper.Keeper,

) Keeper {
	if _, err := addressCodec.BytesToString(authority); err != nil {
		panic(fmt.Sprintf("invalid authority address %s: %s", authority, err))
	}

	sb := collections.NewSchemaBuilder(storeService)

	// fmt.Sprintf("IBCKEEPER %t \n", ibcKeeperFn == nil)
	k := Keeper{
		storeService: storeService,
		cdc:          cdc,
		addressCodec: addressCodec,
		authority:    authority,
		vaultKeeper:  vaultKeeper,
		bankKeeper:   bankKeeper,
		ibcKeeperFn:  ibcKeeperFn,
		Port:         collections.NewItem(sb, types.PortKey, "port", collections.StringValue),
		Params:       collections.NewItem(sb, types.ParamsKey, "params", codec.CollValue[types.Params](cdc)),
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
func (k Keeper) Transfer(ctx sdk.Context, payer, merchant string, amount sdk.Coin) error {
	fmt.Fprintf(os.Stderr, " Keeper Transfer called \n")
	payerAddr, err := sdk.AccAddressFromBech32(payer)
	if err != nil {
		fmt.Fprintf(os.Stderr, " Error while getting payer address \n")
		return err
	}
	merchantAddr, err := sdk.AccAddressFromBech32(merchant)
	if err != nil {
		fmt.Fprintf(os.Stderr, " Error while getting merchant address \n")
		return err
	}

	if err := k.bankKeeper.SendCoins(ctx, payerAddr, merchantAddr, sdk.NewCoins(amount)); err != nil {
		fmt.Fprintf(os.Stderr, " Error while sending coin \n")
		return err
	}
	fmt.Fprintf(os.Stderr, " sent coins \n")
	ctx.Logger().Info("Funds transferred successfully",
		"from", payer,
		"to", merchant,
		"amount", amount.String(),
	)
	return nil
}
func (k Keeper) GetIBCKeeper() *ibckeeper.Keeper {
	if k.ibcKeeperFn == nil {
		return nil
	}
	return k.ibcKeeperFn()
}
