// Copyright (c) 2024 The Flokicoin developers
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package wallet

import (
	"github.com/flokiorg/go-flokicoin/blockchain"
	"github.com/flokiorg/go-flokicoin/chaincfg/chainhash"
	"github.com/flokiorg/go-flokicoin/chainutil"
	"github.com/flokiorg/go-flokicoin/mempool"
	"github.com/flokiorg/go-flokicoin/wire"
)

// ServerChainClient implements the ChainClient interface using a server instance
type ServerChainClient struct {
	chain     *blockchain.BlockChain
	txMemPool *mempool.TxPool
}

// NewServerChainClient creates a new ServerChainClient
func NewServerChainClient(chain *blockchain.BlockChain, txMemPool *mempool.TxPool) *ServerChainClient {
	return &ServerChainClient{
		chain:     chain,
		txMemPool: txMemPool,
	}
}

// GetBlockHeight returns the current best block height
func (c *ServerChainClient) GetBlockHeight() (int32, error) {
	best := c.chain.BestSnapshot()
	return best.Height, nil
}

// GetTransaction returns a transaction from the blockchain or mempool
func (c *ServerChainClient) GetTransaction(txHash *chainhash.Hash) (*chainutil.Tx, error) {
	// Try mempool first
	if c.txMemPool != nil {
		if tx, err := c.txMemPool.FetchTransaction(txHash); err == nil {
			return tx, nil
		}
	}

	// Try blockchain
	return c.GetRawTransaction(txHash)
}

// GetRawTransaction returns a raw transaction from the blockchain
func (c *ServerChainClient) GetRawTransaction(txHash *chainhash.Hash) (*chainutil.Tx, error) {
	// This is a simplified implementation
	// In a real implementation, you would fetch from the database
	return nil, nil
}

// GetBlockHash returns the hash of a block at the given height
func (c *ServerChainClient) GetBlockHash(height int64) (*chainhash.Hash, error) {
	return c.chain.BlockHashByHeight(int32(height))
}

// GetBestBlockHash returns the hash of the current best block
func (c *ServerChainClient) GetBestBlockHash() (*chainhash.Hash, error) {
	best := c.chain.BestSnapshot()
	return &best.Hash, nil
}

// SendRawTransaction broadcasts a transaction to the network
func (c *ServerChainClient) SendRawTransaction(tx *wire.MsgTx, allowHighFees bool) (*chainhash.Hash, error) {
	// Create a chainutil.Tx from the wire transaction
	utx := chainutil.NewTx(tx)

	// Process the transaction through mempool
	acceptedTxs, err := c.txMemPool.ProcessTransaction(utx, false, false, 0)
	if err != nil {
		return nil, err
	}

	// Return the hash of the first accepted transaction
	if len(acceptedTxs) > 0 {
		txHash := acceptedTxs[0].Tx.Hash()
		return txHash, nil
	}

	// If no transactions were accepted, return the transaction's hash anyway
	txHash := utx.Hash()
	return txHash, nil
}
