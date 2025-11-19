// Copyright (c) 2024 The Flokicoin developers
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

/*
Package wallet provides wallet functionality for Flokicoin.

This package implements a basic wallet with key management, address generation,
UTXO tracking, and transaction creation capabilities.

Features:
  - Private key management
  - Address generation and management
  - UTXO tracking
  - Transaction creation and signing
  - Balance tracking
  - Import/export private keys (WIF format)

The wallet can be created, loaded, locked, and unlocked. It supports common
operations like generating new addresses, sending transactions, and querying
balances.

Example usage:

	cfg := &wallet.Config{
		DataDir:     "/path/to/wallet",
		ChainParams: &chaincfg.MainNetParams,
		Chain:       chainClient,
	}

	// Create a new wallet
	w, err := wallet.Create(cfg)
	if err != nil {
		// Handle error
	}

	// Or load an existing wallet
	w, err = wallet.Load(cfg)
	if err != nil {
		// Handle error
	}

	// Unlock wallet
	err = w.Unlock("passphrase", 300) // Unlock for 5 minutes
	if err != nil {
		// Handle error
	}

	// Generate new address
	addr, err := w.NewAddress("my label")
	if err != nil {
		// Handle error
	}

	// Send transaction
	txHash, err := w.SendToAddress("FLCaddress123...", 100000000, "payment")
	if err != nil {
		// Handle error
	}
*/
package wallet
