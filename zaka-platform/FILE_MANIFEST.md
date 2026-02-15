# Project File Manifest

Complete list of all files in the zaka-platform project with descriptions.

## Root Documentation

| File | Purpose |
|------|---------|
| README.md | Project overview, architecture, features, quick links |
| QUICKSTART.md | 5-minute setup guide, common tasks, troubleshooting |
| DEVELOPMENT.md | Developer guide, local setup, coding patterns, debugging |
| DEPLOYMENT.md | Production setup (AWS/K8s), monitoring, backups, security |
| FILE_MANIFEST.md | This file - directory of all project files |

## Backend (Go)

### Core Files

| Path | Purpose | Lines | Key Functions |
|------|---------|-------|----------------|
| `backend/cmd/server.go` | Main HTTP server, routes, startup | ~400 | main(), setupRoutes(), startServer() |
| `backend/config/config.go` | Environment-based configuration | ~80 | LoadConfig(), default values |
| `backend/db/db.go` | PostgreSQL connection, migrations | ~120 | InitDB(), migrations, index creation |
| `backend/go.mod` | Module definition, dependencies | ~20 | lnd, gorm, postgres, redis, grpc |
| `backend/go.sum` | Dependency lock file | ~50 | Checksum for each dependency |
| `backend/.env.example` | Configuration template | ~25 | All config variables with descriptions |

### Models & Database

| Path | Purpose | Lines | Key Structs |
|------|---------|-------|-------------|
| `backend/pkg/models/models.go` | Database schema models | ~250 | Trade, User, HTLC, Dispute, NewTrade(), NewUser(), ComputeTrustLevel() |

### Services

| Path | Purpose | Lines | Key Methods |
|------|---------|-------|-------------|
| `backend/internal/escrow/htlc.go` | HTLC generation, preimage management | ~300 | CreateEscrow(), GenerateLightningInvoice(), RevealPreimage(), TimeoutHTLC(), CheckHTLCStatus() |
| `backend/internal/payment/ecocash.go` | Payment gateway abstraction | ~150 | VerifyPayment(), CheckPaymentStatus(), InitiatePayment(), ReversePayment(), VerifyCashMeeting() |
| `backend/internal/dispute/resolver.go` | Automated dispute resolution | ~250 | AutoResolveDispute(), resolveBuyerNoFiat(), resolveSellerNoBTC(), escalateDispute() |
| `backend/internal/trade/service.go` | Trade lifecycle management | ~200 | CreateOpenOrder(), MatchTrade(), ConfirmTradeStart(), SettleHTLC(), CancelTrade() |
| `backend/internal/user/service.go` | User profiles, reputation | ~180 | GetOrCreateUser(), UpdateProfile(), GetReputation(), SearchUsers(), BanUser() |

### Infrastructure

| Path | Purpose |
|------|---------|
| `backend/Dockerfile` | Multi-stage Go build (builder → alpine) |

## Frontend (React)

### Core Files

| Path | Purpose | Lines | Key Components |
|------|---------|-------|-----------------|
| `web/src/App.js` | Router, layout, state management | ~60 | Routes, login state, authentication |

### Pages

| Path | Purpose | Lines | Key Features |
|------|---------|-------|---------------|
| `web/src/pages/Home.js` | Login form, hero, features | ~110 | User registration, feature cards, CTA |
| `web/src/pages/OrderBook.js` | Browse open orders | ~100 | Order filtering (method, currency), order cards |
| `web/src/pages/CreateOrder.js` | Order creation form | ~130 | BTC/fiat inputs, rate calculator, order type |
| `web/src/pages/TradeDetail.js` | Trade management, escrow flow | ~270 | 4-step flow visualization, actions, status |
| `web/src/pages/MyTrades.js` | Trade history | ~120 | Status filtering, trade cards |
| `web/src/pages/UserProfile.js` | Public profile, reputation | ~170 | Stats, trust badge, trade history |

### Components

| Path | Purpose | Lines | Key Features |
|------|---------|-------|---------------|
| `web/src/components/Navigation.js` | Top navbar | ~70 | Links, user menu, logout |
| `web/src/components/PaymentModal.js` | Lightning invoice display | ~80 | QR code, copyable invoice, countdown |
| `web/src/components/DisputeForm.js` | Dispute submission | ~100 | Category select, description, evidence |

### Services

| Path | Purpose | Lines | Key Exports |
|------|---------|-------|-------------|
| `web/src/services/api.js` | API client layer | ~100 | userService, tradeService, escrowService, paymentService, disputeService |

### Styling

| Path | Purpose | Lines |
|------|---------|-------|
| `web/src/index.css` | Global styles | ~70 |
| `web/src/styles/Home.css` | Home page styling | ~150 |
| `web/src/styles/OrderBook.css` | Order list styling | ~150 |
| `web/src/styles/CreateOrder.css` | Order form styling | ~140 |
| `web/src/styles/TradeDetail.css` | Trade detail layout | ~240 |
| `web/src/styles/MyTrades.css` | Trade history styling | ~140 |
| `web/src/styles/UserProfile.css` | Profile page styling | ~180 |
| `web/src/components/Navigation.css` | Navbar styling | ~80 |
| `web/src/components/PaymentModal.css` | Invoice modal styling | ~120 |
| `web/src/components/DisputeForm.css` | Dispute form styling | ~190 |

### Configuration

