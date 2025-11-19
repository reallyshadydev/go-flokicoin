// Copyright (c) 2024 The Flokicoin developers
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package wallet

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/flokiorg/go-flokicoin/chaincfg"
	"github.com/flokiorg/go-flokicoin/chaincfg/chainhash"
	"github.com/flokiorg/go-flokicoin/chainutil"
	"github.com/flokiorg/go-flokicoin/crypto"
	"github.com/flokiorg/go-flokicoin/txscript"
	"github.com/flokiorg/go-flokicoin/wire"
)

const (
	// defaultKeyPoolSize is the default size of the key pool
	defaultKeyPoolSize = 100

	// walletDbName is the name of the wallet database file
	walletDbName = "wallet.db"
)

var (
	// ErrWalletNotFound is returned when a wallet cannot be found
	ErrWalletNotFound = errors.New("wallet not found")

	// ErrWalletExists is returned when attempting to create a wallet that already exists
	ErrWalletExists = errors.New("wallet already exists")

	// ErrInsufficientFunds is returned when there are insufficient funds for a transaction
	ErrInsufficientFunds = errors.New("insufficient funds")

	// ErrAddressNotFound is returned when an address is not found in the wallet
	ErrAddressNotFound = errors.New("address not found in wallet")

	// ErrWalletLocked is returned when the wallet is locked
	ErrWalletLocked = errors.New("wallet is locked")
)

// UTXO represents an unspent transaction output
type UTXO struct {
	TxID          string             `json:"txid"`
	Vout          uint32             `json:"vout"`
	Address       string             `json:"address"`
	ScriptPubKey  []byte             `json:"scriptPubkey"`
	Amount        chainutil.Amount   `json:"amount"`
	Confirmations int64              `json:"confirmations"`
	Spendable     bool               `json:"spendable"`
	BlockHeight   int32              `json:"blockheight"`
}

// Transaction represents a wallet transaction
type Transaction struct {
	TxID          string           `json:"txid"`
	Amount        chainutil.Amount `json:"amount"`
	Fee           chainutil.Amount `json:"fee"`
	Confirmations int64            `json:"confirmations"`
	BlockHash     string           `json:"blockhash,omitempty"`
	BlockHeight   int32            `json:"blockheight,omitempty"`
	Time          int64            `json:"time"`
	TimeReceived  int64            `json:"timereceived"`
	Category      string           `json:"category"` // send, receive, generate
	Address       string           `json:"address,omitempty"`
}

// AddressInfo contains information about a wallet address
type AddressInfo struct {
	Address    string           `json:"address"`
	PrivateKey *crypto.PrivateKey `json:"-"`
	PublicKey  *crypto.PublicKey  `json:"-"`
	Label      string           `json:"label,omitempty"`
	Used       bool             `json:"used"`
	CreatedAt  time.Time        `json:"created_at"`
}

// walletData is the serializable wallet data
type walletData struct {
	Version     int                     `json:"version"`
	Addresses   map[string]*AddressInfo `json:"addresses"`
	PrivateKeys map[string]string       `json:"private_keys"` // address -> hex private key
	Labels      map[string]string       `json:"labels"`       // address -> label
	TxFee       int64                   `json:"tx_fee"`
	CreatedAt   time.Time               `json:"created_at"`
}

// Wallet represents a Flokicoin wallet
type Wallet struct {
	mu sync.RWMutex

	// dataDir is the directory where wallet data is stored
	dataDir string

	// chainParams are the chain parameters
	chainParams *chaincfg.Params

	// addresses maps address strings to address info
	addresses map[string]*AddressInfo

	// utxos maps outpoint strings to UTXOs
	utxos map[string]*UTXO

	// transactions maps txid to transactions
	transactions map[string]*Transaction

	// txFee is the transaction fee per KB
	txFee chainutil.Amount

	// locked indicates if the wallet is locked
	locked bool

	// passphrase is the wallet passphrase (only in memory when unlocked)
	passphrase string

	// keyPool is a pool of pre-generated keys
	keyPool []*AddressInfo

	// blockchain interface for querying chain state
	chain ChainClient
}

