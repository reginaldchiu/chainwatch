package ethereum

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

var (
	ErrEmptyHeader      = errors.New("empty header")
	ErrEmptyBlockNumber = errors.New("empty block number")
	ErrEmptyBlock       = errors.New("empty block")
)

type Client struct {
	client EthereumRPC
}

func NewClient(ctx context.Context, rpcURL string) (*Client, error) {
	if rpcURL == "" {
		return nil, fmt.Errorf("ethereum RPC URL cannot be empty")
	}

	client, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect Ethereum RPC: %w", err)
	}

	return &Client{
		client: client,
	}, nil
}

func (c *Client) Close() {
	c.client.Close()
}

func (c *Client) GetLatestBlockNumber(ctx context.Context) (uint64, error) {
	header, err := c.client.HeaderByNumber(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to get latest block: %w", err)
	}

	if header == nil {
		return 0, fmt.Errorf("failed to get latest block: %w", ErrEmptyHeader)
	}

	if header.Number == nil {
		return 0, fmt.Errorf("failed to get latest block: %w", ErrEmptyBlockNumber)
	}

	return header.Number.Uint64(), nil
}

func (c *Client) GetBalance(
	ctx context.Context,
	address common.Address,
) (*big.Int, error) {
	balance, err := c.client.BalanceAt(ctx, address, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get ETH balance: %w", err)
	}

	if balance == nil {
		return nil, fmt.Errorf("failed to get ETH balance: empty balance")
	}

	return balance, nil
}

func (c *Client) GetBlock(
	ctx context.Context,
	blockNumber uint64,
) (*types.Block, error) {
	number := new(big.Int).SetUint64(blockNumber)

	block, err := c.client.BlockByNumber(ctx, number)
	if err != nil {
		return nil, fmt.Errorf("failed to get block %d: %w", blockNumber, err)
	}

	if block == nil {
		return nil, fmt.Errorf("failed to get block %d: %w", blockNumber, ErrEmptyBlock)
	}

	return block, nil
}

func (c *Client) GetTransactionReceipt(
	ctx context.Context,
	txHash common.Hash,
) (*types.Receipt, error) {
	receipt, err := c.client.TransactionReceipt(ctx, txHash)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction receipt %s: %w", txHash.Hex(), err)
	}

	if receipt == nil {
		return nil, fmt.Errorf("failed to get transaction receipt %s: empty receipt", txHash.Hex())
	}

	return receipt, nil
}

var _ EthereumRPC = (*ethclient.Client)(nil)
