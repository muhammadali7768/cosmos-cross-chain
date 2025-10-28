#!/bin/bash

echo "=== Starting chains in separate terminals ==="

# Stop any existing chains first
echo "Stopping any existing chains..."
pkill -f "merchant-chaind start" 2>/dev/null || true
pkill -f "stablecoin-chaind start" 2>/dev/null || true
sleep 3

# Start merchant chain in new terminal
echo "Starting merchant chain..."
gnome-terminal --title="Merchant Chain" -- bash -c "cd merchant-chain && ignite chain serve --reset-once; exec bash"

# Start stablecoin chain in new terminal  
echo "Starting stablecoin chain..."
gnome-terminal --title="Stablecoin Chain" -- bash -c "cd stablecoin-chain && ignite chain serve --reset-once; exec bash"

echo "Chains started in separate terminal windows"
echo ""
echo "Please wait for both chains to fully initialize before running other commands."
echo "Check the terminal windows for startup completion."