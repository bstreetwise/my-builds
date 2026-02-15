# Running the Project

Step-by-step instructions to get the escrow platform running locally and in production.

## Prerequisites Check

Before starting, verify you have:

```bash
# Docker & Compose
docker --version        # Should be 20.10+
docker-compose --version  # Should be 2.0+

# For local backend development (optional)
go version              # Should be go1.21+
node --version          # Should be v18+
npm --version           # Should be v9+

# On Ubuntu/Linux
sudo usermod -aG docker $USER
# (Restart terminal or use: newgrp docker)
```

## Quick Start (< 5 minutes)

### Step 1: Navigate to Project

```bash
cd /home/satsinaction/Documents/my-builds/zaka-platform
```

### Step 2: Start All Services

```bash
# Start everything at once
docker-compose -f infra/docker-compose.yml up -d

# Monitor startup (wait for "HTTP server listening on :8080")
docker-compose -f infra/docker-compose.yml logs -f backend

# Should see:
# backend | [INFO] Connected to PostgreSQL
# backend | [INFO] Running migrations  
# backend | [INFO] HTTP server listening on :8080
```

### Step 3: Verify Services Running

```bash
docker-compose -f infra/docker-compose.yml ps

# Should show all 6 services with "Up" status:
# postgres   Up
# redis      Up
# lnd        Up
# bitcoind   Up
# backend    Up
# web        Up
```

### Step 4: Open in Browser

- **Web Dashboard**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **API Health**: curl http://localhost:8080/health

### Step 5: Create First Trade

1. Go to http://localhost:3000
2. Login with any Telegram ID (e.g., "123456789")
3. Click "Create Order"
4. Fill in details and post
5. Open second browser window → login as different user → accept order

## Development Setup (Local Backend)

If you want to modify backend code and test locally:

### Start Dependencies (Docker)

```bash
# Start only database & supporting services
docker-compose -f infra/docker-compose.yml up -d postgres redis bitcoind

# Wait for postgres
sleep 10

# Verify connection
docker-compose exec postgres psql -U escrow_user -d escrow_db -c "SELECT 1;"
# Should return: (1 row)
```

### Run Backend Server

```bash
cd backend

# Install dependencies
go mod download

# Set environment variables
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=escrow_user
export DB_PASSWORD=escrow_password
export DB_NAME=escrow_db
export BITCOIN_NETWORK=testnet3
export PORT=8080

# Run
go run ./cmd/server.go

# Expected output:
# [INFO] Connected to PostgreSQL
# [INFO] Running migrations
# [INFO] HTTP server listening on :8080
```

### Frontend Development

```bash
cd web

# Install dependencies
npm install

# Start dev server (hot reload)
npm start

# Opens http://localhost:3000 automatically
```

## Full Docker Stack

### Start Everything

```bash
docker-compose -f infra/docker-compose.yml up -d

# Follow logs
docker-compose -f infra/docker-compose.yml logs -f
```

### Service Endpoints

| Service | URL | Purpose |
|---------|-----|---------|
| Web | http://localhost:3000 | User dashboard |
| Backend | http://localhost:8080 | REST API |
| PostgreSQL | localhost:5432 | Database (psql) |
| Redis | localhost:6379 | Cache |
| LND REST | http://localhost:8081 | Lightning REST API |
| Bitcoin RPC | localhost:8332 | Bitcoin node RPC |

### Manage Services

```bash
# Stop all services (data persists)
docker-compose stop

# Restart a single service
docker-compose restart backend

# View logs for service
docker-compose logs -f backend

# Execute command in container
docker-compose exec backend go run ./cmd/server.go

# Remove containers but keep data
docker-compose down

# Remove everything including volumes (⚠️ DELETES DATA)
docker-compose down -v
```

## Database Operations

### Connect to PostgreSQL

```bash
docker-compose exec postgres psql -U escrow_user -d escrow_db

# Inside psql:
\dt                    # List tables
\d trades              # Describe trades table
SELECT * FROM users LIMIT 5;
SELECT count(*) FROM trades WHERE status = 'settled';
\q                     # Quit
```

