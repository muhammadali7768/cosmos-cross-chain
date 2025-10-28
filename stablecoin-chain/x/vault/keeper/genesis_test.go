package keeper_test

import (
	"testing"

	"stablecoin-chain/x/vault/types"

	"github.com/stretchr/testify/require"
)

func TestGenesis(t *testing.T) {
	genesisState := types.GenesisState{
		Params:     types.DefaultParams(),
		VaultList:  []types.Vault{{Id: 0}, {Id: 1}},
		VaultCount: 2,
	}
	f := initFixture(t)
	err := f.keeper.InitGenesis(f.ctx, genesisState)
	require.NoError(t, err)
	got, err := f.keeper.ExportGenesis(f.ctx)
	require.NoError(t, err)
	require.NotNil(t, got)

	require.EqualExportedValues(t, genesisState.Params, got.Params)
	require.EqualExportedValues(t, genesisState.VaultList, got.VaultList)
	require.Equal(t, genesisState.VaultCount, got.VaultCount)
	require.EqualExportedValues(t, genesisState.VaultList, got.VaultList)
	require.Equal(t, genesisState.VaultCount, got.VaultCount)

}
