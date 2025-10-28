# Makefile for Merchant and Stablecoin Chain Automation

# Binary names
MERCHANT_BINARY = merchant-chaind
STABLECOIN_BINARY = stablecoin-chaind
HERMES_BINARY = hermes

# Chain IDs
MERCHANT_CHAIN = merchantchain
STABLECOIN_CHAIN = stablecoinchain

# Key names
ALICE_KEY = alice
RELAYER_KEY = wallet
TEMP_KEY = temp

# Ports
MERCHANT_PORT = 26657
STABLECOIN_PORT = 26671
HERMES_PORT = 3000

# Directories
SCRIPTS_DIR = scripts
CONFIG_DIR = config

.PHONY: all setup chains keys connection channel start clean reset help

all: setup chains keys connection channel

# Initial setup
setup:
	@echo "=== Setting up environment ==="
	chmod +x $(SCRIPTS_DIR)/*.sh
	mkdir -p $(CONFIG_DIR)

# Start both chains
chains:
	@echo "=== Starting chains ==="
	./$(SCRIPTS_DIR)/start_chains.sh

init-chains: setup-stablecoin setup-merchant
# Generate keys and add to chains
keys:
	@echo "=== Generating and adding keys ==="
	./$(SCRIPTS_DIR)/generate_keys.sh
	./$(SCRIPTS_DIR)/add_relayer_key.sh
	./$(SCRIPTS_DIR)/fund_relayer.sh


# Create IBC connection
connection:
	@echo "=== Creating IBC connection ==="
	./$(SCRIPTS_DIR)/create_connection.sh

# Create IBC channel
channel:
	@echo "=== Creating IBC channel ==="
	./$(SCRIPTS_DIR)/create_channel.sh

# Start hermes relayer
start-hermes:
	@echo "=== Starting Hermes relayer ==="
	$(HERMES_BINARY) start

ibc: connection channel start-hermes
# Setup stablecoin chain
setup-stablecoin:
	@echo "=== Setting up Stablecoin chain ==="
	./$(SCRIPTS_DIR)/setup_stablecoin.sh

# Setup merchant chain
setup-merchant:
	@echo "=== Setting up Merchant chain ==="
	./$(SCRIPTS_DIR)/setup_merchant.sh

# Quick restart (without regenerating keys)
restart: clean chains connection channel start-hermes

# Stop chains
stop-chains:
	@echo "=== Stopping chains ==="
	-pkill "ignite chain serve" 2>/dev/null || true
	-pkill "$(MERCHANT_BINARY)" 2>/dev/null || true
	-pkill "$(STABLECOIN_BINARY)" 2>/dev/null || true
	-sleep 3

# Clean up
clean: stop-chains
	@echo "=== Cleaning up ==="
	-pkill "$(HERMES_BINARY)" 2>/dev/null || true
	-rm -rf ~/.merchant-chain/ 2>/dev/null || true
	-rm -rf ~/.stablecoin-chain/ 2>/dev/null || true
	-rm -f mnemonic.txt 2>/dev/null || true
	-rm -f *.log 2>/dev/null || true
	-rm -f *.pid 2>/dev/null || true
	@echo "Cleanup completed"


# Reset everything and start fresh
reset: clean all

# Help
help:
	@echo "Available targets:"
	@echo "  all          - Complete setup (chains + keys + hermes + connection + channel)"
	@echo "  setup        - Basic environment setup"
	@echo "  chains       - Start both chains"
	@echo "  keys         - Generate and add keys"
	@echo "  connection   - Create IBC connection"
	@echo "  channel      - Create IBC channel"
	@echo "  start-hermes - Start hermes relayer"
	@echo "  ibc   - Create IBC connection, Channel and start hermes"
	@echo "  setup-stablecoin - Setup stablecoin chain operations"
	@echo "  setup-merchant   - Setup merchant chain operations"
	@echo "  init-chains   - Initialize both merchantchain and stablechain with some dummy data"
	@echo "  restart      - Quick restart"
	@echo "  stop-chains  - Stop running chains"
	@echo "  clean        - Clean up processes and data"
	@echo "  reset        - Complete reset and fresh start"
	@echo "  help         - Show this help"
