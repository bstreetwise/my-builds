# Development Guide

## Project Structure

```
zaka-platform/
├── backend/                          # Go REST API server
│   ├── cmd/
│   │   └── server.go                # Main entry point
│   ├── config/
│   │   └── config.go                # Environment-based configuration
│   ├── db/
│   │   └── db.go                    # PostgreSQL connection & migrations
│   ├── internal/
│   │   ├── escrow/
│   │   │   └── htlc.go              # HTLC manager & preimage logic
│   │   ├── payment/
│   │   │   └── ecocash.go           # EcoCash payment gateway
│   │   ├── dispute/
│   │   │   └── resolver.go          # Automated dispute resolution
│   │   ├── trade/
│   │   │   └── service.go           # Trade matching & settlement
│   │   └── user/
│   │       └── service.go           # User profiles & reputation
│   ├── pkg/
│   │   └── models/
│   │       └── models.go            # Database models (Trade, User, HTLC, Dispute)
│   ├── go.mod                        # Go module definition
│   ├── go.sum                        # Dependency lock file
│   ├── Dockerfile                    # Multi-stage Go build
│   └── .env.example                  # Configuration template
│
├── web/                              # React SPA
│   ├── src/
│   │   ├── pages/
│   │   │   ├── Home.js              # Login & hero section
│   │   │   ├── OrderBook.js         # Browse open orders
│   │   │   ├── CreateOrder.js       # Order creation form
│   │   │   ├── TradeDetail.js       # Trade management (core flow)
│   │   │   ├── MyTrades.js          # User's trade history
│   │   │   └── UserProfile.js       # Public user profile
│   │   ├── components/
│   │   │   ├── Navigation.js        # Top navbar
│   │   │   ├── PaymentModal.js      # Lightning invoice display
│   │   │   └── DisputeForm.js       # Dispute creation modal
│   │   ├── services/
│   │   │   └── api.js               # Axios API layer
│   │   ├── styles/
│   │   │   └── *.css                # Component & page styles
│   │   ├── App.js                   # Router setup
│   │   └── index.css                # Global styles
│   ├── package.json                  # React dependencies
│   ├── Dockerfile                    # Multi-stage Node.js build
│   └── public/
│       └── index.html                # HTML entry point
│
├── infra/
│   └── docker-compose.yml            # Services: postgres, redis, lnd, bitcoind, backend, web
│
├── README.md                          # Project overview
├── DEVELOPMENT.md                     # This file
└── DEPLOYMENT.md                      # Production deployment guide
```

## Local Development Setup

### 1. Clone & Navigate

```bash
cd /home/satsinaction/Documents/my-builds/zaka-platform
```

### 2. Backend Development

#### Start Dependencies (Docker)

```bash
# Start only database & bitcoin services
docker-compose -f infra/docker-compose.yml up -d postgres redis bitcoind

# Wait for postgres to be ready
sleep 10
```

#### Run Backend Server

```bash
cd backend

# Set environment variables
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=escrow_user
export DB_PASSWORD=escrow_password
export DB_NAME=escrow_db
export BITCOIN_NETWORK=testnet3
export ADMIN_PUBKEY=your-pubkey-here
export SERVICE_FEE_PERCENT=1
export PORT=8080

# Download dependencies
go mod download

# Run server (creates DB migrations on first run)
go run ./cmd/server.go

# Should see:
# [INFO] Connected to PostgreSQL
# [INFO] Running migrations
# [INFO] HTTP server listening on :8080
```

#### Run Tests

```bash
cd backend

# All tests
go test ./...

# Specific package
go test ./internal/dispute -v

# With coverage
go test ./... -cover
```

### 3. Frontend Development

#### Install Dependencies

```bash
cd web
npm install
```

#### Start Dev Server

```bash
npm start

# Opens http://localhost:3000 automatically
# Hot reload enabled by default
```

#### Build for Production

```bash
npm run build

# Creates optimized build in ./build directory
```

#### Environment Variables (Frontend)

