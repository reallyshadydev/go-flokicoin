# Wallet

flokicoind now includes an integrated wallet for development and testing purposes.
The wallet provides full RPC functionality similar to Dogecoin, including address
management, transaction creation, and balance tracking.

## Security Notice

While the integrated wallet is functional, for production use and large amounts,
consider using a dedicated wallet application for enhanced security.

## Enabling the Wallet

To enable the integrated wallet, use the `--wallet` flag when starting flokicoind:

```bash
./flokicoind --wallet --createwallet
```

Flags:
- `--wallet`: Enable the integrated wallet functionality
- `--createwallet`: Automatically create a new wallet if one doesn't exist
- `--walletdir=<path>`: Specify a custom directory for wallet data (default: `<datadir>/wallet`)

## Wallet RPC Commands

The wallet supports the following RPC commands:

### Address Management
- `getnewaddress [account]` - Generate a new address
- `getaddressesbyaccount <account>` - List addresses for an account
- `validateaddress <address>` - Validate and get information about an address

### Balance and Transactions
- `getbalance [account] [minconf]` - Get wallet balance
- `getunconfirmedbalance` - Get unconfirmed balance
- `listtransactions [account] [count] [from]` - List recent transactions
- `gettransaction <txid>` - Get detailed transaction information
- `listunspent [minconf] [maxconf] [addresses]` - List unspent outputs

### Sending
- `sendtoaddress <address> <amount> [comment] [comment-to]` - Send to an address
- `sendmany <fromaccount> <amounts> [minconf] [comment]` - Send to multiple addresses
- `sendfrom <fromaccount> <toaddress> <amount> [minconf]` - Send from an account

### Key Management
- `dumpprivkey <address>` - Export private key in WIF format
- `importprivkey <privkey> [label] [rescan]` - Import a private key

### Wallet Management
- `getwalletinfo` - Get wallet information
- `walletpassphrase <passphrase> <timeout>` - Unlock wallet
- `walletlock` - Lock wallet
- `settxfee <amount>` - Set transaction fee
- `listaccounts [minconf]` - List account balances
- `listreceivedbyaddress [minconf] [includeempty]` - List received amounts by address

### Advanced
- `lockunspent <unlock> [transactions]` - Lock or unlock unspent outputs
- `listlockunspent` - List locked unspent outputs
- `createwallet <walletname>` - Create a new wallet

## Example Usage

### Create a New Address
```bash
flokicoin-cli getnewaddress
```

### Get Wallet Balance
```bash
flokicoin-cli getbalance
```

### Send Flokicoin
```bash
flokicoin-cli sendtoaddress FLCaddress123... 10.5
```

### List Transactions
```bash
flokicoin-cli listtransactions "" 10
```

### Export/Import Private Keys
```bash
# Export
flokicoin-cli dumpprivkey FLCaddress123...

# Import
flokicoin-cli importprivkey <WIF-private-key>
```

## Mining to Wallet Address

When mining is enabled with the wallet, you can specify a wallet address for mining rewards:

```bash
# Get a new address from wallet
ADDRESS=$(flokicoin-cli getnewaddress)

# Start mining to that address
flokicoind --wallet --createwallet --generate --miningaddr=$ADDRESS
```

## Wallet Data Location

By default, wallet data is stored in:
- Linux: `~/.flokicoind/data/wallet/`
- macOS: `~/Library/Application Support/Flokicoind/data/wallet/`
- Windows: `%LOCALAPPDATA%\Flokicoind\data\wallet\`

You can specify a custom location with `--walletdir=<path>`.

## Backup and Security

**Important**: Always backup your wallet data regularly!

1. Stop flokicoind
2. Backup the entire wallet directory
3. Store the backup securely

To restore:
1. Stop flokicoind
2. Replace the wallet directory with your backup
3. Restart flokicoind with `--wallet`

## Troubleshooting

### Wallet Not Found
If you get "wallet not found" errors, create a new wallet:
```bash
flokicoind --wallet --createwallet
```

### Wallet Locked
If operations fail due to a locked wallet, unlock it:
```bash
flokicoin-cli walletpassphrase <passphrase> <timeout-seconds>
```

### Insufficient Funds
Ensure your wallet has sufficient balance and that transactions have enough confirmations:
```bash
flokicoin-cli getbalance 0  # Include unconfirmed
flokicoin-cli listunspent 0  # List all UTXOs
```

