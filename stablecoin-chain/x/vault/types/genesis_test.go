package types_test

import (
	"testing"

	"stablecoin-chain/x/vault/types"

	"github.com/stretchr/testify/require"
)

func TestGenesisState_Validate(t *testing.T) {
	tests := []struct {
		desc     string
		genState *types.GenesisState
		valid    bool
	}{
		{
			desc:     "default is valid",
			genState: types.DefaultGenesis(),
			valid:    true,
		},
		{
			desc: "valid genesis state",
			genState: &types.GenesisState{
				VaultList: []types.Vault{
					{Id: 0},
					{Id: 1},
				},
				VaultCount: 2,
			},
			valid: true,
		},
		{
			desc: "duplicated vault",
			genState: &types.GenesisState{
				VaultList: []types.Vault{
					{Id: 0},
					{Id: 0},
				},
				VaultCount: 2,
			},
			valid: false,
		},
		{
			desc: "invalid vault count",
			genState: &types.GenesisState{
				VaultList: []types.Vault{
					{Id: 1},
				},
				VaultCount: 0,
			},
			valid: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			err := tc.genState.Validate()
			if tc.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
