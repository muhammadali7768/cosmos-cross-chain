# 🌐 Cross-Chain Stablecoin + Payments (Cosmos SDK + IBC)

This project is a **mini cross-chain dApp** built with the Cosmos SDK.  
It demonstrates how to build **two sovereign blockchains** that communicate using **IBC (Inter-Blockchain Communication)**.

 **Chain A (Stablecoin Chain)**  
- Users lock collateral (staking tokens).  
- Mint a USD-pegged stablecoin (`uUSD`).  
- Burn stablecoin to unlock collateral.  

 **Chain B (Merchant Chain)**  
- Merchants can register with metadata.  
- Users send `uUSD` across IBC and pay merchants.  
- Payment history & receipts stored on-chain.  
 

---

## 📁 Project Structure

| Directory | Purpose |
|-----------|---------|
| `stablecoin-chain/` | Stablecoin minting & collateral management |
| `merchant-chain/` | Merchant registry & payments system |
| `scripts/` | Scripts to run the chains smoothly |


---

## 🛠️ Tech Stack
- **Backend:** Cosmos SDK (Go), Tendermint  
- **Inter-Chain:** IBC Relayer (Hermes)  
---


## Quick Start
```
# Clone and run the complete demo
git clone https://github.com/muhammadali7768/cosmos-cross-chain.git
cd cosmos-cross-chain

# 1. Setup environment
make setup

# 2. Start both chains
make chains

# 3. Initialize chains with demo data
make init-chains

# 4. Generate keys and setup accounts
make keys

# 5. Setup IBC connection, channel and start hermes
make ibc


```

## Architecture Overview
```mermaid
graph TB
    A[Merchant Chain] -->|IBC Payment| B[Stablecoin Chain]
    A --> C[Merchant Module]
    A --> D[XPay Module]
    B --> E[Vault Module]
    B --> F[Stablecoin Module]
    G[Hermes Relayer] --> A
    G --> B
```

## Manual Steps
### Add balance to relayer wallets:
```
merchant-chaind tx bank send alice cosmos1dzfgufjstjklxvu3y26q6ecza33u8un3zs9dz2 1000000stake --chain-id merchantchain --keyring-backend test


stablecoin-chaind tx bank send alice cosmos14pyg4d3svsmhxf6vr27x336aj47397khad2kea 1000000stake --chain-id stablecoinchain

```
### Create connection
```
hermes create connection --a-chain merchantchain --b-chain stablecoinchain
```
### Create Channel
```
hermes create channel --a-chain merchantchain --a-connection connection-0 --a-port xpay --b-port payment --channel-version payment-1
```
### Start Hermes
```
hermes start
```




### Stablecoin chain commands:
```
stablecoin-chaind tx vault create-vault stake --from alice

stablecoin-chaind tx vault lock-collateral 0 1000stake --from alice

stablecoin-chaind tx stablecoin mint-stablecoin 0 500usct --from alice
```
### Merchant Chain Commands:
### Create Merchant
```
merchant-chaind tx merchant register-merchant "Ali Store" "https://alistore.com" "Main Street" "Karachi" "PK" "cosmos1m4szg9mkr8lclzct37dlw8ala6hvz4yhzwgt7u" --from alice


merchant-chaind query merchant list-merchants
merchant-chaind query merchant get-merchant 0

merchant-chaind tx merchant add-admin cosmos1vneqq4f4pq4wjapj3secujlwtacn09uqkw0tdh --from alice

merchant-chaind tx merchant approve-merchant 1 --from alice

```
### Create Payment:
```
merchant-chaind tx xpay create-payment 0 100usct cosmos1d2hylyh3433hhm7tq3xw24s4q7enyejdavtxlm --from alice



ignite scaffold query list-merchants --response Merchant --module merchant

ignite scaffold message verify-merchant id status --module merchant
```
### Check IBC CONNECTION
```
merchant-chaind tx xpay check-ibc --from alice --output json
```
### Update Stablecoinchain client port
Edit this file and update the node port to 26671 ie (node = "tcp://localhost:26671")
```
nano ~/.stablecoin-chain/config/client.toml
```








