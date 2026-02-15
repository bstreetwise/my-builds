# Technical Specification

Complete technical design document for the Zimbabwe Bitcoin Escrow Platform.

## 1. System Architecture

### 1.1 High-Level Architecture

```
┌─────────────────────────────────────────────────────────┐
│                  Users & Traders                         │
│         ┌─────────────────┬──────────────────┐          │
│         ▼                 ▼                  ▼          │
│   Web Browser      Mobile (Breez)      Telegram Bot     │
└─────────────────────────────────────────────────────────┘
            │                                │
            │ HTTPS/REST API                 │ Webhooks
            ▼                                ▼
┌─────────────────────────────────────────────────────────┐
│              Backend API Server (Go)                     │
│  ├─ Trade Service (Order matching)                       │
│  ├─ HTLC Service (Lightning escrow)                     │
│  ├─ Payment Gateway (EcoCash)                           │
│  ├─ Dispute Resolver (AI + Rules)                       │
│  └─ User Service (Reputation)                           │
└────────────────┬──────────────┬──────────────┬───────────┘
                 │              │              │
        ┌────────▼──┐   ┌─────▼──────┐  ┌───┴────────────┐
        │ PostgreSQL │   │   Redis    │  │ LND Node+      │
        │  Database  │   │  Cache     │  │ Bitcoin Core   │
        └───────────┘   └────────────┘  └────────────────┘
```

### 1.2 Key Design Decisions

| Decision | Rationale | Alternative |
|----------|-----------|-------------|
| **Pure Lightning HTLC** | Faster than on-chain, lower fees, instant settlement | On-chain multisig (slower, $50+ fees) |
| **Preimage as Contract** | Payment hash = escrow lock, preimage = settlement trigger | 3-of-3 multisig (complex, requires 3 keys) |
| **PostgreSQL** | ACID compliance for financial data, mature, scalable | MongoDB (no transactions), SQLite (single-threaded) |
| **Go Backend** | Fast, concurrent, minimal memory, lnd integration | Node.js (slower), Python (memory-heavy) |
| **React Frontend** | Component reusability, large ecosystem, SPA speed | Vue/Angular (similar, different trade-offs) |
| **Automated Disputes** | 80% resolution rate, no manual bottleneck, 24/7 availability | Manual review (slow, requires staff) |
| **EcoCash Integration** | Dominant mobile money in Zimbabwe | Bank transfers (slower, limited access) |

## 2. Data Model

### 2.1 Trade Schema

```sql
CREATE TABLE trades (
    id UUID PRIMARY KEY,
    buyer_id UUID NOT NULL REFERENCES users(id),
    seller_id UUID REFERENCES users(id),  -- NULL until matched
    order_type VARCHAR(10) NOT NULL,       -- 'buy' or 'sell'
    amount_btc DECIMAL(16,8) NOT NULL,     -- in satoshis
    amount_fiat DECIMAL(16,2) NOT NULL,    -- in ZWL
    currency VARCHAR(3) NOT NULL,          -- ZWL, USD, GBP
    payment_method VARCHAR(20) NOT NULL,   -- 'ecocash' or 'cash_meeting'
    exchange_rate DECIMAL(16,2) NOT NULL,  -- sat per unit fiat
    status VARCHAR(20) NOT NULL,           -- created,matched,escrow,confirmed,settled,disputed,cancelled
    htlc_id UUID REFERENCES htlcs(id),
    dispute_id UUID REFERENCES disputes(id),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP,
    settled_at TIMESTAMP
);

CREATE INDEX idx_trades_status ON trades(status);
CREATE INDEX idx_trades_buyer ON trades(buyer_id);
CREATE INDEX idx_trades_seller ON trades(seller_id);
CREATE INDEX idx_trades_created ON trades(created_at DESC);
```

### 2.2 User Schema

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY,
    telegram_id BIGINT UNIQUE NOT NULL,
    display_name VARCHAR(100) NOT NULL,
    avatar_url TEXT,
    bio TEXT,
    reputation_score DECIMAL(8,2) DEFAULT 0,
    reputation_rank VARCHAR(10) DEFAULT 'bronze',  -- bronze, silver, gold
    total_trades INT DEFAULT 0,
    successful_trades INT DEFAULT 0,
    disputed_trades INT DEFAULT 0,
    is_banned BOOLEAN DEFAULT FALSE,
    ban_reason TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    last_active TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_users_telegram_id ON users(telegram_id);
