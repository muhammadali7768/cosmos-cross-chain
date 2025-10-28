package types

import "fmt"

// DefaultGenesis returns the default genesis state
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:    DefaultParams(),
		VaultList: []Vault{},
	}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	vaultIdMap := make(map[uint64]bool)
	vaultCount := gs.GetVaultCount()
	for _, elem := range gs.VaultList {
		if _, ok := vaultIdMap[elem.Id]; ok {
			return fmt.Errorf("duplicated id for vault")
		}
		if elem.Id >= vaultCount {
			return fmt.Errorf("vault id should be lower or equal than the last id")
		}
		vaultIdMap[elem.Id] = true
	}

	return gs.Params.Validate()
}
