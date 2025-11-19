// Copyright (c) 2024 The Flokicoin developers
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package main

import (
	"github.com/flokiorg/go-flokicoin/chainjson"
)

// Wallet RPC handler functions

// handleGetNewAddress implements the getnewaddress command.
func handleGetNewAddress(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.GetNewAddressCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	account := ""
	if c.Account != nil {
		account = *c.Account
	}

	return w.HandleGetNewAddress(account)
}

// handleGetBalance implements the getbalance command.
func handleGetBalance(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.GetBalanceCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	account := ""
	if c.Account != nil {
		account = *c.Account
	}

	minConf := 1
	if c.MinConf != nil {
		minConf = *c.MinConf
	}

	return w.HandleGetBalance(account, minConf)
}

// handleGetUnconfirmedBalance implements the getunconfirmedbalance command.
func handleGetUnconfirmedBalance(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	return w.HandleGetUnconfirmedBalance()
}

// handleSendToAddress implements the sendtoaddress command.
func handleSendToAddress(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.SendToAddressCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	comment := ""
	if c.Comment != nil {
		comment = *c.Comment
	}

	commentTo := ""
	if c.CommentTo != nil {
		commentTo = *c.CommentTo
	}

	return w.HandleSendToAddress(c.Address, c.Amount, comment, commentTo)
}

// handleSendMany implements the sendmany command.
func handleSendMany(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.SendManyCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	minConf := 1
	if c.MinConf != nil {
		minConf = *c.MinConf
	}

	comment := ""
	if c.Comment != nil {
		comment = *c.Comment
	}

	return w.HandleSendMany(c.FromAccount, c.Amounts, minConf, comment)
}

// handleListUnspent implements the listunspent command.
func handleListUnspent(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.ListUnspentCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	minConf := 1
	if c.MinConf != nil {
		minConf = *c.MinConf
	}

	maxConf := 9999999
	if c.MaxConf != nil {
		maxConf = *c.MaxConf
	}

	var addresses []string
	if c.Addresses != nil {
		addresses = *c.Addresses
	}

	return w.HandleListUnspent(minConf, maxConf, addresses)
}

// handleListTransactions implements the listtransactions command.
func handleListTransactions(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.ListTransactionsCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	account := ""
	if c.Account != nil {
		account = *c.Account
	}

	count := 10
	if c.Count != nil {
		count = *c.Count
	}

	from := 0
	if c.From != nil {
		from = *c.From
	}

	return w.HandleListTransactions(account, count, from)
}

// handleGetTransaction implements the gettransaction command.
func handleGetTransaction(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.GetTransactionCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	return w.HandleGetTransaction(c.Txid)
}

// handleImportPrivKey implements the importprivkey command.
func handleImportPrivKey(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.ImportPrivKeyCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	label := ""
	if c.Label != nil {
		label = *c.Label
	}

	rescan := true
	if c.Rescan != nil {
		rescan = *c.Rescan
	}

	err = w.HandleImportPrivKey(c.PrivKey, label, rescan)
	if err != nil {
		return nil, err
	}

	return nil, nil
}

// handleDumpPrivKey implements the dumpprivkey command.
func handleDumpPrivKey(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.DumpPrivKeyCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	return w.HandleDumpPrivKey(c.Address)
}

// handleGetAccountAddress implements the getaccountaddress command.
func handleGetAccountAddress(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.GetAccountAddressCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	return w.HandleGetAccountAddress(c.Account)
}

// handleGetAddressesByAccount implements the getaddressesbyaccount command.
func handleGetAddressesByAccount(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.GetAddressesByAccountCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	return w.HandleGetAddressesByAccount(c.Account)
}

// handleValidateAddressWallet implements the validateaddress command for wallet.
func handleValidateAddressWallet(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.ValidateAddressCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		// Return basic validation without wallet info
		return handleValidateAddress(s, cmd, closeChan)
	}

	return w.HandleValidateAddress(c.Address)
}

// handleSetTxFee implements the settxfee command.
func handleSetTxFee(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.SetTxFeeCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	return w.HandleSetTxFee(c.Amount)
}

// handleWalletPassphrase implements the walletpassphrase command.
func handleWalletPassphrase(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.WalletPassphraseCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	err = w.HandleWalletPassphrase(c.Passphrase, c.Timeout)
	if err != nil {
		return nil, err
	}

	return nil, nil
}

// handleWalletLock implements the walletlock command.
func handleWalletLock(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	err = w.HandleWalletLock()
	if err != nil {
		return nil, err
	}

	return nil, nil
}

// handleGetWalletInfo implements the getwalletinfo command.
func handleGetWalletInfo(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	return w.HandleGetWalletInfo()
}

// handleListAccounts implements the listaccounts command.
func handleListAccounts(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.ListAccountsCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	minConf := 1
	if c.MinConf != nil {
		minConf = *c.MinConf
	}

	return w.HandleListAccounts(minConf)
}

// handleGetReceivedByAddress implements the getreceivedbyaddress command.
func handleGetReceivedByAddress(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.GetReceivedByAddressCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	minConf := 1
	if c.MinConf != nil {
		minConf = *c.MinConf
	}

	return w.HandleGetReceivedByAddress(c.Address, minConf)
}

