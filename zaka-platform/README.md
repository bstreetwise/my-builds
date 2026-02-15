# Zimbabwe Bitcoin Escrow Platform

A non-custodial P2P Bitcoin trading platform for Zimbabwe using Lightning Network HTLCs with automated 3-signature escrow and dispute resolution.

## Architecture Overview

```
┌─────────────────────────────────────────────────────────┐
│                    Web Dashboard (React)                 │
│              Mobile Wallet Integration (Breez)           │
└────────────────────┬────────────────────────────────────┘
                     │ HTTP/REST API
┌────────────────────▼────────────────────────────────────┐
│              Backend API Server (Go + gRPC)              │
│  ├─ Trade Service (Order Matching)                       │
│  ├─ HTLC Escrow Manager (Lightning Network)             │
│  ├─ Payment Gateway (EcoCash Integration)               │
│  ├─ Automated Dispute Resolver                          │
│  └─ User & Reputation System                            │
└────────────────┬──────────────┬──────────────┬───────────┘
                 │              │              │
        ┌────────▼──┐   ┌─────▼──────┐  ┌───┴───────────┐
        │ PostgreSQL │   │   Redis    │  │ LND Node+     │
        │  Database  │   │  Cache     │  │ Bitcoin Core  │
        └───────────┘   └────────────┘  └───────────────┘
```

## Key Features

- **Non-Custodial Escrow**: Uses Lightning Network HTLCs instead of multisig
- **3-Signature Pattern**: Sender (pays), Receiver (claims), Service (arbitrator)
- **Automated Disputes**: AI-driven resolution based on evidence and reputation
- **Zimbabwe-Ready**: Supports EcoCash, cash meetings, and local payment methods
- **Fast Settlement**: Trades settle in minutes via Lightning, not hours on-chain
- **Reputation System**: Trust levels (Bronze/Silver/Gold) based on trade history

## Tech Stack

**Backend**:
- Go 1.21
- lnd (Lightning Network Daemon)
- PostgreSQL (trade data, users, disputes)
- Redis (caching, rate limiting)
- gRPC (lnd integration)

**Frontend**:
- React 18
- React Router (navigation)
- Axios (API calls)
- React Countdown (timer components)
- QRCode.react (Lightning invoice visualization)

