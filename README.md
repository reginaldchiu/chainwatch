# ChainWatch

Ethereum Wallet Transaction Monitoring System.

## Overview

ChainWatch is a Go-based Ethereum wallet monitoring system designed to track wallet balances, transactions, and ERC-20 Transfer events.

## Tech Stack

- **Backend:** Go
- **Blockchain:** Ethereum, go-ethereum
- **API:** Gin
- **Database:** PostgreSQL
- **Cache:** Redis
- **Frontend:** React, TypeScript
- **Deployment:** Docker

## Features

- [x] Go project initialization
- [x] Wallet management
- [x] Transaction model and validation
- [x] Worker Pool
- [x] Context cancellation and timeout
- [ ] Ethereum RPC connection
- [ ] ETH balance query
- [ ] Transaction history
- [ ] ERC-20 Transfer event monitoring
- [ ] PostgreSQL persistence
- [ ] WebSocket notifications
- [ ] Docker deployment

## Project Structure

```text
chainwatch/
├── cmd/
│   └── api/
├── internal/
│   ├── wallet/
│   ├── transaction/
│   ├── config/
│   ├── ethereum/
│   └── storage/
├── go.mod
├── go.sum
└── README.md
```

## Development

```bash
go test -race ./...
go build ./...
```

