// Copyright (c) 2024 The Flokicoin developers
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package wallet

import (
	"encoding/hex"
	"fmt"

	"github.com/flokiorg/go-flokicoin/chaincfg/chainhash"
	"github.com/flokiorg/go-flokicoin/chainjson"
	"github.com/flokiorg/go-flokicoin/chainutil"
)

// HandleGetNewAddress handles the getnewaddress RPC command
func (w *Wallet) HandleGetNewAddress(account string) (string, error) {
	addr, err := w.NewAddress(account)
	if err != nil {
		return "", err
	}
	return addr.EncodeAddress(), nil
}

// HandleGetBalance handles the getbalance RPC command
func (w *Wallet) HandleGetBalance(account string, minConf int) (float64, error) {
	balance, err := w.GetBalance(minConf)
	if err != nil {
		return 0, err
	}
	return balance.ToFLC(), nil
}

// HandleGetUnconfirmedBalance handles the getunconfirmedbalance RPC command
func (w *Wallet) HandleGetUnconfirmedBalance() (float64, error) {
	balance, err := w.GetUnconfirmedBalance()
	if err != nil {
		return 0, err
	}
	return balance.ToFLC(), nil
}

// HandleSendToAddress handles the sendtoaddress RPC command
func (w *Wallet) HandleSendToAddress(address string, amount float64, comment, commentTo string) (string, error) {
	amountSat, err := chainutil.NewAmount(amount)
	if err != nil {
		return "", fmt.Errorf("invalid amount: %v", err)
	}

	txHash, err := w.SendToAddress(address, amountSat, comment)
	if err != nil {
		return "", err
	}

	return txHash.String(), nil
}

// HandleSendMany handles the sendmany RPC command
func (w *Wallet) HandleSendMany(fromAccount string, amounts map[string]float64, minConf int, comment string) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.locked {
		return "", ErrWalletLocked
	}

	// Convert amounts to satoshis
	outputs := make(map[string]chainutil.Amount)
	for addr, amt := range amounts {
		amountSat, err := chainutil.NewAmount(amt)
		if err != nil {
			return "", fmt.Errorf("invalid amount for %s: %v", addr, err)
		}
		outputs[addr] = amountSat
	}

	// Create transaction
	tx, err := w.createTransaction(outputs, w.txFee)
	if err != nil {
		return "", err
	}

	// Sign transaction
	if err := w.signTransaction(tx); err != nil {
		return "", fmt.Errorf("failed to sign transaction: %v", err)
	}

	// Send transaction
	txHash, err := w.chain.SendRawTransaction(tx, false)
	if err != nil {
		return "", fmt.Errorf("failed to send transaction: %v", err)
	}

	// Record transaction
	w.recordTransaction(tx, txHash, "send", "")

	return txHash.String(), nil
}

// HandleListUnspent handles the listunspent RPC command
func (w *Wallet) HandleListUnspent(minConf, maxConf int, addresses []string) ([]chainjson.ListUnspentResult, error) {
	utxos, err := w.ListUnspent(minConf, maxConf, addresses)
	if err != nil {
		return nil, err
	}

	results := make([]chainjson.ListUnspentResult, 0, len(utxos))
	for _, utxo := range utxos {
		result := chainjson.ListUnspentResult{
			TxID:          utxo.TxID,
			Vout:          utxo.Vout,
			Address:       utxo.Address,
			ScriptPubKey:  hex.EncodeToString(utxo.ScriptPubKey),
			Amount:        utxo.Amount.ToFLC(),
			Confirmations: utxo.Confirmations,
			Spendable:     utxo.Spendable,
		}
		results = append(results, result)
	}

	return results, nil
}

// HandleListTransactions handles the listtransactions RPC command
func (w *Wallet) HandleListTransactions(account string, count, from int) ([]chainjson.ListTransactionsResult, error) {
	txns := w.ListTransactions(count)

	results := make([]chainjson.ListTransactionsResult, 0, len(txns))
	for _, tx := range txns {
		result := chainjson.ListTransactionsResult{
			Account:       account,
			Address:       tx.Address,
			Category:      tx.Category,
			Amount:        tx.Amount.ToFLC(),
			Confirmations: tx.Confirmations,
			TxID:          tx.TxID,
			Time:          tx.Time,
			TimeReceived:  tx.TimeReceived,
		}

		if tx.BlockHash != "" {
			result.BlockHash = tx.BlockHash
		}

		results = append(results, result)
	}

	return results, nil
}

// HandleGetTransaction handles the gettransaction RPC command
func (w *Wallet) HandleGetTransaction(txid string) (*chainjson.GetTransactionResult, error) {
	tx, err := w.GetTransaction(txid)
	if err != nil {
		return nil, err
	}

	result := &chainjson.GetTransactionResult{
		Amount:        tx.Amount.ToFLC(),
		Fee:           tx.Fee.ToFLC(),
		Confirmations: tx.Confirmations,
		TxID:          tx.TxID,
		Time:          tx.Time,
		TimeReceived:  tx.TimeReceived,
	}

	if tx.BlockHash != "" {
		result.BlockHash = tx.BlockHash
	}

	return result, nil
}

// HandleImportPrivKey handles the importprivkey RPC command
func (w *Wallet) HandleImportPrivKey(privKeyWIF, label string, rescan bool) error {
	return w.ImportPrivateKey(privKeyWIF, label, rescan)
}

// HandleDumpPrivKey handles the dumpprivkey RPC command
func (w *Wallet) HandleDumpPrivKey(address string) (string, error) {
	return w.DumpPrivateKey(address)
}