// ChainClient interface for blockchain queries
type ChainClient interface {
	GetBlockHeight() (int32, error)
	GetTransaction(txHash *chainhash.Hash) (*chainutil.Tx, error)
	GetRawTransaction(txHash *chainhash.Hash) (*chainutil.Tx, error)
	GetBlockHash(height int64) (*chainhash.Hash, error)
	GetBestBlockHash() (*chainhash.Hash, error)
	SendRawTransaction(tx *wire.MsgTx, allowHighFees bool) (*chainhash.Hash, error)
}

// Config contains wallet configuration
type Config struct {
	DataDir     string
	ChainParams *chaincfg.Params
	Chain       ChainClient
}

// Create creates a new wallet
func Create(cfg *Config) (*Wallet, error) {
	if cfg == nil {
		return nil, errors.New("config cannot be nil")
	}

	walletPath := filepath.Join(cfg.DataDir, walletDbName)
	if _, err := os.Stat(walletPath); err == nil {
		return nil, ErrWalletExists
	}

	w := &Wallet{
		dataDir:      cfg.DataDir,
		chainParams:  cfg.ChainParams,
		addresses:    make(map[string]*AddressInfo),
		utxos:        make(map[string]*UTXO),
		transactions: make(map[string]*Transaction),
		txFee:        chainutil.Amount(10000), // 0.0001 FLC default fee
		chain:        cfg.Chain,
		keyPool:      make([]*AddressInfo, 0, defaultKeyPoolSize),
	}

	// Create initial address
	_, err := w.NewAddress("")
	if err != nil {
		return nil, fmt.Errorf("failed to create initial address: %v", err)
	}

	// Save wallet
	if err := w.save(); err != nil {
		return nil, fmt.Errorf("failed to save wallet: %v", err)
	}

	return w, nil
}

// Load loads an existing wallet
func Load(cfg *Config) (*Wallet, error) {
	if cfg == nil {
		return nil, errors.New("config cannot be nil")
	}

	walletPath := filepath.Join(cfg.DataDir, walletDbName)
	if _, err := os.Stat(walletPath); os.IsNotExist(err) {
		return nil, ErrWalletNotFound
	}

	data, err := ioutil.ReadFile(walletPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read wallet file: %v", err)
	}

	var wData walletData
	if err := json.Unmarshal(data, &wData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal wallet data: %v", err)
	}

	w := &Wallet{
		dataDir:      cfg.DataDir,
		chainParams:  cfg.ChainParams,
		addresses:    make(map[string]*AddressInfo),
		utxos:        make(map[string]*UTXO),
		transactions: make(map[string]*Transaction),
		txFee:        chainutil.Amount(wData.TxFee),
		chain:        cfg.Chain,
		locked:       true, // Start locked
		keyPool:      make([]*AddressInfo, 0, defaultKeyPoolSize),
	}

	// Restore addresses with private keys
	for addr, privKeyHex := range wData.PrivateKeys {
		privKeyBytes, err := hex.DecodeString(privKeyHex)
		if err != nil {
			return nil, fmt.Errorf("failed to decode private key for %s: %v", addr, err)
		}

		privKey, _ := crypto.PrivKeyFromBytes(privKeyBytes)
		pubKey := privKey.PubKey()

		// Recreate address
		addressPubKeyHash, err := chainutil.NewAddressPubKeyHash(
			chainutil.Hash160(pubKey.SerializeCompressed()),
			cfg.ChainParams,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create address: %v", err)
		}

		addrInfo := &AddressInfo{
			Address:    addressPubKeyHash.EncodeAddress(),
			PrivateKey: privKey,
			PublicKey:  pubKey,
			Label:      wData.Labels[addr],
			CreatedAt:  wData.CreatedAt,
		}

		w.addresses[addrInfo.Address] = addrInfo
	}

	return w, nil
}

// NewAddress generates a new address
func (w *Wallet) NewAddress(label string) (chainutil.Address, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	// Generate new private key
	privKey, err := crypto.NewPrivateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate private key: %v", err)
	}

	pubKey := privKey.PubKey()

	// Create address from public key hash
	addressPubKeyHash, err := chainutil.NewAddressPubKeyHash(
		chainutil.Hash160(pubKey.SerializeCompressed()),
		w.chainParams,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create address: %v", err)
	}

	addrInfo := &AddressInfo{
		Address:    addressPubKeyHash.EncodeAddress(),
		PrivateKey: privKey,
		PublicKey:  pubKey,
		Label:      label,
		CreatedAt:  time.Now(),
	}

	w.addresses[addrInfo.Address] = addrInfo

	// Save wallet
	if err := w.save(); err != nil {
		return nil, fmt.Errorf("failed to save wallet: %v", err)
	}

	return addressPubKeyHash, nil
}