CREATE INDEX idx_users_reputation ON users(reputation_rank);
```

### 2.3 HTLC Schema

```sql
CREATE TABLE htlcs (
    id UUID PRIMARY KEY,
    trade_id UUID NOT NULL REFERENCES trades(id),
    payment_hash VARCHAR(64) NOT NULL UNIQUE,
    payment_preimage VARCHAR(64),          -- NULL until revealed
    amount_sats BIGINT NOT NULL,
    status VARCHAR(20) NOT NULL,           -- locked, locked_settled, settled, expired, failed
    invoice_string TEXT NOT NULL,          -- Full BOLT11 invoice
    created_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL,
    revealed_at TIMESTAMP,                 -- When preimage was revealed
    failed_reason TEXT                     -- If payment failed
);

CREATE INDEX idx_htlcs_status ON htlcs(status);
CREATE INDEX idx_htlcs_expiry ON htlcs(expires_at);
CREATE INDEX idx_htlcs_trade ON htlcs(trade_id);
```

### 2.4 Dispute Schema

```sql
CREATE TABLE disputes (
    id UUID PRIMARY KEY,
    trade_id UUID NOT NULL REFERENCES trades(id) UNIQUE,
    initiated_by UUID NOT NULL REFERENCES users(id),
    category VARCHAR(30) NOT NULL,        -- buyer_no_fiat, seller_no_btc, fiat_reversed, htlc_timeout, other
    description TEXT NOT NULL,
    evidence TEXT,                         -- Links, proof, chat IDs
    status VARCHAR(20) NOT NULL,           -- open, resolved, escalated, manual_review
    resolution_reason TEXT,                -- Explanation of decision
    resolved_by VARCHAR(20),               -- 'auto_resolution' or 'manual'
    winner_id UUID REFERENCES users(id),   -- Who gets the funds
    created_at TIMESTAMP DEFAULT NOW(),
    resolved_at TIMESTAMP
);

CREATE INDEX idx_disputes_trade ON disputes(trade_id);
CREATE INDEX idx_disputes_status ON disputes(status);
```

### 2.5 Relationships

```
User
├── trades (multiple as buyer & seller)
├── disputes (multiple as initiator)
└── reputation_score

Trade
├── buyer (User)
├── seller (User, optional until matched)
├── htlc (1-to-1)
└── dispute (0-to-1)

HTLC
├── trade (1-to-1)
└── preimage (stored securely)

Dispute
├── trade (1-to-1)
├── initiated_by (User)
└── winner (User, optional)
```

## 3. HTLC Escrow Mechanism

### 3.1 HTLC as Escrow

Traditional 3-signature multisig escrow:
```
Buyer:   Signs with key A
Service: Signs with key B (arbitrator)
Seller:  Signs with key C

Settlement: All 3 must sign → 2-of-3 majority decides
```

Our HTLC-based approach:
```
1. Service generates preimage:
   preimage = random(32 bytes)
   payment_hash = SHA256(preimage)

2. Lightning invoice created:
   invoice = BOLT11(payment_hash=hash, amount=BTC, memo=trade_id)

3. Buyer sends payment:
   Buyer ---[1000 sats via HTLC]--> Seller
   HTLC locked in channels with hash condition

4. Seller confirms fiat received:
   Seller reports "fiat payment confirmed"

5. Service reveals preimage:
   Service publishes preimage to Lightning network
   HTLC settlement: preimage matches hash
   Seller receives BTC

6. If seller doesn't confirm fiat:
   HTLC expires (30 min timeout)
   Payment reverts to buyer (no loss)
```

**Why HTLC is better than multisig:**
- Instant: Settles in seconds, not hours
- Atomic: Pay-for-preimage is cryptographically guaranteed
- No blockchain: Stays off-chain until timeout
- Lower fees: No on-chain transaction cost
- Service doesn't hold funds: Just holds secret key

### 3.2 Preimage Management

**Generation:**
```go
func generatePreimage() (string, error) {
    // 32 random bytes = 256 bits of entropy
    preimage := make([]byte, 32)
    _, err := rand.Read(preimage)
    return hex.EncodeToString(preimage), err
}
```

**Hashing:**
```go
func hashPreimage(preimage string) string {
    // SHA256(preimage) = 256-bit hash for BOLT11
    hash := sha256.Sum256([]byte(preimage))
    return hex.EncodeToString(hash[:])
}
```

**Storage:**
- Preimage stored in secure backend (encrypted at rest)
- Database: Encrypted via Postgres pgcrypto or AWS Key Management Service
- Never included in API responses
- Only revealed after fiat confirmation verified

## 4. Trade Lifecycle

### 4.1 Trade States

```
1. CREATED
   ├─ Buyer/Seller posts order
   ├─ Amount, price, currency, payment method set
   └─ Waits for match (default 24h expiry)

