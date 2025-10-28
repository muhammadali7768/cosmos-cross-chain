#!/bin/bash
set -e  # Exit on error

echo "=== Funding relayer wallets ==="

# Load key configuration
source $(dirname "$0")/keys.sh

# Get relayer addresses - extract only the address part in parentheses
STABLECOIN_RELAYER=$(hermes keys list --chain $STABLECOIN_CHAIN | grep "$RELAYER_KEY" | sed -n 's/.*(\(.*\))/\1/p')
MERCHANT_RELAYER=$(hermes keys list --chain $MERCHANT_CHAIN | grep "$RELAYER_KEY" | sed -n 's/.*(\(.*\))/\1/p')

# Verify addresses were retrieved
if [ -z "$STABLECOIN_RELAYER" ] || [ -z "$MERCHANT_RELAYER" ]; then
    echo "Failed to get relayer addresses"
    echo "Stablecoin relayer: $STABLECOIN_RELAYER"
    echo "Merchant relayer: $MERCHANT_RELAYER"
    exit 1
fi

echo "Stablecoin relayer address: $STABLECOIN_RELAYER"
echo "Merchant relayer address: $MERCHANT_RELAYER"

# Fund stablecoin relayer
echo "Funding stablecoin relayer..."
stablecoin-chaind tx bank send "$ALICE_KEY" "$STABLECOIN_RELAYER" 1000000stake \
    --chain-id "$STABLECOIN_CHAIN" \
    --keyring-backend test \
    --yes \
    --broadcast-mode sync

# Fund merchant relayer  
echo "Funding merchant relayer..."
merchant-chaind tx bank send "$ALICE_KEY" "$MERCHANT_RELAYER" 1000000stake \
    --chain-id "$MERCHANT_CHAIN" \
    --keyring-backend test \
    --yes \
    --broadcast-mode sync

echo "Waiting for transactions to be processed..."
sleep 5

# Verify balances
echo "Verifying balances..."
echo "Stablecoin chain balance:"
stablecoin-chaind query bank balances "$STABLECOIN_RELAYER"
echo "Merchant chain balance:"
merchant-chaind query bank balances "$MERCHANT_RELAYER"

echo "Relayer wallets funded successfully"