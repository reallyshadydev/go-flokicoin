// Copyright (c) 2024 The Flokicoin developers
// Use of this source code is governed by an ISC
// license that can be found in the LICENSE file.

package wallet

import (
	"fmt"
	"sync"
)

// Manager manages multiple wallets
type Manager struct {
	mu sync.RWMutex

	// wallets maps wallet names to wallet instances
	wallets map[string]*Wallet

	// defaultWallet is the default wallet name
	defaultWallet string

	// cfg is the wallet configuration
	cfg *Config
}

// NewManager creates a new wallet manager
func NewManager(cfg *Config) *Manager {
	return &Manager{
		wallets: make(map[string]*Wallet),
		cfg:     cfg,
	}
}

// CreateWallet creates a new wallet with the given name
func (m *Manager) CreateWallet(name string) (*Wallet, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.wallets[name]; exists {
		return nil, fmt.Errorf("wallet %s already exists", name)
	}

	wallet, err := Create(m.cfg)
	if err != nil {
		return nil, err
	}

	m.wallets[name] = wallet

	// Set as default if it's the first wallet
	if m.defaultWallet == "" {
		m.defaultWallet = name
	}

	return wallet, nil
}

// LoadWallet loads an existing wallet
func (m *Manager) LoadWallet(name string) (*Wallet, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.wallets[name]; exists {
		return nil, fmt.Errorf("wallet %s is already loaded", name)
	}

	wallet, err := Load(m.cfg)
	if err != nil {
		return nil, err
	}

	m.wallets[name] = wallet

	// Set as default if it's the first wallet
	if m.defaultWallet == "" {
		m.defaultWallet = name
	}

	return wallet, nil
}

// GetWallet returns a wallet by name
func (m *Manager) GetWallet(name string) (*Wallet, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if name == "" {
		name = m.defaultWallet
	}

	wallet, ok := m.wallets[name]
	if !ok {
		return nil, fmt.Errorf("wallet %s not found", name)
	}

	return wallet, nil
}

// GetDefaultWallet returns the default wallet
func (m *Manager) GetDefaultWallet() (*Wallet, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.defaultWallet == "" {
		return nil, fmt.Errorf("no default wallet set")
	}

	wallet, ok := m.wallets[m.defaultWallet]
	if !ok {
		return nil, fmt.Errorf("default wallet not found")
	}

	return wallet, nil
}

// SetDefaultWallet sets the default wallet
func (m *Manager) SetDefaultWallet(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.wallets[name]; !ok {
		return fmt.Errorf("wallet %s not found", name)
	}

	m.defaultWallet = name
	return nil
}

// UnloadWallet unloads a wallet
func (m *Manager) UnloadWallet(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.wallets[name]; !ok {
		return fmt.Errorf("wallet %s not found", name)
	}

	delete(m.wallets, name)

	// Clear default if it was the default wallet
	if m.defaultWallet == name {
		m.defaultWallet = ""
		// Set a new default if there are other wallets
		for walletName := range m.wallets {
			m.defaultWallet = walletName
			break
		}
	}

	return nil
}

// ListWallets returns a list of loaded wallet names
func (m *Manager) ListWallets() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	names := make([]string, 0, len(m.wallets))
	for name := range m.wallets {
		names = append(names, name)
	}

	return names
}

// HasWallets returns true if any wallets are loaded
func (m *Manager) HasWallets() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.wallets) > 0
}
