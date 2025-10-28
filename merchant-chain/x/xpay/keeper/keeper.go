package keeper

import (
	"fmt"
	"merchant-chain/x/xpay/types"
	"os"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	ibckeeper "github.com/cosmos/ibc-go/v10/modules/core/keeper"
)

// var (
// 	globalIBCKeeperFn atomic.Value
// 	once              sync.Once
// )

type Keeper struct {
	storeService corestore.KVStoreService
	cdc          codec.Codec
	addressCodec address.Codec
	// Address capable of executing a MsgUpdateParams message.
	// Typically, this should be the x/gov module account.
	authority []byte

	Schema         collections.Schema
	Params         collections.Item[types.Params]
	Channel        collections.Item[string]
	Port           collections.Item[string]
	Payment        collections.Map[uint64, types.Payment]
	PaymentCounter collections.Sequence
	ibcKeeperFn    func() *ibckeeper.Keeper
	// ibcMutex       sync.RWMutex
	merchantKeeper types.MerchantKeeper
}

// func GetGlobalIBCKeeperFn() func() *ibckeeper.Keeper {
// 	if fn := globalIBCKeeperFn.Load(); fn != nil {
// 		return fn.(func() *ibckeeper.Keeper)
// 	}
// 	return nil
// }

//	func SetGlobalIBCKeeperFn(fn func() *ibckeeper.Keeper) {
//		once.Do(func() {
//			globalIBCKeeperFn.Store(fn)
//		})
//	}
func NewKeeper(
	storeService corestore.KVStoreService,
	cdc codec.Codec,
	addressCodec address.Codec,
	authority []byte,
	ibcKeeperFn func() *ibckeeper.Keeper,

	merchantKeeper types.MerchantKeeper,
) *Keeper {

	if _, err := addressCodec.BytesToString(authority); err != nil {
		panic(fmt.Sprintf("invalid authority address %s: %s", authority, err))
	}

	sb := collections.NewSchemaBuilder(storeService)

	k := Keeper{
		storeService: storeService,
		cdc:          cdc,
		addressCodec: addressCodec,
		authority:    authority,
		Payment: collections.NewMap(
			sb,
			types.PaymentKey,
			"payment",
			collections.Uint64Key,
			codec.CollValue[types.Payment](cdc),
		),
		PaymentCounter: collections.NewSequence(
			sb,
			types.PaymentCountKey,
			"paymentSequence",
		),
		merchantKeeper: merchantKeeper,
		ibcKeeperFn:    ibcKeeperFn,

		Channel: collections.NewItem(sb, types.ChannelKey, "channel", collections.StringValue),
		Port:    collections.NewItem(sb, types.PortKey, "port", collections.StringValue),
		Params:  collections.NewItem(sb, types.ParamsKey, "params", codec.CollValue[types.Params](cdc)),
	}
	fmt.Fprintf(os.Stderr, "XpayKeeper's NewKeeper called \n")
	// fmt.Printf(" ibcKeeperFn in Keeper %t \n", k.ibcKeeperFn == nil)
	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema

	return &k
}

// GetAuthority returns the module's authority.
func (k *Keeper) GetAuthority() []byte {
	return k.authority
}

// func (k *Keeper) SetIBCKeeper(ibc *ibckeeper.Keeper) {
// 	fmt.Fprintf(os.Stderr, "[DEBUG] SetIBCKeeper called on keeper %p with IBC keeper: %p\n", k, ibc)
// 	if ibc == nil {
// 		fmt.Fprintf(os.Stderr, "[ERROR] SetIBCKeeper: received nil ibc keeper\n")
// 		return
// 	}
// 	// Store the IBC keeper function
// 	k.ibcKeeperFn = func() *ibckeeper.Keeper { return ibc }
// 	fmt.Fprintf(os.Stderr, "[DEBUG] SetIBCKeeper: Successfully set IBC keeper on keeper %p\n", k)
// }

// func (k *Keeper) GetIBCKeeper() *ibckeeper.Keeper {
// 	if k.ibcKeeperFn == nil {
// 		fmt.Fprintf(os.Stderr, "[DEBUG] GetIBCKeeper: ibcKeeperFn is nil on keeper %p\n", k)
// 		return nil
// 	}
// 	keeper := k.ibcKeeperFn()
// 	fmt.Fprintf(os.Stderr, "[DEBUG] GetIBCKeeper: returning keeper %p from keeper %p\n", keeper, k)
// 	return keeper
// }

// func (k *Keeper) SetIBCKeeper(ibc *ibckeeper.Keeper) {
// 	k.ibcMutex.Lock()
// 	defer k.ibcMutex.Unlock()

//		fmt.Fprintf(os.Stderr, "[DEBUG] SetIBCKeeper called on keeper %p with IBC keeper: %p\n", k, ibc)
//		if ibc == nil {
//			fmt.Fprintf(os.Stderr, "[ERROR] SetIBCKeeper: received nil ibc keeper\n")
//			return
//		}
//		k.ibcKeeperFn = func() *ibckeeper.Keeper { return ibc }
//		fmt.Fprintf(os.Stderr, "[DEBUG] SetIBCKeeper: Successfully set IBC keeper on keeper %p\n", k)
//	}
func (k *Keeper) SetIBCKeeper(ibc *ibckeeper.Keeper) {

	fmt.Fprintf(os.Stderr, "[DEBUG] SetIBCKeeper called on keeper %p with IBC keeper: %p\n", k, ibc)
	if ibc == nil {
		fmt.Fprintf(os.Stderr, "[ERROR] SetIBCKeeper: received nil ibc keeper\n")
		return
	}

	fn := func() *ibckeeper.Keeper { return ibc }
	k.ibcKeeperFn = fn

	fmt.Fprintf(os.Stderr, "[DEBUG] SetIBCKeeper: Successfully set IBC keeper on keeper %p\n", k)
}

func (k *Keeper) GetIBCKeeper() *ibckeeper.Keeper {

	if k.ibcKeeperFn == nil {
		fmt.Fprintf(os.Stderr, "[DEBUG] GetIBCKeeper: ibcKeeperFn is nil on keeper %p\n", k)
		return nil
	}
	keeper := k.ibcKeeperFn()
	fmt.Fprintf(os.Stderr, "[DEBUG] GetIBCKeeper: returning keeper %p from keeper %p\n", keeper, k)
	return keeper
}
func (k *Keeper) IsIBCEnabled() bool {
	fmt.Fprintf(os.Stderr, "[DEBUG] IsIBCEnabled called on keeper %p\n", k)
	ibcKeeper := k.GetIBCKeeper()
	if ibcKeeper == nil {
		fmt.Fprintf(os.Stderr, "[DEBUG] IsIBCEnabled: IBC keeper is nil on keeper %p\n", k)
		return false
	}
	return true
}
