#!/bin/bash

echo "=== Adding relayer keys to Hermes ==="

# Load key configuration
source $(dirname "$0")/keys.sh



# Delete existing keys if they exist
echo "Deleting existing keys..."
hermes keys delete --chain $STABLECOIN_CHAIN --key-name $RELAYER_KEY 2>/dev/null || true
hermes keys delete --chain $MERCHANT_CHAIN --key-name $RELAYER_KEY 2>/dev/null || true

# Add new keys
echo "Adding stablecoin chain key..."
hermes keys add --chain $STABLECOIN_CHAIN --mnemonic-file mnemonic.txt --key-name $RELAYER_KEY

echo "Adding merchant chain key..."
hermes keys add --chain $MERCHANT_CHAIN --mnemonic-file mnemonic.txt --key-name $RELAYER_KEY

echo "Relayer keys added successfully"