// HandleGetAccountAddress handles the getaccountaddress RPC command
func (w *Wallet) HandleGetAccountAddress(account string) (string, error) {
	// For simplicity, return the first address or create a new one
	addresses := w.GetAddresses()
	if len(addresses) > 0 {
		return addresses[0], nil
	}

	addr, err := w.NewAddress(account)
	if err != nil {
		return "", err
	}

	return addr.EncodeAddress(), nil
}

// HandleGetAddressesByAccount handles the getaddressesbyaccount RPC command
func (w *Wallet) HandleGetAddressesByAccount(account string) ([]string, error) {
	// For simplicity, return all addresses
	return w.GetAddresses(), nil
}

// HandleValidateAddress handles the validateaddress RPC command
func (w *Wallet) HandleValidateAddress(address string) (*chainjson.ValidateAddressWalletResult, error) {
	isValid, isMine, err := w.ValidateAddress(address)
	if err != nil {
		return nil, err
	}

	result := &chainjson.ValidateAddressWalletResult{
		IsValid: isValid,
		IsMine:  isMine,
	}

	if isMine {
		result.Address = address
		// Get additional info
		info, err := w.GetAddressInfo(address)
		if err == nil {
			result.Account = info.Label
		}
	}

	return result, nil
}

// HandleSetTxFee handles the settxfee RPC command
func (w *Wallet) HandleSetTxFee(amount float64) (bool, error) {
	amountSat, err := chainutil.NewAmount(amount)
	if err != nil {
		return false, fmt.Errorf("invalid amount: %v", err)
	}

	w.SetTxFee(amountSat)
	return true, nil
}

// HandleWalletPassphrase handles the walletpassphrase RPC command
func (w *Wallet) HandleWalletPassphrase(passphrase string, timeout int64) error {
	return w.Unlock(passphrase, timeout)
}

// HandleWalletLock handles the walletlock RPC command
func (w *Wallet) HandleWalletLock() error {
	w.Lock()
	return nil
}

// HandleGetWalletInfo handles the getwalletinfo RPC command
func (w *Wallet) HandleGetWalletInfo() (*chainjson.GetWalletInfoResult, error) {
	result := &chainjson.GetWalletInfoResult{
		WalletName:         "default",
		WalletVersion:      1,
		TransactionCount:   len(w.transactions),
		KeyPoolSize:        len(w.keyPool),
		PrivateKeysEnabled: true,
		AvoidReuse:         false,
		PayTransactionFee:  w.txFee.ToFLC(),
	}

	return result, nil
}

// HandleListAccounts handles the listaccounts RPC command
func (w *Wallet) HandleListAccounts(minConf int) (map[string]float64, error) {
	// Simple implementation: return total balance under default account
	balance, err := w.GetBalance(minConf)
	if err != nil {
		return nil, err
	}

	accounts := make(map[string]float64)
	accounts[""] = balance.ToFLC()

	return accounts, nil
}

// HandleGetReceivedByAddress handles the getreceivedbyaddress RPC command
func (w *Wallet) HandleGetReceivedByAddress(address string, minConf int) (float64, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	var total chainutil.Amount

	// Sum up all UTXOs for this address
	for _, utxo := range w.utxos {
		if utxo.Address == address && utxo.Confirmations >= int64(minConf) {
			total += utxo.Amount
		}
	}

	return total.ToFLC(), nil
}

// HandleListReceivedByAddress handles the listreceivedbyaddress RPC command
func (w *Wallet) HandleListReceivedByAddress(minConf int, includeEmpty bool) ([]chainjson.ListReceivedByAddressResult, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	// Group UTXOs by address
	addressAmounts := make(map[string]chainutil.Amount)
	addressTxids := make(map[string][]string)

	for _, utxo := range w.utxos {
		if utxo.Confirmations >= int64(minConf) {
			addressAmounts[utxo.Address] += utxo.Amount
			addressTxids[utxo.Address] = append(addressTxids[utxo.Address], utxo.TxID)
		}
	}

	results := make([]chainjson.ListReceivedByAddressResult, 0)
	for _, addr := range w.GetAddresses() {
		amount := addressAmounts[addr]
		
		if !includeEmpty && amount == 0 {
			continue
		}

		info, _ := w.GetAddressInfo(addr)
		label := ""
		if info != nil {
			label = info.Label
		}

		result := chainjson.ListReceivedByAddressResult{
			Address:       addr,
			Account:       label,
			Amount:        amount.ToFLC(),
			Confirmations: 1, // Simplified
			TxIDs:         addressTxids[addr],
		}

		results = append(results, result)
	}

	return results, nil
}

// HandleSendFrom handles the sendfrom RPC command
func (w *Wallet) HandleSendFrom(fromAccount, toAddress string, amount float64, minConf int, comment, commentTo string) (string, error) {
	// For simplicity, treat this the same as sendtoaddress
	return w.HandleSendToAddress(toAddress, amount, comment, commentTo)
}

// HandleLockUnspent handles the lockunspent RPC command
func (w *Wallet) HandleLockUnspent(unlock bool, transactions []chainjson.TransactionInput) (bool, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	for _, txInput := range transactions {
		outpointStr := fmt.Sprintf("%s:%d", txInput.Txid, txInput.Vout)
		if utxo, ok := w.utxos[outpointStr]; ok {
			utxo.Spendable = unlock
		}
	}

	return true, nil
}

// HandleListLockUnspent handles the listlockunspent RPC command
func (w *Wallet) HandleListLockUnspent() ([]chainjson.TransactionInput, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	locked := make([]chainjson.TransactionInput, 0)

	for _, utxo := range w.utxos {
		if !utxo.Spendable {
			txHash, err := chainhash.NewHashFromStr(utxo.TxID)
			if err != nil {
				continue
			}

			locked = append(locked, chainjson.TransactionInput{
				Txid: txHash.String(),
				Vout: utxo.Vout,
			})
		}
	}

	return locked, nil
}