// GetAddresses returns all addresses in the wallet
func (w *Wallet) GetAddresses() []string {
	w.mu.RLock()
	defer w.mu.RUnlock()

	addresses := make([]string, 0, len(w.addresses))
	for addr := range w.addresses {
		addresses = append(addresses, addr)
	}

	return addresses
}

// GetAddressInfo returns information about an address
func (w *Wallet) GetAddressInfo(address string) (*AddressInfo, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	info, ok := w.addresses[address]
	if !ok {
		return nil, ErrAddressNotFound
	}

	return info, nil
}

// ImportPrivateKey imports a private key
func (w *Wallet) ImportPrivateKey(wif string, label string, rescan bool) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	// Decode WIF
	decodedWIF, err := chainutil.DecodeWIF(wif)
	if err != nil {
		return fmt.Errorf("failed to decode WIF: %v", err)
	}

	privKey, _ := crypto.PrivKeyFromBytes(decodedWIF.PrivKey.Serialize())
	pubKey := privKey.PubKey()

	// Create address
	addressPubKeyHash, err := chainutil.NewAddressPubKeyHash(
		chainutil.Hash160(pubKey.SerializeCompressed()),
		w.chainParams,
	)
	if err != nil {
		return fmt.Errorf("failed to create address: %v", err)
	}

	addrInfo := &AddressInfo{
		Address:    addressPubKeyHash.EncodeAddress(),
		PrivateKey: privKey,
		PublicKey:  pubKey,
		Label:      label,
		CreatedAt:  time.Now(),
	}

	w.addresses[addrInfo.Address] = addrInfo

	// Save wallet
	if err := w.save(); err != nil {
		return fmt.Errorf("failed to save wallet: %v", err)
	}

	// TODO: Implement rescan if requested

	return nil
}

// DumpPrivateKey exports a private key in WIF format
func (w *Wallet) DumpPrivateKey(address string) (string, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	if w.locked {
		return "", ErrWalletLocked
	}

	addrInfo, ok := w.addresses[address]
	if !ok {
		return "", ErrAddressNotFound
	}

	wif, err := chainutil.NewWIF(addrInfo.PrivateKey, w.chainParams, true)
	if err != nil {
		return "", fmt.Errorf("failed to create WIF: %v", err)
	}

	return wif.String(), nil
}

// GetBalance returns the wallet balance
func (w *Wallet) GetBalance(minConf int) (chainutil.Amount, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	var balance chainutil.Amount
	for _, utxo := range w.utxos {
		if utxo.Spendable && utxo.Confirmations >= int64(minConf) {
			balance += utxo.Amount
		}
	}

	return balance, nil
}

// GetUnconfirmedBalance returns the unconfirmed balance
func (w *Wallet) GetUnconfirmedBalance() (chainutil.Amount, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	var balance chainutil.Amount
	for _, utxo := range w.utxos {
		if utxo.Spendable && utxo.Confirmations == 0 {
			balance += utxo.Amount
		}
	}

	return balance, nil
}

// ListUnspent returns a list of unspent outputs
func (w *Wallet) ListUnspent(minConf, maxConf int, addresses []string) ([]*UTXO, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	addressMap := make(map[string]bool)
	for _, addr := range addresses {
		addressMap[addr] = true
	}

	unspent := make([]*UTXO, 0)
	for _, utxo := range w.utxos {
		// Filter by confirmations
		if utxo.Confirmations < int64(minConf) {
			continue
		}
		if maxConf > 0 && utxo.Confirmations > int64(maxConf) {
			continue
		}

		// Filter by address if specified
		if len(addressMap) > 0 && !addressMap[utxo.Address] {
			continue
		}

		if utxo.Spendable {
			unspent = append(unspent, utxo)
		}
	}

	return unspent, nil
}

