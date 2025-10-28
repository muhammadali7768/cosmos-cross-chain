#!/bin/bash
# Load key configuration
source $(dirname "$0")/keys.sh

echo "=== Creating IBC channel ==="

hermes create channel --a-chain $MERCHANT_CHAIN --a-connection connection-0 --a-port xpay --b-port payment --channel-version payment-1

echo "IBC channel created"