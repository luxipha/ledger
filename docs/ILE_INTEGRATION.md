# ILE Platform Formance Ledger Integration

This document describes the custom integration between Formance Ledger and the ILE Platform.

## Overview

The ILE Platform integration provides custom API endpoints tailored for the ILE Platform's accounting needs, including:

- User balance management
- Internal P2P transfers
- Transaction history
- External deposits and withdrawals
- JWT-based authentication
- Webhook notifications

## Architecture

```
┌─────────────────┐
│  ILE Platform   │
│   (Node.js)     │
└────────┬────────┘
         │ JWT Auth
         ▼
┌─────────────────┐
│  Formance       │
│  Ledger + ILE   │
│  Integration    │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│   PostgreSQL    │
└─────────────────┘
```

## Account Structure

### Account Naming Convention

- **User Accounts**: `users:{userId}` (MongoDB User._id)
- **External Sources**: `external:circle`, `external:flutterwave`, `external:paystack`
- **Platform Accounts**: `platform:fees`, `platform:reserves`

### Example

```
users:507f1f77bcf86cd799439011  → ILE user account
external:circle                 → Circle payment gateway
platform:fees                   → Platform fee collection account
```

## Transaction Types

| Type | Description | Example Flow |
|------|-------------|--------------|
| `deposit` | External deposit | `external:circle` → `users:{id}` |
| `withdrawal` | Withdrawal to external | `users:{id}` → `external:flutterwave` |
| `p2p_send` / `p2p_receive` | Internal transfers | `users:{id1}` → `users:{id2}` |
| `investment` | Property investment | `users:{id}` → Property account |
| `dividend` | Property dividend | Property account → `users:{id}` |
| `fee` | Platform fee | `users:{id}` → `platform:fees` |
| `bonus` | User bonus/reward | `platform:reserves` → `users:{id}` |
| `sale` | Property token sale | Property account → `users:{id}` |

## Supported Currencies

| Currency | Precision | Min Amount | Max Withdrawal |
|----------|-----------|------------|----------------|
| USDC | 6 | $1 (1,000,000) | No limit |
| ETH | 18 | 0.001 ETH | No limit |
| NGN | 2 | ₦1 (100) | ₦1,000,000 |
| USD | 2 | $1 (100) | No limit |
| GBP | 2 | £1 (100) | No limit |
| EUR | 2 | €1 (100) | No limit |

## API Endpoints

All endpoints are under `/{ledger}/ile/`

### User Balance Management

#### Get User Balance (Single Currency)
```http
GET /{ledger}/ile/users/{userID}/balance/{currency}
```

**Response:**
```json
{
  "data": {
    "user_id": "507f1f77bcf86cd799439011",
    "currency": "USDC",
    "balance": "1000000000",
    "account": "users:507f1f77bcf86cd799439011"
  }
}
```

#### Get All User Balances
```http
GET /{ledger}/ile/users/{userID}/balances
```

**Response:**
```json
{
  "data": {
    "user_id": "507f1f77bcf86cd799439011",
    "account": "users:507f1f77bcf86cd799439011",
    "balances": {
      "USDC": "1000000000",
      "NGN": "50000",
      "ETH": "500000000000000000"
    }
  }
}
```

#### Credit User Account
```http
POST /{ledger}/ile/users/{userID}/credit
```

**Request:**
```json
{
  "amount": "1000000",
  "currency": "USDC",
  "type": "deposit",
  "provider": "circle",
  "reference": "circle_tx_123",
  "metadata": {
    "external_tx_id": "circle_abc123",
    "payment_method": "bank_transfer"
  }
}
```

#### Debit User Account
```http
POST /{ledger}/ile/users/{userID}/debit
```

**Request:**
```json
{
  "amount": "500000",
  "currency": "USDC",
  "type": "withdrawal",
  "destination": "external:flutterwave",
  "reference": "withdrawal_456",
  "metadata": {
    "bank_account": "1234567890",
    "bank_code": "044"
  }
}
```