Create `.env` in `web/` directory:

```
REACT_APP_API_URL=http://localhost:8080/api
REACT_APP_WS_URL=ws://localhost:8080/ws
```

### 4. Full Stack (Docker Compose)

```bash
# Start everything
docker-compose -f infra/docker-compose.yml up -d

# View logs
docker-compose -f infra/docker-compose.yml logs -f

# Tail specific service
docker-compose -f infra/docker-compose.yml logs -f backend
docker-compose -f infra/docker-compose.yml logs -f web

# Stop all services
docker-compose -f infra/docker-compose.yml down

# Remove volumes (WARNING: deletes data)
docker-compose -f infra/docker-compose.yml down -v
```

## Key Development Tasks

### Adding a New API Endpoint

#### 1. Backend (Go)

```go
// in internal/trade/service.go, add method:
func (ts *TradeService) GetMarketStats(ctx context.Context) (*MarketStats, error) {
    // Implementation
}

// in cmd/server.go, register route:
router.GET("/api/trades/stats", func(c *gin.Context) {
    stats, err := tradeService.GetMarketStats(c.Request.Context())
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }
    c.JSON(200, stats)
})
```

#### 2. Frontend (React)

```javascript
// in services/api.js, add method:
export const tradeService = {
    getMarketStats: async () => {
        const response = await api.get('/trades/stats');
        return response.data;
    }
};

// in component:
import { tradeService } from '../services/api';

const [stats, setStats] = useState(null);
useEffect(() => {
    tradeService.getMarketStats().then(setStats);
}, []);
```

### Adding a New Page

#### 1. Create Component

```bash
cd web/src/pages
touch MarketStats.js
```

```jsx
// MarketStats.js
import React, { useState, useEffect } from 'react';
import { tradeService } from '../services/api';
import '../styles/MarketStats.css';

export default function MarketStats() {
    const [stats, setStats] = useState(null);

    useEffect(() => {
        tradeService.getMarketStats().then(setStats);
    }, []);

    return (
        <div className="market-stats">
            {/* Component JSX */}
        </div>
    );
}
```

#### 2. Add Route

```jsx
// in App.js
import MarketStats from './pages/MarketStats';

<Routes>
    {/* ... existing routes ... */}
    <Route path="/market" element={<MarketStats />} />
</Routes>
```

#### 3. Add Navigation Link

```jsx
// in Navigation.js
<Link to="/market">Market Stats</Link>
```

### Modifying Database Schema

#### 1. Update Model

```go
// in pkg/models/models.go
type Trade struct {
    gorm.Model
    // ... existing fields ...
    NewField string `gorm:"column:new_field"`
}
```

#### 2. Create Migration

The migration runs automatically on startup via `db.AutoMigrate()` in `db/db.go`. GORM will:
- Create table if it doesn't exist
- Add new columns
- Create indexes

#### 3. Update Service Code

Update any service methods that interact with the new field.

#### 4. Update Frontend API Calls

If the new field should be exposed via API, add it to your response structures.

### Adding Background Workers

In `cmd/server.go`, workers are already implemented:

```go
// Dispute processor (5-min intervals)
go worker.ProcessDisputeQueue(...)

// HTLC monitor (1-min intervals)
go worker.MonitorHTLCStatus(...)
```

To add a new worker:

```go
// Create worker/my_worker.go
func ProcessMyTask(ctx context.Context, ...) {
    ticker := time.NewTicker(5 * time.Minute)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            // Do work
        case <-ctx.Done():
            return
        }
    }
}

// In cmd/server.go, start it:
ctx := context.Background()
go worker.ProcessMyTask(ctx, ...)
```

## Debugging Tips

### Backend Logging

```go
import "github.com/sirupsen/logrus"

log := logrus.New()
log.WithFields(logrus.Fields{
    "trade_id": tradeID,
    "status": status,
}).Info("Processing trade")
```

View logs:
```bash
docker-compose logs -f backend | grep trade_id
```

### Frontend Debugging