// SendToAddress sends amount to the given address
func (w *Wallet) SendToAddress(address string, amount chainutil.Amount, comment string) (*chainhash.Hash, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.locked {
		return nil, ErrWalletLocked
	}

	// Validate address
	_, err := chainutil.DecodeAddress(address, w.chainParams)
	if err != nil {
		return nil, fmt.Errorf("invalid address: %v", err)
	}

	// Create transaction
	tx, err := w.createTransaction(map[string]chainutil.Amount{address: amount}, w.txFee)
	if err != nil {
		return nil, err
	}

	// Sign transaction
	if err := w.signTransaction(tx); err != nil {
		return nil, fmt.Errorf("failed to sign transaction: %v", err)
	}

	// Send transaction
	txHash, err := w.chain.SendRawTransaction(tx, false)
	if err != nil {
		return nil, fmt.Errorf("failed to send transaction: %v", err)
	}

	// Record transaction
	w.recordTransaction(tx, txHash, "send", address)

	return txHash, nil
}

// createTransaction creates a new transaction
func (w *Wallet) createTransaction(outputs map[string]chainutil.Amount, fee chainutil.Amount) (*wire.MsgTx, error) {
	// Calculate total output amount
	var totalOutput chainutil.Amount
	for _, amount := range outputs {
		totalOutput += amount
	}

	// Add fee
	totalNeeded := totalOutput + fee

	// Select UTXOs
	selectedUTXOs, selectedAmount, err := w.selectUTXOs(totalNeeded)
	if err != nil {
		return nil, err
	}

	// Create transaction
	tx := wire.NewMsgTx(wire.TxVersion)

	// Add inputs
	for _, utxo := range selectedUTXOs {
		txHash, err := chainhash.NewHashFromStr(utxo.TxID)
		if err != nil {
			return nil, fmt.Errorf("invalid tx hash: %v", err)
		}

		outPoint := wire.NewOutPoint(txHash, utxo.Vout)
		txIn := wire.NewTxIn(outPoint, nil, nil)
		tx.AddTxIn(txIn)
	}

	// Add outputs
	for address, amount := range outputs {
		addr, err := chainutil.DecodeAddress(address, w.chainParams)
		if err != nil {
			return nil, fmt.Errorf("invalid address %s: %v", address, err)
		}

		pkScript, err := txscript.PayToAddrScript(addr)
		if err != nil {
			return nil, fmt.Errorf("failed to create pkScript: %v", err)
		}

		txOut := wire.NewTxOut(int64(amount), pkScript)
		tx.AddTxOut(txOut)
	}

	// Add change output if needed
	change := selectedAmount - totalNeeded
	if change > 0 {
		// Get a change address (use first address for now)
		var changeAddr string
		for addr := range w.addresses {
			changeAddr = addr
			break
		}

		addr, err := chainutil.DecodeAddress(changeAddr, w.chainParams)
		if err != nil {
			return nil, fmt.Errorf("invalid change address: %v", err)
		}

		pkScript, err := txscript.PayToAddrScript(addr)
		if err != nil {
			return nil, fmt.Errorf("failed to create change pkScript: %v", err)
		}

		txOut := wire.NewTxOut(int64(change), pkScript)
		tx.AddTxOut(txOut)
	}

	return tx, nil
}

// selectUTXOs selects UTXOs to cover the given amount
func (w *Wallet) selectUTXOs(amount chainutil.Amount) ([]*UTXO, chainutil.Amount, error) {
	var selected []*UTXO
	var total chainutil.Amount

	for _, utxo := range w.utxos {
		if utxo.Spendable && utxo.Confirmations > 0 {
			selected = append(selected, utxo)
			total += utxo.Amount

			if total >= amount {
				return selected, total, nil
			}
		}
	}

	return nil, 0, ErrInsufficientFunds
}

// signTransaction signs a transaction
func (w *Wallet) signTransaction(tx *wire.MsgTx) error {
	for i, txIn := range tx.TxIn {
		// Find the UTXO for this input
		outpointStr := txIn.PreviousOutPoint.String()
		utxo, ok := w.utxos[outpointStr]
		if !ok {
			return fmt.Errorf("UTXO not found for input %d", i)
		}

		// Get private key for this address
		addrInfo, ok := w.addresses[utxo.Address]
		if !ok {
			return fmt.Errorf("address not found: %s", utxo.Address)
		}

		// Create signature script
		sigScript, err := txscript.SignatureScript(
			tx,
			i,
			utxo.ScriptPubKey,
			txscript.SigHashAll,
			addrInfo.PrivateKey,
			true,
		)
		if err != nil {
			return fmt.Errorf("failed to create signature for input %d: %v", i, err)
		}

		txIn.SignatureScript = sigScript
	}

	return nil
}

