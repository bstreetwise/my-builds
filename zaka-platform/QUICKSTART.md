# Quick Start Guide

Get the escrow platform running in 5 minutes.

## TL;DR - One Command

```bash
cd /home/satsinaction/Documents/my-builds/zaka-platform
cp backend/.env.example backend/.env
docker-compose -f infra/docker-compose.yml up -d
```

Then open:
- **Web Dashboard**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **PostgreSQL**: localhost:5432

## Detailed Steps

### 1. Prerequisites

✅ Already installed?
```bash
docker --version          # Docker 20.10+
docker-compose --version  # Docker Compose 2.0+
```

### 2. Start Services

```bash
cd /home/satsinaction/Documents/my-builds/zaka-platform

# All services (postgres, redis, lnd, bitcoind, backend, web)
docker-compose -f infra/docker-compose.yml up -d

# Watch startup
docker-compose -f infra/docker-compose.yml logs -f

# Should see:
# backend    | [INFO] Connected to PostgreSQL
# backend    | [INFO] Running migrations
# backend    | [INFO] HTTP server listening on :8080
# web        | Ready to serve production builds
```

### 3. Create First Order

**Step A: Login**
- Go to http://localhost:3000
- Telegram ID: `123456789`
- Display Name: `Test User`
- Click "Join Platform"

**Step B: Create Order**
- Click "Create Order"
- Order Type: Buy
- Amount: 100 sats
- Price: 25,000 ZWL
- Payment Method: EcoCash
- Click "Post Order"

**Step C: Complete Trade** (needs 2 browser windows for buyer/seller)
- Window 1: Your order listed on Order Book
- Window 2: Other user accepts trade
- Seller generates Lightning invoice (QR code appears)
- Buyer scans & sends BTC
- Seller confirms EcoCash receipt
- HTLC settles automatically

### 4. Check Status

**Database**
```bash
docker-compose exec postgres psql -U escrow_user -d escrow_db

# View users
SELECT id, display_name, reputation_score FROM users;

# View trades
SELECT id, buyer_id, seller_id, status, amount_btc FROM trades;

# View HTLCs
SELECT id, trade_id, status, payment_hash FROM htlcs;
```

**API Health**
```bash
curl http://localhost:8080/health
# Response: {"status":"ok","timestamp":"2026-01-10T..."}
```

**Backend Logs**
```bash
docker-compose logs backend | tail -20
```

**Frontend Logs**
```bash
docker-compose logs web | tail -20
```

## Common Tasks

### View All Services

```bash
docker-compose ps

# Output:
# NAME       STATUS        PORTS
# postgres   Up 2 min      5432
# redis      Up 2 min      6379
# lnd        Up 2 min      9735, 8081
# bitcoind   Up 2 min      8333, 8332
# backend    Up 1 min      8080
# web        Up 1 min      3000
```

### Restart Backend

```bash
docker-compose restart backend

# Check logs
docker-compose logs -f backend
```

### Reset Everything

⚠️ **WARNING: Deletes all data**

```bash
docker-compose down -v
docker-compose up -d
```

### Access Postgres Directly

```bash
docker-compose exec postgres psql -U escrow_user -d escrow_db

# Inside psql:
\dt              # List tables
SELECT COUNT(*) FROM trades;
SELECT COUNT(*) FROM disputes;
\q              # Quit
```

### Check Bitcoin Testnet Blocks

```bash
docker-compose exec bitcoind bitcoin-cli -testnet getblockcount
```

### Check LND Status

```bash
docker-compose exec lnd lncli getinfo
docker-compose exec lnd lncli listchannels
docker-compose exec lnd lncli describegraph
```

## Testing the Escrow Flow

### Scenario: BTC Buyer, ZWL Seller

**User 1 (Buyer)** - Sells ZWL, Buys BTC
```
1. Login as buyer_123
2. Click "Create Order"
   - Type: Buy BTC
   - Amount: 1000 sats
   - Price: 25000 ZWL per BTC
   - Payment: EcoCash
3. Post Order → See invoice generated
```

