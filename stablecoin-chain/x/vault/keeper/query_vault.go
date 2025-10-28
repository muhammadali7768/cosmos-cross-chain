package keeper

import (
	"context"
	"errors"

	"stablecoin-chain/x/vault/types"

	"cosmossdk.io/collections"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (q queryServer) ListVault(ctx context.Context, req *types.QueryAllVaultRequest) (*types.QueryAllVaultResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	vaults, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.Vault,
		req.Pagination,
		func(_ uint64, value types.Vault) (types.Vault, error) {
			return value, nil
		},
	)

	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllVaultResponse{Vault: vaults, Pagination: pageRes}, nil
}

func (q queryServer) GetVault(ctx context.Context, req *types.QueryGetVaultRequest) (*types.QueryGetVaultResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	vault, err := q.k.Vault.Get(ctx, req.Id)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, sdkerrors.ErrKeyNotFound
		}

		return nil, status.Error(codes.Internal, "internal error")
	}

	return &types.QueryGetVaultResponse{Vault: vault}, nil
}