// recordTransaction records a transaction
func (w *Wallet) recordTransaction(tx *wire.MsgTx, txHash *chainhash.Hash, category, address string) {
	var amount chainutil.Amount

	// Calculate amount based on category
	if category == "send" {
		for _, txOut := range tx.TxOut {
			amount += chainutil.Amount(txOut.Value)
		}
		amount = -amount // Negative for sends
	} else {
		for _, txOut := range tx.TxOut {
			amount += chainutil.Amount(txOut.Value)
		}
	}

	txn := &Transaction{
		TxID:         txHash.String(),
		Amount:       amount,
		Confirmations: 0,
		Time:         time.Now().Unix(),
		TimeReceived: time.Now().Unix(),
		Category:     category,
		Address:      address,
	}

	w.transactions[txn.TxID] = txn
}

// SetTxFee sets the transaction fee
func (w *Wallet) SetTxFee(fee chainutil.Amount) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.txFee = fee
}

// GetTxFee returns the current transaction fee
func (w *Wallet) GetTxFee() chainutil.Amount {
	w.mu.RLock()
	defer w.mu.RUnlock()

	return w.txFee
}

// Lock locks the wallet
func (w *Wallet) Lock() {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.locked = true
	w.passphrase = ""
}

// Unlock unlocks the wallet with the given passphrase
func (w *Wallet) Unlock(passphrase string, timeout int64) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	// TODO: Implement actual encryption/decryption
	w.locked = false
	w.passphrase = passphrase

	// Auto-lock after timeout
	if timeout > 0 {
		go func() {
			time.Sleep(time.Duration(timeout) * time.Second)
			w.Lock()
		}()
	}

	return nil
}

// IsLocked returns whether the wallet is locked
func (w *Wallet) IsLocked() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()

	return w.locked
}

// save saves the wallet to disk
func (w *Wallet) save() error {
	wData := walletData{
		Version:     1,
		Addresses:   make(map[string]*AddressInfo),
		PrivateKeys: make(map[string]string),
		Labels:      make(map[string]string),
		TxFee:       int64(w.txFee),
		CreatedAt:   time.Now(),
	}

	for addr, info := range w.addresses {
		wData.Addresses[addr] = info
		wData.PrivateKeys[addr] = hex.EncodeToString(info.PrivateKey.Serialize())
		wData.Labels[addr] = info.Label
	}

	data, err := json.MarshalIndent(wData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal wallet data: %v", err)
	}

	walletPath := filepath.Join(w.dataDir, walletDbName)
	if err := ioutil.WriteFile(walletPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write wallet file: %v", err)
	}

	return nil
}

// AddUTXO adds a UTXO to the wallet
func (w *Wallet) AddUTXO(utxo *UTXO) {
	w.mu.Lock()
	defer w.mu.Unlock()

	outpointStr := fmt.Sprintf("%s:%d", utxo.TxID, utxo.Vout)
	w.utxos[outpointStr] = utxo
}

// RemoveUTXO removes a UTXO from the wallet
func (w *Wallet) RemoveUTXO(txid string, vout uint32) {
	w.mu.Lock()
	defer w.mu.Unlock()

	outpointStr := fmt.Sprintf("%s:%d", txid, vout)
	delete(w.utxos, outpointStr)
}

// ListTransactions returns a list of transactions
func (w *Wallet) ListTransactions(count int) []*Transaction {
	w.mu.RLock()
	defer w.mu.RUnlock()

	txns := make([]*Transaction, 0, len(w.transactions))
	for _, tx := range w.transactions {
		txns = append(txns, tx)
	}

	// Sort by time (most recent first)
	// TODO: Implement proper sorting

	if count > 0 && len(txns) > count {
		txns = txns[:count]
	}

	return txns
}

// GetTransaction returns a transaction by ID
func (w *Wallet) GetTransaction(txid string) (*Transaction, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	tx, ok := w.transactions[txid]
	if !ok {
		return nil, fmt.Errorf("transaction not found: %s", txid)
	}

	return tx, nil
}

// ValidateAddress validates if an address belongs to the wallet
func (w *Wallet) ValidateAddress(address string) (bool, bool, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	// Check if valid address format
	_, err := chainutil.DecodeAddress(address, w.chainParams)
	if err != nil {
		return false, false, nil
	}

	// Check if it's in wallet
	_, isMine := w.addresses[address]

	return true, isMine, nil
}
