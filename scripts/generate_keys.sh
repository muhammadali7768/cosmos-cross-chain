#!/bin/bash
set -e  # Exit on error

echo "=== Generating mnemonics ==="

# Load key configuration
source $(dirname "$0")/keys.sh

# Generate a single mnemonic for both chains
echo "Generating relayer mnemonic..."

# Create temporary key and capture output in a variable
TEMP_OUTPUT=$(merchant-chaind keys add "$TEMP_KEY" --keyring-backend test --dry-run --output json)

# Extract mnemonic from the output
RELAYER_MNEMONIC=$(echo "$TEMP_OUTPUT" | jq -r '.mnemonic')

# Verify mnemonic is not empty
if [ -z "$RELAYER_MNEMONIC" ]; then
    echo "ERROR: Failed to generate mnemonic"
    exit 1
fi

# Save mnemonic to file
echo "$RELAYER_MNEMONIC" > mnemonic.txt

# Verify file was created and contains mnemonic
if [ ! -s mnemonic.txt ]; then
    echo "ERROR: Failed to save mnemonic to file"
    exit 1
fi

echo "Generated mnemonic: $RELAYER_MNEMONIC"
echo "Mnemonic saved to mnemonic.txt"

# Verify mnemonic format
WORD_COUNT=$(wc -w < mnemonic.txt)
if [ "$WORD_COUNT" -ne 24 ]; then
    echo "ERROR: Invalid mnemonic - expected 24 words, got $WORD_COUNT"
    exit 1
fi

# Clean up temporary keys
merchant-chaind keys delete "$TEMP_KEY" --keyring-backend test --yes 2>/dev/null || true
stablecoin-chaind keys delete "$TEMP_KEY" --keyring-backend test --yes 2>/dev/null || true