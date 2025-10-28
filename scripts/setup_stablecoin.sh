#!/bin/bash


# Update stablecoin chain client port
echo "Updating stablecoin chain client port..."
sed -i 's#node = "tcp://localhost:26657"#node = "tcp://localhost:26671"#' ~/.stablecoin-chain/config/client.toml

echo "stablecoin port updated"

# Load key configuration
source $(dirname "$0")/keys.sh

echo "Using key: $ALICE_KEY"

echo "=== Setting up Stablecoin chain operations ==="

# Create vault
echo "Creating vault..."
stablecoin-chaind tx vault create-vault stake --from $ALICE_KEY --keyring-backend test --yes 

sleep 2

# Lock collateral
echo "Locking collateral..."
stablecoin-chaind tx vault lock-collateral 0 1000stake --from $ALICE_KEY --keyring-backend test --yes 

sleep 2

# Mint stablecoin
echo "Minting stablecoin..."
stablecoin-chaind tx stablecoin mint-stablecoin 0 500usct --from $ALICE_KEY --keyring-backend test --yes 

sleep 2

echo "Stablecoin chain setup completed"