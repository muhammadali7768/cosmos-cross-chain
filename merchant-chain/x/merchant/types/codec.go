package types

import (
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/msgservice"
)

func RegisterInterfaces(registrar codectypes.InterfaceRegistry) {
	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgAddAdmin{},
	)

	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgRejectMerchant{},
	)

	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgApproveMerchant{},
	)

	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgRegisterMerchant{},
	)

	registrar.RegisterImplementations((*sdk.Msg)(nil),
		&MsgUpdateParams{},
	)
	msgservice.RegisterMsgServiceDesc(registrar, &_Msg_serviceDesc)
}