// handleListReceivedByAddress implements the listreceivedbyaddress command.
func handleListReceivedByAddress(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.ListReceivedByAddressCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	minConf := 1
	if c.MinConf != nil {
		minConf = *c.MinConf
	}

	includeEmpty := false
	if c.IncludeEmpty != nil {
		includeEmpty = *c.IncludeEmpty
	}

	return w.HandleListReceivedByAddress(minConf, includeEmpty)
}

// handleSendFrom implements the sendfrom command.
func handleSendFrom(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.SendFromCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	minConf := 1
	if c.MinConf != nil {
		minConf = *c.MinConf
	}

	comment := ""
	if c.Comment != nil {
		comment = *c.Comment
	}

	commentTo := ""
	if c.CommentTo != nil {
		commentTo = *c.CommentTo
	}

	return w.HandleSendFrom(c.FromAccount, c.ToAddress, c.Amount, minConf, comment, commentTo)
}

// handleLockUnspent implements the lockunspent command.
func handleLockUnspent(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.LockUnspentCmd)

	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	return w.HandleLockUnspent(c.Unlock, c.Transactions)
}

// handleListLockUnspent implements the listlockunspent command.
func handleListLockUnspent(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	w, err := s.walletMgr.GetDefaultWallet()
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Wallet not loaded: " + err.Error(),
		}
	}

	return w.HandleListLockUnspent()
}

// handleCreateWallet implements the createwallet command.
func handleCreateWallet(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	c := cmd.(*chainjson.CreateWalletCmd)

	_, err := s.walletMgr.CreateWallet(c.WalletName)
	if err != nil {
		return nil, &chainjson.RPCError{
			Code:    chainjson.ErrRPCWallet,
			Message: "Failed to create wallet: " + err.Error(),
		}
	}

	result := map[string]interface{}{
		"name":    c.WalletName,
		"warning": "",
	}

	return result, nil
}

// handleGetAccount implements the getaccount command.
func handleGetAccount(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	// Deprecated but for compatibility return empty account
	return "", nil
}

// handleSetAccount implements the setaccount command.
func handleSetAccount(s *rpcServer, cmd interface{}, closeChan <-chan struct{}) (interface{}, error) {
	// Deprecated but for compatibility return success
	return nil, nil
}

// init registers all wallet RPC handlers
func init() {
	// These will be registered when wallet is enabled
	walletRPCHandlers := map[string]commandHandler{
		"createwallet":          handleCreateWallet,
		"dumpprivkey":           handleDumpPrivKey,
		"getaccount":            handleGetAccount,
		"getaccountaddress":     handleGetAccountAddress,
		"getaddressesbyaccount": handleGetAddressesByAccount,
		"getbalance":            handleGetBalance,
		"getnewaddress":         handleGetNewAddress,
		"getreceivedbyaddress":  handleGetReceivedByAddress,
		"gettransaction":        handleGetTransaction,
		"getunconfirmedbalance": handleGetUnconfirmedBalance,
		"getwalletinfo":         handleGetWalletInfo,
		"importprivkey":         handleImportPrivKey,
		"listaccounts":          handleListAccounts,
		"listlockunspent":       handleListLockUnspent,
		"listreceivedbyaddress": handleListReceivedByAddress,
		"listtransactions":      handleListTransactions,
		"listunspent":           handleListUnspent,
		"lockunspent":           handleLockUnspent,
		"sendfrom":              handleSendFrom,
		"sendmany":              handleSendMany,
		"sendtoaddress":         handleSendToAddress,
		"setaccount":            handleSetAccount,
		"settxfee":              handleSetTxFee,
		"walletlock":            handleWalletLock,
		"walletpassphrase":      handleWalletPassphrase,
	}

	// Store for later registration
	for cmd, handler := range walletRPCHandlers {
		_ = cmd
		_ = handler
		// Will be added to rpcHandlersBeforeInit when wallet is enabled
	}
}

// registerWalletRPCCommands registers wallet RPC commands with the server
func registerWalletRPCCommands() {
	walletCommands := map[string]commandHandler{
		"createwallet":          handleCreateWallet,
		"dumpprivkey":           handleDumpPrivKey,
		"getaccount":            handleGetAccount,
		"getaccountaddress":     handleGetAccountAddress,
		"getaddressesbyaccount": handleGetAddressesByAccount,
		"getbalance":            handleGetBalance,
		"getnewaddress":         handleGetNewAddress,
		"getreceivedbyaddress":  handleGetReceivedByAddress,
		"gettransaction":        handleGetTransaction,
		"getunconfirmedbalance": handleGetUnconfirmedBalance,
		"getwalletinfo":         handleGetWalletInfo,
		"importprivkey":         handleImportPrivKey,
		"listaccounts":          handleListAccounts,
		"listlockunspent":       handleListLockUnspent,
		"listreceivedbyaddress": handleListReceivedByAddress,
		"listtransactions":      handleListTransactions,
		"listunspent":           handleListUnspent,
		"lockunspent":           handleLockUnspent,
		"sendfrom":              handleSendFrom,
		"sendmany":              handleSendMany,
		"sendtoaddress":         handleSendToAddress,
		"setaccount":            handleSetAccount,
		"settxfee":              handleSetTxFee,
		"walletlock":            handleWalletLock,
		"walletpassphrase":      handleWalletPassphrase,
	}

	for cmd, handler := range walletCommands {
		rpcHandlersBeforeInit[cmd] = handler
		// Remove from rpcAskWallet since we now handle it
		delete(rpcAskWallet, cmd)
	}
}