| Path | Purpose |
|------|---------|
| `web/package.json` | React dependencies, build scripts |
| `web/public/index.html` | HTML entry point |

### Infrastructure

| Path | Purpose |
|------|---------|
| `web/Dockerfile` | Multi-stage Node.js build |

## Infrastructure

| Path | Purpose | Services |
|------|---------|----------|
| `infra/docker-compose.yml` | Local dev environment | postgres, redis, lnd, bitcoind, backend, web |

## Total Codebase Statistics

```
Backend (Go):
  - Go source files: 5 (go.mod, 4 main files)
  - Services: 5 packages (escrow, payment, dispute, trade, user)
  - Total backend code: ~2,000 lines

Frontend (React):
  - JSX/JS files: 9 (pages, components, services, App)
  - CSS files: 10 (page + component styling)
  - Configuration: 2 (package.json, index.html)
  - Total frontend code: ~2,500 lines

Infrastructure:
  - Docker files: 3 (backend, web, docker-compose)
  - Configuration templates: 1 (.env.example)

Documentation:
  - README.md: Architecture, features, API overview
  - QUICKSTART.md: 5-minute setup
  - DEVELOPMENT.md: Local development, coding patterns
  - DEPLOYMENT.md: Production setup, monitoring

TOTAL PROJECT: ~5,000 lines of code + comprehensive documentation
```

## Key Dependency Tree

### Backend Dependencies (go.mod)
```
github.com/gin-gonic/gin              // HTTP router
github.com/lightningnetwork/lnd       // Lightning Network
github.com/grpc/grpc-go               // gRPC client
google.golang.org/protobuf            // Protocol Buffers
github.com/lib/pq                     // PostgreSQL driver
gorm.io/gorm                          // ORM
gorm.io/driver/postgres               // GORM Postgres
github.com/redis/go-redis             // Redis client
github.com/sirupsen/logrus            // Structured logging
github.com/btcsuite/btcd              // Bitcoin primitives
github.com/btcsuite/btcutil           // Bitcoin utilities
```

### Frontend Dependencies (package.json)
```
react                                 // UI library
react-router-dom                      // Routing
axios                                 // HTTP client
qrcode.react                          // QR code generation
react-countdown                       // Countdown timer
react-toastify                        // Notifications
date-fns                              // Date utilities
recharts                              // Charts (optional)
```

## Environment Flow

```
.env.example (checked in)
    ↓
.env (git-ignored, created locally)
    ↓
backend/config/config.go (LoadConfig())
    ↓
Available to all services in main()
```

## API Endpoint Summary

Total endpoints: **40+**

Categories:
- Users: 5 endpoints (`/api/users/*`)
- Trades: 8 endpoints (`/api/trades/*`)
- HTLC/Escrow: 3 endpoints (`/api/escrow/*`)
- Payments: 2 endpoints (`/api/payments/*`)
- Disputes: 3 endpoints (`/api/disputes/*`)
- Health/Status: 1 endpoint (`/health`)

See [README.md](README.md#api-endpoints) for full list.

## Database Schema

Tables created by gorm.AutoMigrate():
- `trades` (order matching, settlement records)
- `users` (profiles, reputation)
- `htlcs` (Lightning payment state)
- `disputes` (conflict resolution)

Indexes created for:
- trades: status, buyer_id, seller_id
- users: reputation_rank
- htlcs: status, expiry_at
- disputes: trade_id, status

## How to Navigate Codebase

**To understand the flow:**
1. Start: [backend/cmd/server.go](../backend/cmd/server.go) - See all routes
2. Pick a flow: `POST /api/trades` → `internal/trade/service.go` CreateOpenOrder()
3. See models: [backend/pkg/models/models.go](../backend/pkg/models/models.go) - Trade struct
4. Database: [backend/db/db.go](../backend/db/db.go) - See schema setup

**To modify frontend:**
1. Pages in [web/src/pages/](../web/src/pages/) - Full page components
2. Components in [web/src/components/](../web/src/components/) - Reusable pieces
3. API calls in [web/src/services/api.js](../web/src/services/api.js)
4. Styling in [web/src/styles/](../web/src/styles/)

**To add features:**
1. Backend: Create service in `internal/*/` → Add route in server.go → Add test
2. Frontend: Create page/component → Add route in App.js → Add API calls
3. Database: Update model → gorm auto-migrates → No migration file needed

## Quick File References

### Common Edits
- **Change service fee**: `backend/config/config.go` (SERVICE_FEE_PERCENT)
- **Change dispute timeout**: `backend/config/config.go` (DISPUTE_TIMEOUT_HOURS)
- **Change colors**: `web/src/index.css` (CSS variables)
- **Add new payment method**: `backend/internal/payment/ecocash.go` + Page filter

### Key Logic Files
- **How escrow works**: `backend/internal/escrow/htlc.go` (CreateEscrow, RevealPreimage)
- **How disputes auto-resolve**: `backend/internal/dispute/resolver.go` (AutoResolveDispute)
- **How trades match**: `backend/internal/trade/service.go` (MatchTrade)
- **How reputation works**: `backend/internal/user/service.go` (ComputeTrustLevel)

### Running Tests
- Backend tests: `cd backend && go test ./...`
- Frontend tests (placeholder): `cd web && npm test`
- Integration: Docker-compose + API calls

---

**For questions about specific code, search this manifest or check comments in source files.**