2. MATCHED
   ├─ Counterparty accepts
   ├─ Seller locked to this buyer
   └─ Escrow setup begins

3. ESCROW_ACTIVE
   ├─ HTLC invoice generated
   ├─ Buyer receives QR code / Lightning URI
   ├─ Countdown starts (30 min for payment)
   └─ Seller on standby for fiat confirmation

4. FIAT_CONFIRMED
   ├─ Seller confirms fiat payment received
   ├─ Service triggers preimage reveal
   ├─ HTLC settlement broadcasts
   └─ BTC transferred to seller

5. SETTLED
   ├─ Trade complete
   ├─ Reputation scores updated
   ├─ Funds available to both parties
   └─ Trade recorded as successful

⚠️ DISPUTE (can happen during any active state)
   ├─ Buyer: "Seller demanded ZWL but I haven't received BTC"
   ├─ Seller: "Buyer hasn't sent ZWL"
   ├─ Auto-resolver analyzes evidence
   └─ Resolution: Settlement or refund

⚠️ CANCELLED
   ├─ No match within expiry (24h)
   ├─ Either party cancels before escrow
   └─ No funds locked, no dispute possible
```

### 4.2 State Transitions (ValidateTransition)

```
CREATED ──[match]──────────> MATCHED
CREATED ──[timeout/cancel]──> CANCELLED

MATCHED ──[start_trade]──────> ESCROW_ACTIVE
MATCHED ──[cancel]───────────> CANCELLED

ESCROW_ACTIVE ──[seller_confirms_fiat]──> FIAT_CONFIRMED
ESCROW_ACTIVE ──[timeout]──────────────> DISPUTE (dispute_category=htlc_timeout)
ESCROW_ACTIVE ──[buyer_reports]────────> DISPUTE

FIAT_CONFIRMED ──[service_reveal]──> SETTLED
FIAT_CONFIRMED ──[timeout]──────────> DISPUTE