**User 2 (Seller)** - Buys ZWL, Sells BTC
```
1. Login as seller_456 (different browser window)
2. Click "Browse Orders" → See buyer's order
3. Click "Accept Order"
4. Lightning invoice appears → Scan with wallet
5. Send 1000 sats via Lightning
6. Confirm receipt on platform
```

**Automated Settlement**
```
HTLC is now locked with payment hash
Service verifies EcoCash payment
Service reveals preimage → BTC released
Trade marked "Settled"
Reputation scores updated
```

## Stopping Services

```bash
# Stop all but keep volumes (data persists)
docker-compose stop

# Stop and remove containers (data persists in volumes)
docker-compose down

# Stop and delete everything including data
docker-compose down -v
```

## Accessing Services

| Service | URL | Login |
|---------|-----|-------|
| Web Dashboard | http://localhost:3000 | Telegram ID: Any number |
| Backend API | http://localhost:8080 | None (public) |
| API Docs | http://localhost:8080/swagger | N/A |
| PostgreSQL | localhost:5432 | User: escrow_user |
| Redis | localhost:6379 | None |
| LND REST | http://localhost:8081 | None |
| Bitcoin RPC | localhost:8332 | User: bitcoin_rpc |

## Environment Variables (.env)

Located at: `backend/.env`

Key settings:
```
# Database
DB_HOST=postgres
DB_PORT=5432
DB_USER=escrow_user
DB_PASSWORD=escrow_password

# Bitcoin/Lightning
BITCOIN_NETWORK=testnet3
LND_GRPC_HOST=lnd:10010
LND_REST_HOST=http://lnd:8081

# Service
SERVICE_FEE_PERCENT=1
DISPUTE_TIMEOUT_HOURS=48
HTLC_TIMEOUT_MINUTES=30

# Admin
ADMIN_PUBKEY=your-public-key-here
```

## Development vs Production

**This setup is for DEVELOPMENT only.**

For production, see [DEPLOYMENT.md](DEPLOYMENT.md) which covers:
- AWS/Kubernetes setup
- TLS certificates
- Database backups
- Mainnet Bitcoin configuration
- Monitoring & alerts
- Key management

## Troubleshooting

### "Cannot connect to backend"
```bash
# Check if backend is running
docker-compose ps | grep backend

# Check logs
docker-compose logs backend

# Restart it
docker-compose restart backend
```

### "Database connection error"
```bash
# Check postgres status
docker-compose exec postgres psql -U escrow_user -d escrow_db -c "SELECT 1;"

# Check backend logs for migration errors
docker-compose logs backend | grep -i "migration\|error"
```

### "Frontend blank page"
```bash
# Clear browser cache: Ctrl+Shift+Del (or Cmd+Shift+Del on Mac)
# Check browser console for errors: F12
# Verify API URL in browser: F12 → Network tab → any API call
```

### "Port already in use"
```bash
# Find what's using port 3000
lsof -i :3000

# Kill it
kill -9 <PID>

# Or change port in docker-compose.yml
# Edit: ports: "3001:3000"
```

### "Out of disk space"
```bash
# Docker using too much space? Clean up
docker system prune -a --volumes

# Then restart
docker-compose up -d
```

## Next Steps

1. **Explore Web Interface**: Create a few orders, test the flow
2. **Review Code**: Start with [backend/cmd/server.go](../backend/cmd/server.go) for API
3. **Read Architecture**: See [README.md](README.md) for system overview
4. **Development Guide**: Check [DEVELOPMENT.md](DEVELOPMENT.md) for coding tasks
5. **Production Deploy**: When ready, follow [DEPLOYMENT.md](DEPLOYMENT.md)

## Getting Help

- **API Issues**: Check logs with `docker-compose logs backend`
- **Frontend Issues**: Browser console (F12)
- **Database Issues**: Connect directly: `docker-compose exec postgres psql -U escrow_user -d escrow_db`
- **Code**: Read the DEVELOPMENT.md guide

---

**Happy escrow trading! ⚡💚**

For detailed info: See [README.md](README.md), [DEVELOPMENT.md](DEVELOPMENT.md), or [DEPLOYMENT.md](DEPLOYMENT.md)
