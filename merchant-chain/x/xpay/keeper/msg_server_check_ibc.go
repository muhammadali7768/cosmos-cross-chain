package keeper

import (
	"context"
	"fmt"
	"os"

	"merchant-chain/x/xpay/types"
)

func (k *msgServer) CheckIbc(ctx context.Context, msg *types.MsgCheckIbc) (*types.MsgCheckIbcResponse, error) {
	// if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
	// 	return nil, errorsmod.Wrap(err, "invalid authority address")
	// }
	fmt.Fprintf(os.Stderr, "[DEBUG] CheckIbc: Using keeper %p\n", &k.Keeper)
	if k.Keeper.GetIBCKeeper() == nil {
		return &types.MsgCheckIbcResponse{
			IbcEnabled: false,
			Message:    "IBC keeper function not initialized",
		}, nil
	}

	return &types.MsgCheckIbcResponse{
		IbcEnabled: true,
		Message:    "IBC is enabled and working",
	}, nil
}