SETTLED ──[disputed]──────> (Can't dispute after settled, only escalate)

DISPUTE ──[auto_resolve]──> SETTLED (or CANCELLED)
DISPUTE ──[manual_review]──> SETTLED (or refund)
```

## 5. Dispute Resolution

### 5.1 Dispute Categories

| Category | Initiated By | Scenario | Auto-Resolution |
|----------|--------------|----------|-----------------|
| `buyer_no_fiat` | Seller | "Buyer paid BTC via Lightning, but sent no fiat" | Check HTLC settled, reputation, timeout |
| `seller_no_btc` | Buyer | "I sent ZWL, but seller didn't receive BTC" | Check HTLC failed, buyer reputation, payment proof |
| `fiat_reversed` | Service | Seller initiated reversal after confirming fiat | Check EcoCash logs, flag for investigation |
| `htlc_timeout` | Auto | Payment timed out without settlement | Auto-refund (buyer gets BTC back) |
| `other` | Either | Fraud, miscommunication, etc. | Escalate to manual review |

### 5.2 Auto-Resolution Logic

```go
func AutoResolveDispute(dispute *Dispute) (Decision, error) {
    // Get trade & HTLC data
    trade := GetTrade(dispute.TradeID)
    htlc := GetHTLC(trade.HTLCID)
    buyer := GetUser(trade.BuyerID)
    seller := GetUser(trade.SellerID)

    switch dispute.Category {
    case "buyer_no_fiat":
        return resolveBuyerNoFiat(trade, htlc, buyer, seller)
    case "seller_no_btc":
        return resolveSellerNoBTC(trade, htlc, buyer, seller)
    case "fiat_reversed":
        return resolveFiatReversed(trade, seller)
    case "htlc_timeout":
        return resolveHTLCTimeout(trade, htlc)
    default:
        return escalateDispute(dispute)
    }
}

// Example: resolveBuyerNoFiat
func resolveBuyerNoFiat(trade, htlc, buyer, seller) Decision {
    // Check 1: Did HTLC settle successfully?
    if htlc.Status == "settled" && htlc.RevealedAt != nil {
        // Yes → Seller got paid, fiat must have been sent
        return Decision{Winner: "seller", Reason: "HTLC confirmed, seller received BTC"}
    }

    // Check 2: Seller reputation (gold = high trust)
    if seller.ReputationRank == "gold" && seller.DisputeCount < 2 {
        return Decision{Winner: "seller", Reason: "High reputation seller"}
    }

    // Check 3: Buyer reputation (history of disputes?)
    if buyer.DisputeCount > 5 || buyer.DisputeRate > 10% {
        return Decision{Winner: "seller", Reason: "Buyer has problematic history"}
    }

    // Check 4: EcoCash webhook confirmation?
    payment := CheckEcoCashPayment(trade.PaymentReference)
    if payment.Status == "confirmed" {
        return Decision{Winner: "seller", Reason: "EcoCash payment confirmed"}
    }

    // Default: Inconclusive, escalate
    return escalateDispute(dispute)
}
```

### 5.3 Escalation

Failures to auto-resolve:
```
1. Manual review by service team (24-72h)
2. Check Telegram chat timestamps (if cash meeting)
3. Review bank records (if EcoCash failed to webhook)
4. Arbitrator decision (service fee + manual review)
5. If still unresolved: Split funds 50/50 (consensus)
```

## 6. API Design

### 6.1 REST Conventions

- **Idempotency**: POST with unique ID header returns same result
- **Pagination**: Offset + limit on list endpoints (default: 10 items)
- **Error Codes**:
  - 400: Bad request (invalid input)
  - 401: Unauthorized (no auth token)
  - 403: Forbidden (not authorized for resource)
  - 404: Not found
  - 409: Conflict (state mismatch)
  - 500: Server error

### 6.2 Key Endpoints

**Trade Creation:**
```
POST /api/trades
Body: {
    type: "buy",
    amount_btc: 1000,
    amount_fiat: 25000,
    currency: "ZWL",
    payment_method: "ecocash"
}
Response: {
    id: "uuid",
    status: "created",
    created_at: "2026-01-10T..."
}
```

**Trade Matching:**
```
POST /api/trades/{id}/match
Body: {}
Response: {
    id: "uuid",
    status: "matched",
    seller_id: "uuid",
    matched_at: "..."
}
```

**Generate HTLC:**
```
POST /api/trades/{id}/start
Response: {
    htlc_id: "uuid",
    invoice: "lnbc1000000...",
    expires_in_seconds: 1800,
    qr_code_url: "..."
}
```

**Confirm Fiat:**
```
POST /api/trades/{id}/confirm-fiat
Body: {
    payment_evidence: "screenshot_hash or ecocash_ref"
}
Response: {
    status: "fiat_confirmed",
    settlement_expected_in_seconds: 30
}
```

**Retrieve Trade:**
```
GET /api/trades/{id}
Response: {
    id: "uuid",
    buyer: {name, reputation},
    seller: {name, reputation},
    amount_btc: 1000,
    amount_fiat: 25000,
    status: "settled",
    htlc: {status, expires_at},
    dispute: null,
    created_at, settled_at
}
```

## 7. Performance Requirements

| Metric | Target | Tool |
|--------|--------|------|
| API Response Time (p95) | < 500ms | Prometheus |
| Trade Match Latency | < 1 sec | DB indexes |
| HTLC Settlement | < 2 min | Lightning |
| Concurrent Trades | 1000+ | Load testing |
| Database Queries | < 100ms each | Query analysis |
| Cache Hit Rate | > 85% | Redis monitoring |
| Uptime | 99.5% | Prometheus alerts |

## 8. Security Model

### 8.1 Authentication

```
Client                    Server
  │                         │
  ├──[POST /login]──────────>
  │  {telegram_id, nonce}    
  │                         │ Verify Telegram auth
  │<───[JWT token]───────────
  │
  ├──[GET /trades]──────────>
  │  Authorization: Bearer {JWT}
  │                         │ Verify signature
  │<───[200 OK]──────────────
```

JWT includes:
- Subject: user_id
- Issued At: iat
- Expiration: exp (24h)
- App ID: aud (zimbabweescrow.com)

### 8.2 Fund Security

**Preimage (Private Key for HTLC)**:
- Never in log files
- Encrypted at rest (AES-256 in DB)
- Only loaded into memory when needed
- Rotation: After each trade (new preimage generated)

**HTLC Channels**:
- Non-custodial: Funds locked in Buyer & Seller channels
- Service never holds private keys
- Preimage is just a "password" to unlock
- HTLCs automatically refund on timeout

### 8.3 Rate Limiting

```
Unauthenticated:
  - Login: 5 attempts per 15 min
  - Browse: 100 requests per min

Authenticated:
  - API: 1000 requests per min per user
  - Orders: 10 per hour
  - Disputes: 3 per day
```

## 9. Testing Strategy

### 9.1 Unit Tests (Go)

```go
// Test HTLC generation
func TestGenerateHTLC(t *testing.T) {
    trade := NewMockTrade(1000) // 1000 sats
    htlc, err := CreateEscrow(trade)
    assert.Nil(t, err)
    assert.NotEmpty(t, htlc.PaymentHash)
    assert.Equal(t, htlc.Amount, 1000)
}

// Test dispute resolution
func TestAutoResolveBuyerNoFiat(t *testing.T) {
    buyer := NewMockUser("bronze")
    seller := NewMockUser("gold")
    dispute := NewMockDispute("buyer_no_fiat")
    
    decision, _ := AutoResolveDispute(dispute)
    assert.Equal(t, decision.Winner, "seller")
}
```

### 9.2 Integration Tests (API)

```bash
# Test: Create order → Match → Pay → Settle
./test/integration_test.sh create_trade_flow

# Test: Dispute resolution flow
./test/integration_test.sh dispute_auto_resolve

# Test: HTLC timeout
./test/integration_test.sh htlc_timeout_refund
```

### 9.3 Load Testing

```bash
# 100 concurrent traders, 10% dispute rate
go run ./test/load_test.go -trades=100 -disputes=10

# Expected metrics:
# - Avg response: < 100ms
# - p95 response: < 500ms
# - Error rate: < 0.1%
```

## 10. Deployment Architecture

### 10.1 Development
```
Docker Compose
├── postgres (localhost:5432)
├── redis (localhost:6379)
├── lnd (localhost:10010)
├── bitcoind (localhost:8332)
├── backend (localhost:8080)
└── web (localhost:3000)
```

### 10.2 Production
```
Kubernetes Cluster
├── Namespace: escrow-prod
├── Backend (3 replicas)
├── Web (2 replicas)
├── PostgreSQL (RDS, multi-AZ)
├── Redis (ElastiCache)
├── LND (StatefulSet, persistent volume)
└── Bitcoin (StatefulSet, persistent volume)

Load Balancing: AWS ALB
CDN: CloudFront (static assets)
Monitoring: Prometheus + Grafana
Logging: ELK Stack
```

## 11. Bitcoin Network Configuration

- **Testnet3**: Development/staging (free BTC)
- **Regtest**: Unit testing (single-node, fast blocks)
- **Mainnet**: Production (real BTC stakes)

Configuration via environment variable:
```
BITCOIN_NETWORK=testnet3  # or mainnet
```

## 12. Cost Analysis

### 12.1 Per-Trade Costs (1000 sats ≈ $0.30)

| Component | Cost | Notes |
|-----------|------|-------|
| Lightning channel | $0.00 | No fee (pre-opened channels) |
| Service fee | $0.003 | 0.1% on 1000 sats |
| HTLC routing | $0.00 | Paid in routing fees, not by user |
| EcoCash fee | $0.00-0.05 | Platform-absorbed or passed through |
| **Total** | **< $0.10** | vs $50 on-chain multisig |

### 12.2 Infrastructure Costs (Monthly)

| Service | Cost | Scale |
|---------|------|-------|
| PostgreSQL (RDS t3.small) | $30 | 500 GB storage |
| Redis (ElastiCache t3.micro) | $20 | 1 GB memory |
| ECS/K8s (running costs) | $100 | 2-3 nodes |
| Bitcoin/LND (self-hosted) | $200 | 1 TB SSD, 8GB RAM |
| Monitoring | $50 | Prometheus + Grafana |
| **Total** | **~$400** | Scales linearly with users |

Revenue model (to cover costs):
- Service fee: 1% per trade
- At 1000 trades/month × $100 avg = $1000 revenue → Break-even at 400 trades

## 13. Roadmap

**Phase 1 (Current)** ✅
- Core escrow (HTLC)
- Trade matching
- Auto-dispute resolution
- Web dashboard

**Phase 2** (Q2 2026)
- Mobile app (Breez SDK)
- Multi-sig backup escrow
- Fiat on-ramp (Stripe)
- Bot trading

**Phase 3** (Q3 2026)
- Regional expansion
- Stablecoin support (USDC)
- Merchant API
- Insurance pool

---

**For further details, see README.md, DEVELOPMENT.md, or DEPLOYMENT.md**