**Mobile Integration**:
- Breez SDK (abstraction layer for Lightning)
- Deep linking (lightning://, ecocash://)

**Infrastructure**:
- Docker & Docker Compose
- Kubernetes-ready (minimal helm charts in progress)
- Prometheus + Grafana monitoring

## Quick Start

### Prerequisites

- Docker & Docker Compose
- Go 1.21+ (for local development)
- Node.js 18+ (for web dashboard)
- Bitcoin Core (optional, included in docker-compose)

### Running with Docker Compose (Recommended)

```bash
cd /home/satsinaction/Documents/my-builds/zaka-platform

# Copy environment template
cp .env.example .env

# Start all services
docker-compose -f infra/docker-compose.yml up -d

# Check logs
docker-compose -f infra/docker-compose.yml logs -f backend
docker-compose -f infra/docker-compose.yml logs -f web

# Access services
# Backend API: http://localhost:8080
# Web Dashboard: http://localhost:3000
# LND REST: http://localhost:8081
# PostgreSQL: localhost:5432
# Redis: localhost:6379
```

### Running Backend Locally (Development)

```bash
cd backend

# Install dependencies
go mod download

# Set env variables
export DB_HOST=localhost
export DB_PORT=5432
export BITCOIN_NETWORK=testnet3

# Initialize database (requires PostgreSQL running)
go run ./cmd/server.go

# Server starts on http://localhost:8080
```

### Running Frontend Locally (Development)

```bash
cd web

# Install dependencies
npm install

# Start dev server
npm start

# Opens http://localhost:3000
```

## API Endpoints

### Users
- `POST /api/users` - Register/login user
- `GET /api/users/{id}` - Get user profile
- `PUT /api/users/{id}/profile` - Update profile
- `GET /api/users/{id}/reputation` - Get reputation stats
- `GET /api/users/{id}/stats` - Get trade statistics

### Trades
- `GET /api/trades` - List open orders
- `POST /api/trades` - Create order
- `GET /api/trades/{id}` - Get trade details
- `POST /api/trades/{id}/match` - Accept counterparty
- `POST /api/trades/{id}/start` - Generate HTLC invoice
- `POST /api/trades/{id}/confirm-fiat` - Confirm fiat receipt
- `POST /api/trades/{id}/settle` - Settle HTLC

### HTLC/Escrow
- `POST /api/escrow/{tradeId}/create` - Create escrow
- `GET /api/escrow/{tradeId}/invoice` - Get Lightning invoice
- `GET /api/escrow/{tradeId}/status` - Check HTLC status

### Payments
- `POST /api/payments/verify` - Verify EcoCash payment
- `GET /api/payments/ecocash/status` - Check payment status

### Disputes
- `POST /api/disputes` - Create dispute
- `GET /api/disputes/{id}` - Get dispute details
- `POST /api/disputes/{id}/resolve` - Resolve dispute (manual)

## Trade Flow

1. **Order Creation**: Buyer/Seller posts order (amount, price, payment method)
2. **Matching**: Counterparty accepts, trade marked as "matched"
3. **HTLC Generation**: Buyer generates Lightning invoice, seller shares it
4. **Payment Lock**: Buyer sends BTC via Lightning, HTLC locked in channels
5. **Fiat Confirmation**: Seller confirms fiat payment receipt (EcoCash/cash)
6. **Preimage Reveal**: Service reveals HTLC preimage, settling payment
7. **Settlement**: BTC transferred to buyer, trade marked "settled"

### Dispute Scenarios

**Buyer claims no BTC received**:
- Check: HTLC timeout? → Refund buyer
- Check: Buyer reputation high (gold)? → Auto-refund
- Check: Seller has dispute pattern? → Refund buyer
- Else: Escalate to manual review

**Seller claims no fiat received**:
- Check: EcoCash webhook confirmed? → Release BTC
- Check: Seller reputation high (gold)? → Auto-release
- Check: Buyer has chargeback pattern? → Refund and penalize buyer
- Else: Escalate to manual review

**Fiat payment reversed**:
- Automated logic: Mark as unresolvable, flag for investigation
- Manual intervention: Investigate blockchain + banking records
- Outcome: Likely loss for platform (seller compensation from reserve)

## Reputation System

**Bronze** (0-10 trades):
- Default level for new users
- Lower auto-approval limits
- Manual review more frequent

**Silver** (10-50 trades):
- 90%+ success rate
- Higher auto-approval confidence
- Faster dispute resolution

**Gold** (50+ trades):
- 95%+ success rate
- Auto-approval for most dispute categories
- Highest trust in AI resolution

Reputation updates:
- Successful trade: +1 to success_count
- Disputed trade: +1 to dispute_count
- Ban detection: is_banned = true

## Key Implementation Details

### HTLC Escrow (Pure Lightning)

Instead of on-chain 3-of-3 multisig, we use HTLC conditional payment paths:

```
Buyer Invoice:
├─ PaymentHash: SHA256(preimage)
├─ Amount: BTC amount in sats
├─ Expiry: 30 minutes
└─ Description: Trade ID

HTLC Settlement:
├─ Condition: Seller reveals preimage (knows it)
├─ Payment locked until fiat confirmed
├─ Service holds preimage in secure key manager
└─ Reveals preimage → HTLC settles → BTC transferred
```

### Automated Dispute Logic

```golang
// internal/dispute/resolver.go
func (dr *DisputeResolver) AutoResolveDispute(dispute) (bool, error) {
    switch dispute.Category {
    case "buyer_no_fiat":
        return resolveBuyerNoFiat(…)
    case "seller_no_btc":
        return resolveSellerNoBTC(…)
    case "fiat_reversed":
        return resolveFiatReversed(…)
    case "htlc_timeout":
        return resolveHTLCTimeout(…)
    }
}
```

Factors checked:
- HTLC/payment blockchain state
- User reputation scores
- Dispute pattern detection
- EcoCash webhook confirmations
- Telegram chat timestamps (for cash meetings)

### Zimbabwe-Specific Features

**EcoCash Integration**:
- Webhook listener for payment confirmations
- Real-time verification
- Fallback to manual confirmation (screenshot upload)

**Cash Meeting Mode**:
- Geotagged photo proof
- Telegram timestamp matching
- Manual verification by service (reputation-weighted)
- Suitable for rural areas with no mobile money

**Local Currency Support**:
- ZWL (primary)
- USD (peer trading)
- GBP (international traders)
- Real-time rate conversion

## Testing

### Unit Tests (Go)

```bash
cd backend
go test ./... -v
go test ./internal/dispute -run TestAutoResolve
```

### Integration Tests (Postman/API)

```bash
# Start local stack
docker-compose -f infra/docker-compose.yml up -d

# Import Postman collection (in progress)
# Tests: happy path, timeout, dispute, force-close
```

### Load Testing

```bash
# Simulate 100 concurrent trades
go run ./tests/load_test.go -trades=100 -disputes=10
```

## Security Considerations

⚠️ **PRODUCTION CHECKLIST**:

- [ ] Move escrow preimage to hardware security module (HSM)
- [ ] Implement TLS for all gRPC connections
- [ ] Add rate limiting on REST API
- [ ] Enable database encryption at rest
- [ ] Rotate keys quarterly
- [ ] Enable audit logging for all fund movements
- [ ] Implement KYC/AML checks (regulatory requirement)
- [ ] Use staging testnet before mainnet deployment
- [ ] Contract security audit by reputable firm

## Monitoring & Operations

### Prometheus Metrics

```
escrow_htlc_created_total
escrow_htlc_settled_total
escrow_dispute_resolved_total
escrow_payment_reversal_count
lnd_channel_balance_sats
db_query_duration_seconds
```

### Health Checks

```bash
# Backend
curl http://localhost:8080/health

# lnd
lncli getinfo

# Bitcoin
bitcoin-cli getblockcount
```

## Roadmap

**Phase 1** (Current):
- ✅ Core HTLC escrow
- ✅ Trade matching
- ✅ Dispute resolution
- ✅ Web dashboard

**Phase 2** (Q2 2026):
- [ ] Mobile app (iOS/Android with Breez SDK)
- [ ] Multi-sig backup escrow (on-chain fallback)
- [ ] Fiat on-ramp via Stripe/MoneyGram
- [ ] Bot trading integration

**Phase 3** (Q3 2026):
- [ ] Regional expansion (South Africa, Nigeria)
- [ ] Stablecoin support (USDC, USDT)
- [ ] API for merchant integrations
- [ ] Insurance pool for disputed trades

## Support & Community

- **Discord**: Link to community server
- **GitHub Issues**: Report bugs
- **Email**: support@zimbabweescrow.local

## License

MIT License - See LICENSE file

---

**Built with ⚡ for Zimbabwe**
