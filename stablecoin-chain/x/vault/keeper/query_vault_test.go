package keeper_test

import (
	"context"
	"strconv"
	"testing"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/types/query"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"stablecoin-chain/x/vault/keeper"
	"stablecoin-chain/x/vault/types"
)

func createNVault(keeper keeper.Keeper, ctx context.Context, n int) []types.Vault {
	items := make([]types.Vault, n)
	for i := range items {
		iu := uint64(i)
		items[i].Id = iu
		items[i].Creator = strconv.Itoa(i)
		items[i].CollateralDenom = "stake"                            // Using "stake" as test collateral denom
		items[i].Collateral = sdk.NewCoin("stake", math.NewInt(1000)) // Initial collateral
		items[i].Debts = sdk.NewCoin("usct", math.ZeroInt())          // Initial debt is zero

		err := keeper.Vault.Set(ctx, iu, items[i])
		if err != nil {
			panic(err)
		}
		err = keeper.VaultSeq.Set(ctx, iu)
		if err != nil {
			panic(err)
		}
	}
	return items
}

func TestVaultQuerySingle(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)
	msgs := createNVault(f.keeper, f.ctx, 2)
	tests := []struct {
		desc     string
		request  *types.QueryGetVaultRequest
		response *types.QueryGetVaultResponse
		err      error
	}{
		{
			desc:     "First",
			request:  &types.QueryGetVaultRequest{Id: msgs[0].Id},
			response: &types.QueryGetVaultResponse{Vault: msgs[0]},
		},
		{
			desc:     "Second",
			request:  &types.QueryGetVaultRequest{Id: msgs[1].Id},
			response: &types.QueryGetVaultResponse{Vault: msgs[1]},
		},
		{
			desc:    "KeyNotFound",
			request: &types.QueryGetVaultRequest{Id: uint64(len(msgs))},
			err:     sdkerrors.ErrKeyNotFound,
		},
		{
			desc: "InvalidRequest",
			err:  status.Error(codes.InvalidArgument, "invalid request"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			response, err := qs.GetVault(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				require.EqualExportedValues(t, tc.response, response)
			}
		})
	}
}

func TestVaultQueryPaginated(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)
	msgs := createNVault(f.keeper, f.ctx, 5)

	request := func(next []byte, offset, limit uint64, total bool) *types.QueryAllVaultRequest {
		return &types.QueryAllVaultRequest{
			Pagination: &query.PageRequest{
				Key:        next,
				Offset:     offset,
				Limit:      limit,
				CountTotal: total,
			},
		}
	}
	t.Run("ByOffset", func(t *testing.T) {
		step := 2
		for i := 0; i < len(msgs); i += step {
			resp, err := qs.ListVault(f.ctx, request(nil, uint64(i), uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.Vault), step)
			require.Subset(t, msgs, resp.Vault)
		}
	})
	t.Run("ByKey", func(t *testing.T) {
		step := 2
		var next []byte
		for i := 0; i < len(msgs); i += step {
			resp, err := qs.ListVault(f.ctx, request(next, 0, uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.Vault), step)
			require.Subset(t, msgs, resp.Vault)
			next = resp.Pagination.NextKey
		}
	})
	t.Run("Total", func(t *testing.T) {
		resp, err := qs.ListVault(f.ctx, request(nil, 0, 0, true))
		require.NoError(t, err)
		require.Equal(t, len(msgs), int(resp.Pagination.Total))
		require.EqualExportedValues(t, msgs, resp.Vault)
	})
	t.Run("InvalidRequest", func(t *testing.T) {
		_, err := qs.ListVault(f.ctx, nil)
		require.ErrorIs(t, err, status.Error(codes.InvalidArgument, "invalid request"))
	})
}