Browser DevTools:
```javascript
// In browser console
localStorage.setItem('debugLevel', 'verbose');
// Reload page to see detailed logs
```

Redux DevTools (if added):
```bash
npm install @redux-devtools/extension
```

### Database Queries

Connect to PostgreSQL:
```bash
docker-compose exec postgres psql -U escrow_user -d escrow_db

# View trades table
SELECT id, buyer_id, seller_id, status, amount_btc FROM trades ORDER BY created_at DESC LIMIT 5;

# Check HTLC status
SELECT id, trade_id, status, expiry_at FROM htlcs WHERE status != 'settled';
```

### lnd Integration Testing

```bash
# In running lnd container
docker-compose exec lnd lncli getinfo

# Create test invoice
docker-compose exec lnd lncli addinvoice --amt=1000 --memo="test invoice"

# Query channel balance
docker-compose exec lnd lncli channelbalance
```

## Performance Optimization

### Database

Current indexes in `db/db.go`:
```
trades.status, trades.buyer_id, trades.seller_id
users.reputation_rank
htlcs.status, htlcs.expiry_at
disputes.trade_id, disputes.status
```

Add more if:
- Query takes >100ms
- Doing frequent WHERE on column X
- Need sorting on column X

```go
// In db.go, add to migration:
db.Exec("CREATE INDEX idx_trades_created ON trades(created_at DESC)")
```

### Frontend

- Use React.memo() for expensive components
- Implement pagination (load 10 items, show "Load More")
- Cache API responses in Redux/Context (if added)
- Lazy load images for user avatars

```javascript
import React, { memo } from 'react';

const TradeCard = memo(({ trade }) => {
    return <div>{trade.amount_btc} BTC</div>;
});
```

### API

- Add caching headers for GET endpoints
- Implement request rate limiting
- Batch updates where possible
- Use database connection pools (already in go)

```go
// In server.go
cache := redis.NewClient(...)

router.GET("/api/trades/stats", func(c *gin.Context) {
    cached, _ := cache.Get("market:stats").Result()
    if cached != "" {
        c.JSON(200, cached)
        return
    }
    // Compute and cache for 1 minute
})
```

## Git Workflow

```bash
# Create feature branch
git checkout -b feature/dispute-improvements

# Make changes, commit
git add .
git commit -m "Improve dispute auto-resolution logic"

# Push and create PR
git push origin feature/dispute-improvements
# Create PR on GitHub

# After review, merge to main
git checkout main
git merge feature/dispute-improvements
git push origin main
```

## Deployment Checklist

Before deploying to staging/production:

- [ ] All tests pass: `go test ./...` (backend) & `npm test` (frontend)
- [ ] Code review completed
- [ ] Database migrations tested on fresh database
- [ ] Environment variables set correctly
- [ ] API endpoints documented
- [ ] Frontend builds without warnings: `npm run build`
- [ ] Load tested with 100+ concurrent users
- [ ] Security audit completed
- [ ] Monitoring setup (Prometheus, Grafana)
- [ ] Backup strategy implemented
- [ ] Rollback plan documented

See [DEPLOYMENT.md](DEPLOYMENT.md) for production setup.

## Common Issues & Solutions

### "Cannot connect to postgres"

```bash
# Check if postgres is running
docker-compose ps

# If down, restart with:
docker-compose up -d postgres

# Check logs
docker-compose logs postgres
```

### Frontend API calls fail

```bash
# Check backend is running
curl http://localhost:8080/health

# Check CORS headers if calling from different port
# (should already be enabled in server.go)

# Check network in docker-compose
docker network inspect zaka-platform_default
```

### Go build fails

```bash
# Clear module cache
go clean -modcache

# Download dependencies
go mod download

# Verify modules
go mod verify
```

### React app blank page

```bash
# Check for JS errors
chrome://devtools (F12)

# Check if API endpoint is correct in .env
REACT_APP_API_URL=http://localhost:8080/api

# Clear browser cache: Ctrl+Shift+Del
```

---

Happy developing! 🚀