### Backup Database

```bash
# Create backup
docker-compose exec postgres pg_dump -U escrow_user escrow_db > backup.sql

# Restore from backup
docker-compose exec postgres psql -U escrow_user escrow_db < backup.sql
```

### Reset Database

```bash
# Delete all data (keep schema)
docker-compose exec postgres psql -U escrow_user -d escrow_db << EOF
TRUNCATE TABLE trades CASCADE;
TRUNCATE TABLE users CASCADE;
TRUNCATE TABLE htlcs CASCADE;
TRUNCATE TABLE disputes CASCADE;
EOF

# Or drop and recreate
docker-compose down postgres
docker-compose rm -f postgres
docker-compose up -d postgres
# Backend auto-migrations will recreate schema
```

## Testing

### Backend Tests

```bash
cd backend

# All tests
go test ./... -v

# Specific package
go test ./internal/dispute -v

# With coverage
go test ./... -cover

# Verbose & stop on first failure
go test ./... -v -failfast
```

### Integration Tests (Manual)

```bash
# 1. Create order
curl -X POST http://localhost:8080/api/trades \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "123",
    "order_type": "buy",
    "amount_btc": 1000,
    "amount_fiat": 25000,
    "currency": "ZWL",
    "payment_method": "ecocash"
  }'

# 2. List orders
curl http://localhost:8080/api/trades?status=created

# 3. Get order details
curl http://localhost:8080/api/trades/{id}
```

### Load Testing

```bash
cd backend

# Generate test data and simulate load
go run ./tests/load_test.go -trades=100 -disputes=10

# Should show:
# Created 100 trades
# Matched 100 trades
# Disputes: 10 auto-resolved
# Average response time: < 100ms
```

## Debugging

### View Backend Logs

```bash
# Real-time logs
docker-compose logs -f backend

# Filter by keyword
docker-compose logs backend | grep "error\|settlement"

# Last 50 lines
docker-compose logs backend --tail=50
```

### View Frontend Logs

```bash
# Terminal logs
docker-compose logs -f web

# Browser console (F12 in browser)
# Network tab (see API calls)
# Sources tab (debug JS)
```

### Check Network Connectivity

```bash
# Ping between containers
docker-compose exec backend ping postgres

# Check DNS
docker-compose exec backend nslookup postgres

# Test backend→postgres
docker-compose exec backend psql -h postgres -U escrow_user -d escrow_db -c "SELECT 1;"
```

### Verify Bitcoin/LND

```bash
# Check Bitcoin sync status
docker-compose exec bitcoind bitcoin-cli getblockcount

# Check LND status
docker-compose exec lnd lncli getinfo

# Get LND balance
docker-compose exec lnd lncli walletbalance

# List Lightning channels
docker-compose exec lnd lncli listchannels
```

## Common Issues & Solutions

### Issue: "Port 3000 already in use"

```bash
# Find what's using it
lsof -i :3000

# Kill it
kill -9 <PID>

# Or change port in docker-compose.yml:
# web: ports: ["3001:3000"]
# Then access http://localhost:3001
```

### Issue: "Cannot connect to postgres"

```bash
# 1. Check if postgres is running
docker-compose ps postgres

# 2. If down, start it
docker-compose up -d postgres

# 3. Check logs
docker-compose logs postgres

# 4. Test connection
docker-compose exec postgres psql -U escrow_user -d escrow_db -c "SELECT 1;"
```

### Issue: "Backend API is 500 error"

```bash
# Check logs
docker-compose logs backend

# Common causes:
# - DB not ready: wait 10 seconds
# - Config error: check .env file
# - lnd not accessible: check docker network

# Restart
docker-compose restart backend
```

### Issue: "Frontend shows blank page"

```bash
# Clear browser cache: Ctrl+Shift+Del (Windows) or Cmd+Shift+Del (Mac)

# Check API connection: F12 → Network tab → any request → check URL

# Check environment variable
echo $REACT_APP_API_URL  # Should be http://localhost:8080/api

# Rebuild
docker-compose exec web npm run build
docker-compose restart web
```

