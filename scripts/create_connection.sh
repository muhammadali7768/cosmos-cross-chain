#!/bin/bash
# Load key configuration
source $(dirname "$0")/keys.sh

echo "=== Creating IBC connection ==="

hermes create connection --a-chain $MERCHANT_CHAIN --b-chain $STABLECOIN_CHAIN

echo "IBC connection created"