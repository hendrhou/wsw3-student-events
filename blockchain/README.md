# Campus Pulse — Blockchain Ticket Registry

## Overview

The TicketRegistry smart contract provides a blockchain-based
ticket registry for Campus Pulse.

Its purpose is to track ticket validity and prevent multiple
check-ins using the same ticket.

## Ticket lifecycle

- NotRegistered: the ticket does not exist in the registry.
- Issued: the ticket is registered and available.
- Used: the ticket has already been consumed.
- Revoked: the ticket has been cancelled.

Only the authorized issuer can register, consume or revoke tickets.

No personal student information is stored on the blockchain.

## Technologies

- Solidity
- Hardhat 3
- TypeScript
- Viem
- Hardhat Ignition

## Installation

From the blockchain directory:

```bash
npm ci
```

## Compilation and testing

```bash
npx hardhat compile
npx hardhat test
```

## Start the local blockchain

In a first terminal:

```bash
npx hardhat node
```

## Deploy the smart contract

In a second terminal:

```bash
npx hardhat ignition deploy ignition/modules/TicketRegistry.ts --network localhost
```

Set the deployed contract address in the environment.

PowerShell:

```powershell
$env:TICKET_REGISTRY_ADDRESS = "YOUR_CONTRACT_ADDRESS"
```

## Register a test ticket

```bash
npx hardhat run scripts/issue-ticket.ts --network localhost
```

## Consume the test ticket

```bash
npx hardhat run scripts/consume-ticket.ts --network localhost
```

Running the consumption script a second time must fail with:

Ticket not available

## Current limitations

This implementation uses a local development blockchain.

The blockchain state is not persistent across local node restarts.
Old local Ignition deployment records may need to be cleared
before redeploying to a fresh chain.

The demonstration scripts use a fixed test ticket.

Hardhat development accounts must never be used on public
networks with real assets.

Integration with the Campus Pulse backend is the next step.