### Issue: "Go build fails"

```bash
cd backend

# Clear Go cache
go clean -modcache

# Download dependencies
go mod download

# Verify
go mod verify

# Try again
go run ./cmd/server.go
```

## Production Checklist

Before deploying to production, verify:

**Security**
- [ ] All secrets in env variables (no hardcoded keys)
- [ ] Database password is strong (12+ chars, special chars)
- [ ] TLS/HTTPS enabled
- [ ] Rate limiting configured
- [ ] CORS whitelist set (not wildcard)

**Operations**
- [ ] Database backups tested
- [ ] Monitoring alerts configured
- [ ] Logs centralized (ELK or CloudWatch)
- [ ] Health checks configured
- [ ] Rollback procedure documented

**Testing**
- [ ] Backend tests passing: `go test ./...`
- [ ] Frontend builds: `npm run build`
- [ ] Load test passed: 1000+ concurrent users
- [ ] Trade flow tested end-to-end
- [ ] Dispute resolution tested

**Configuration**
- [ ] `BITCOIN_NETWORK=mainnet` (not testnet)
- [ ] LND connected to mainnet Bitcoin
- [ ] Database size sufficient (500GB+ for blockchain state)
- [ ] Redis persistence enabled
- [ ] Backups scheduled (daily)

**Compliance**
- [ ] KYC/AML requirements met
- [ ] Terms of service posted
- [ ] Privacy policy in place
- [ ] Dispute resolution SLA defined (48h)
- [ ] Regulatory review completed

See [DEPLOYMENT.md](DEPLOYMENT.md) for detailed production setup.

## Scaling Checklist

If platform grows to 10,000+ users:

**Database**
- [ ] PostgreSQL replica for read scaling
- [ ] Connection pooling (PgBouncer)
- [ ] Partition trades by date
- [ ] Archive old trades to cold storage

**Backend**
- [ ] Horizontal scaling (3+ instances)
- [ ] Load balancing (AWS ALB, NGINX)
- [ ] Cache layer optimization (Redis)
- [ ] Job queue for dispute processing (Celery/Bull)

**Frontend**
- [ ] CDN for static assets (CloudFront)
- [ ] Image optimization
- [ ] Lazy loading for orders list
- [ ] Service worker for offline support

**Monitoring**
- [ ] Prometheus scraping all targets
- [ ] Grafana dashboards for ops
- [ ] Alert thresholds set
- [ ] SLO tracking (99.5% uptime)

See [SPECIFICATION.md](SPECIFICATION.md#10-deployment-architecture) for scaling architecture.

## Useful Commands Reference

```bash
# Navigate
cd /home/satsinaction/Documents/my-builds/zaka-platform

# Start/stop
docker-compose up -d                      # Start all
docker-compose down                       # Stop all
docker-compose logs -f backend            # Follow logs

# Database
docker-compose exec postgres psql -U escrow_user -d escrow_db  # Connect

# API testing
curl http://localhost:8080/health         # Health check
curl http://localhost:8080/api/trades     # List trades

# Backend development
cd backend && go run ./cmd/server.go      # Run locally
go test ./... -v                          # Test

# Frontend development
cd web && npm start                       # Dev server
npm run build                             # Production build

# Clean up
docker-compose down -v                    # Remove all data
docker system prune -a                    # Clean Docker
```

## Next Steps

1. **Explore**: Run the platform, create test orders
2. **Code**: Review [DEVELOPMENT.md](DEVELOPMENT.md) for coding patterns
3. **Deploy**: Follow [DEPLOYMENT.md](DEPLOYMENT.md) for production
4. **Integrate**: Add mobile wallet (see Phase 2 roadmap)
5. **Monitor**: Set up Prometheus + Grafana for ops

---

**For detailed docs: See README.md, DEVELOPMENT.md, DEPLOYMENT.md, SPECIFICATION.md**