### Internal Transfers

#### P2P Transfer
```http
POST /{ledger}/ile/transfers/internal
```

**Request:**
```json
{
  "from_user_id": "507f1f77bcf86cd799439011",
  "to_user_id": "507f1f77bcf86cd799439012",
  "amount": "100000",
  "currency": "NGN",
  "chat_id": "chat_789",
  "message": "Thanks for dinner!",
  "reference": "p2p_transfer_101",
  "metadata": {
    "category": "social"
  }
}
```

#### Bulk Transfers
```http
POST /{ledger}/ile/transfers/bulk
```

**Request:**
```json
{
  "transfers": [
    {
      "from_user_id": "507f1f77bcf86cd799439011",
      "to_user_id": "507f1f77bcf86cd799439012",
      "amount": "100000",
      "currency": "NGN",
      "reference": "bulk_1"
    },
    {
      "from_user_id": "507f1f77bcf86cd799439011",
      "to_user_id": "507f1f77bcf86cd799439013",
      "amount": "200000",
      "currency": "NGN",
      "reference": "bulk_2"
    }
  ]
}
```

**Response:**
```json
{
  "data": {
    "total": 2,
    "success": 2,
    "failed": 0,
    "results": [
      {
        "index": 0,
        "success": true,
        "transaction_id": 12345
      },
      {
        "index": 1,
        "success": true,
        "transaction_id": 12346
      }
    ]
  }
}
```

### Transaction History

#### Get User History
```http
GET /{ledger}/ile/users/{userID}/history?limit=50&type=p2p_transfer&currency=NGN
```

**Query Parameters:**
- `limit`: Number of transactions (max 100, default 50)
- `type`: Filter by transaction type
- `currency`: Filter by currency
- `cursor`: Pagination cursor

**Response:**
```json
{
  "data": {
    "user_id": "507f1f77bcf86cd799439011",
    "account": "users:507f1f77bcf86cd799439011",
    "history": [
      {
        "transaction_id": 12345,
        "type": "p2p_transfer",
        "amount": "100000",
        "currency": "NGN",
        "direction": "debit",
        "counterparty": "users:507f1f77bcf86cd799439012",
        "timestamp": "2025-11-07T10:30:00Z",
        "reference": "p2p_transfer_101",
        "description": "P2P transfer from ...",
        "chat_id": "chat_789",
        "message": "Thanks for dinner!"
      }
    ],
    "count": 1,
    "has_more": false
  }
}
```

#### Get History by Type
```http
GET /{ledger}/ile/users/{userID}/history/{type}
```

## Authentication

### JWT Authentication

All requests require a valid JWT token in the `Authorization` header:

```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**JWT Claims:**
```json
{
  "id": "507f1f77bcf86cd799439011",
  "email": "user@example.com",
  "role": "user",
  "iss": "ile-platform",
  "exp": 1699347600
}
```

**Supported Roles:**
- `user`: Regular user
- `merchant`: Merchant account
- `developer`: API developer
- `admin`: Platform administrator

### Environment Variables

```bash
ILE_JWT_SECRET=your_jwt_secret_here
ILE_JWT_ISSUER=ile-platform
```

## Webhooks

### Configuration

```bash
ILE_WEBHOOK_URL=https://api.ile.africa/api/formance/webhook
ILE_WEBHOOK_SECRET=your_webhook_secret_here
```

### Webhook Events

#### Transaction Committed
```json
{
  "type": "TRANSACTION_COMMITTED",
  "ledger": "ile_ledger",
  "timestamp": "2025-11-07T10:30:00Z",
  "data": {
    "transaction": {
      "id": 12345,
      "postings": [...],
      "metadata": {...}
    }
  }
}
```

#### Balance Updated
```json
{
  "type": "BALANCE_UPDATED",
  "ledger": "ile_ledger",
  "timestamp": "2025-11-07T10:30:00Z",
  "data": {
    "user_id": "507f1f77bcf86cd799439011",
    "balances": {
      "USDC": "1000000000",
      "NGN": "50000"
    }
  }
}
```

### Webhook Verification

Webhooks include an HMAC-SHA256 signature in the `X-Webhook-Signature` header:

```go
import (
    "crypto/hmac"
    "crypto/sha256"
    "encoding/hex"
)

