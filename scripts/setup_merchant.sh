#!/bin/bash

echo "=== Setting up Merchant chain operations ==="
# Load key configuration
source $(dirname "$0")/keys.sh

# Get Alice's address dynamically from stablecoin-chain
ALICE_ADDRESS=$(stablecoin-chaind keys show $ALICE_KEY -a --keyring-backend test)
if [ -z "$ALICE_ADDRESS" ]; then
    echo "Failed to get Alice address"
    exit 1
fi

echo "Got Alice address from stablecoin: $ALICE_ADDRESS"


# Register merchant
echo "Registering merchant..."
merchant-chaind tx merchant register-merchant "Ali Store" "https://alistore.com" "Main Street" "Karachi" "PK" "$ALICE_ADDRESS" --from $ALICE_KEY --keyring-backend test --yes --broadcast-mode sync

sleep 2

# Get Alice's address dynamically from merchant-chain
MC_ALICE_ADDRESS=$(merchant-chaind keys show $ALICE_KEY -a --keyring-backend test)
if [ -z "$MC_ALICE_ADDRESS" ]; then
    echo "Failed to get Alice address"
    exit 1
fi

echo "Got Alice address from merchant: $MC_ALICE_ADDRESS"
# Add admin
echo "Adding admin..."
merchant-chaind tx merchant add-admin $MC_ALICE_ADDRESS --from $ALICE_KEY --keyring-backend test --yes --broadcast-mode sync

sleep 2

# Approve the first merchant having id 0
echo "Approving merchant..."
merchant-chaind tx merchant approve-merchant 0 --from $ALICE_KEY --keyring-backend test --yes --broadcast-mode sync

sleep 2

# Create payment
echo "Creating payment..."
merchant-chaind tx xpay create-payment 0 100usct "$ALICE_ADDRESS" --from $ALICE_KEY --keyring-backend test --yes --broadcast-mode sync

echo "Merchant chain setup completed"