func verifyWebhook(secret string, body []byte, signature string) bool {
    mac := hmac.New(sha256.New, []byte(secret))
    mac.Write(body)
    expected := hex.EncodeToString(mac.Sum(nil))
    return hmac.Equal([]byte(signature), []byte(expected))
}
```

## Client SDK

### Go Client

```go
import "github.com/formancehq/ledger/pkg/ileclient"

client := ileclient.NewClient(
    "https://ledger.formance.com",
    "ile_ledger",
    "your_api_key",
)

// Get user balance
balance, err := client.GetUserBalance(ctx, "507f1f77bcf86cd799439011", "USDC")

// Credit user
tx, err := client.CreditUser(ctx, "507f1f77bcf86cd799439011", ileclient.CreditUserRequest{
    Amount:    "1000000",
    Currency:  "USDC",
    Type:      "deposit",
    Provider:  "circle",
    Reference: "tx_123",
})

// Internal transfer
tx, err := client.InternalTransfer(ctx, ileclient.InternalTransferRequest{
    FromUserID: "507f1f77bcf86cd799439011",
    ToUserID:   "507f1f77bcf86cd799439012",
    Amount:     "100000",
    Currency:   "NGN",
    Reference:  "p2p_123",
})
```

## Monitoring

### Prometheus Metrics

```
# Transfer metrics
formance_ledger_ile_transfers_total{type="p2p_transfer",currency="NGN",status="success"}
formance_ledger_ile_transfer_amount_total{currency="NGN",type="p2p_transfer"}

# API metrics
formance_ledger_ile_api_request_duration_seconds{method="POST",endpoint="/ile/users/:id/credit",status="200"}

# Webhook metrics
formance_ledger_ile_webhooks_sent_total{event_type="TRANSACTION_COMMITTED",status="success"}

# Error metrics
formance_ledger_ile_transaction_errors_total{error_type="insufficient_funds",transaction_type="withdrawal"}
formance_ledger_ile_auth_errors_total{error_type="invalid_token"}
```

## Error Handling

### Common Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `VALIDATION` | 400 | Request validation failed |
| `INSUFFICIENT_FUND` | 400 | Insufficient balance |
| `CONFLICT` | 409 | Duplicate reference |
| `UNAUTHORIZED` | 401 | Invalid or missing auth |
| `NOT_FOUND` | 404 | Resource not found |

### Error Response Format

```json
{
  "error": "INSUFFICIENT_FUND",
  "message": "Insufficient balance for transaction"
}
```

## Testing

Run integration tests:

```bash
go test ./internal/ile/... -v
go test ./pkg/ileclient/... -v
```

## Performance Considerations

1. **Indexing**: User account lookups use indexed queries
2. **Pagination**: History endpoints support cursor-based pagination
3. **Caching**: Balance queries can be cached client-side
4. **Bulk Operations**: Use bulk transfer endpoint for multiple transfers

## Security

1. **JWT Validation**: All requests validate JWT signatures
2. **Webhook Signatures**: All webhooks include HMAC signatures
3. **TLS Required**: Production environments require HTTPS
4. **Rate Limiting**: Consider implementing rate limits at API gateway

## Migration from Existing System

To migrate from your existing ledger service:

1. Map User._id to `users:{_id}` accounts
2. Convert transaction history to Formance format
3. Update balance queries to use new endpoints
4. Replace ledgerService.creditUser() with ILE API
5. Replace ledgerService.debitUser() with ILE API
6. Replace ledgerService.internalTransfer() with ILE API

## Support

For questions or issues:
- GitHub Issues: https://github.com/formancehq/ledger/issues
- Documentation: https://docs.formance.com
