# Documentation Index

Complete guide to navigating the Zimbabwe Bitcoin Escrow Platform documentation.

## 📚 Documentation Overview

We've created comprehensive documentation for every aspect of the project. Use this index to find what you need.

---

## 🚀 Getting Started (Start Here)

| Document | Best For | Time | Read When |
|----------|----------|------|-----------|
| **[QUICKSTART.md](QUICKSTART.md)** | Running the app in 5 minutes | 5 min | First time setup |
| **[README.md](README.md)** | Project overview & features | 10 min | Understanding what this is |
| **[RUNNING.md](RUNNING.md)** | Detailed setup & troubleshooting | 30 min | Setting up locally |

**→ New to project? Start with QUICKSTART.md, then README.md**

---

## 👨‍💻 Development & Coding

| Document | Best For | Time | Read When |
|----------|----------|------|-----------|
| **[DEVELOPMENT.md](DEVELOPMENT.md)** | Local setup, coding patterns, debugging | 1 hour | Before writing code |
| **[SPECIFICATION.md](SPECIFICATION.md)** | Technical design, architecture, data model | 2 hours | Understanding how it works |
| **[FILE_MANIFEST.md](FILE_MANIFEST.md)** | Finding files, understanding structure | 30 min | Navigating codebase |

**→ Developer? Read DEVELOPMENT.md first, reference SPECIFICATION.md**

---

## 🌍 Deployment & Operations

| Document | Best For | Time | Read When |
|----------|----------|------|-----------|
| **[DEPLOYMENT.md](DEPLOYMENT.md)** | Production setup (AWS/Kubernetes), monitoring | 2 hours | Before going live |
| **[RUNNING.md](RUNNING.md)** | Database ops, testing, debugging, checklists | 1 hour | Operating the platform |

**→ DevOps? Read DEPLOYMENT.md for full setup guide**

---

## 📋 Documentation Quick Map

### By User Role

**👤 End User (Trader)**
1. QUICKSTART.md → "Testing the Escrow Flow" section
2. README.md → "Trade Flow" section
3. Web interface at http://localhost:3000

**👨‍💻 Developer**
1. QUICKSTART.md (5 min setup)
2. DEVELOPMENT.md (local dev environment)
3. SPECIFICATION.md (understand the design)
4. FILE_MANIFEST.md (navigate code)
5. Code comments in `/backend` and `/web`

**🔧 DevOps/SRE**
1. RUNNING.md (operational basics)
2. DEPLOYMENT.md (production setup)
3. SPECIFICATION.md → sections 10-12 (scaling, costs)
4. RUNNING.md → "Debugging" & "Scaling Checklist"

**🏛️ Project Manager/Decision Maker**
1. README.md (overview)
2. SPECIFICATION.md → sections 1-2 (architecture, decisions)
3. FILE_MANIFEST.md → "Total Codebase Statistics"
4. DEPLOYMENT.md → "Cost Analysis"

---

## 🔍 Finding Specific Information

### "How do I...?"

| Question | Answer In |
|----------|-----------|
| Start the app? | QUICKSTART.md or RUNNING.md |
| Understand the trade flow? | README.md or SPECIFICATION.md section 4 |
| Debug a problem? | RUNNING.md → "Debugging" or DEVELOPMENT.md → "Debugging Tips" |
| Deploy to production? | DEPLOYMENT.md |
| Add new API endpoint? | DEVELOPMENT.md → "Adding a New API Endpoint" |
| Fix a database issue? | RUNNING.md → "Database Operations" |
| Understand HTLC escrow? | SPECIFICATION.md section 3 |
| Check if disputes auto-resolve? | SPECIFICATION.md section 5 |
| Setup monitoring? | DEPLOYMENT.md → "Monitoring & Observability" |
| Understand the code structure? | FILE_MANIFEST.md |
| Scale the system? | RUNNING.md → "Scaling Checklist" & DEPLOYMENT.md |
| Set up CI/CD? | DEPLOYMENT.md → "Infrastructure Setup" |

---

## 📁 File Directory

```
zaka-platform/
├── README.md                    ← Architecture & overview
├── QUICKSTART.md              ← 5-min setup guide
├── RUNNING.md                 ← Operating & debugging
├── DEVELOPMENT.md             ← Developer guide
├── DEPLOYMENT.md              ← Production setup
├── SPECIFICATION.md           ← Technical design
├── FILE_MANIFEST.md           ← File descriptions
└── DOCUMENTATION_INDEX.md     ← This file

backend/
├── cmd/server.go              ← Main HTTP server
├── config/config.go           ← Configuration
├── db/db.go                   ← Database setup
├── go.mod                     ← Dependencies
├── .env.example               ← Config template
└── internal/                  ← Business logic
    ├── escrow/htlc.go         ← HTLC escrow
    ├── payment/ecocash.go     ← Payment gateway
    ├── dispute/resolver.go    ← Dispute logic
    ├── trade/service.go       ← Trade matching
    └── user/service.go        ← User reputation

web/
├── src/App.js                 ← Router setup
├── pages/                     ← UI pages
│   ├── Home.js
│   ├── OrderBook.js
│   ├── CreateOrder.js
│   ├── TradeDetail.js
│   ├── MyTrades.js
│   └── UserProfile.js
├── components/                ← Reusable components
│   ├── Navigation.js
│   ├── PaymentModal.js
│   └── DisputeForm.js
├── services/api.js            ← API client
├── styles/                    ← Page styling
└── package.json               ← Dependencies

infra/
└── docker-compose.yml         ← Local dev stack
```

---

## 📖 Reading Paths

### Path 1: Quick Start (15 minutes)
1. QUICKSTART.md
2. Open http://localhost:3000
3. Create test order

### Path 2: Developer Onboarding (2 hours)
1. QUICKSTART.md (5 min)
2. DEVELOPMENT.md (45 min)
3. SPECIFICATION.md sections 1-4 (45 min)
4. Explore code in IDE

### Path 3: Full Understanding (4 hours)
1. README.md (10 min)
2. DEVELOPMENT.md (45 min)
3. SPECIFICATION.md (2 hours)
4. FILE_MANIFEST.md (15 min)
5. Review code comments

### Path 4: Production Deployment (3 hours)
1. DEPLOYMENT.md (2 hours)
2. RUNNING.md → "Production Checklist & Scaling Checklist" (30 min)
3. SPECIFICATION.md → sections 10-12 (30 min)

---

## 🎯 Key Concepts

### HTLC Escrow (Lightning-based)
- **What**: Payment conditional on revealing a secret
- **Read**: SPECIFICATION.md section 3
- **Why**: Faster than multisig, no blockchain needed

### Trade Lifecycle
- **States**: CREATED → MATCHED → ESCROW → FIAT_CONFIRMED → SETTLED
- **Read**: SPECIFICATION.md section 4
- **Time**: ~2-5 minutes per trade

### Automated Disputes
- **Categories**: buyer_no_fiat, seller_no_btc, fiat_reversed, htlc_timeout
- **Read**: SPECIFICATION.md section 5
- **Resolution**: Auto (80%), manual escalation (20%)

### Reputation System
- **Levels**: Bronze (0-10 trades) → Silver → Gold (50+ trades)
- **Impact**: Affects dispute auto-resolution confidence
- **Read**: README.md → "Reputation System"

---

## 🔗 Cross-References

### Understanding the Trade Flow

1. **Visual**: README.md → "Architecture Overview" (diagram)
2. **Steps**: README.md → "Trade Flow" (7-step process)
3. **State machine**: SPECIFICATION.md section 4.2 (state transitions)
4. **API calls**: RUNNING.md → "Integration Tests" (curl examples)

### Understanding Dispute Resolution

1. **Scenario examples**: SPECIFICATION.md section 5.1 (3 categories)
2. **Code logic**: SPECIFICATION.md section 5.2 (Go code example)
3. **Testing**: RUNNING.md → "Integration Tests" (`dispute_auto_resolve`)
4. **Production ops**: DEPLOYMENT.md → "Monitoring" (dispute metrics)

### Setting Up Locally vs Production

| Task | Local Dev | Production |
|------|-----------|-----------|
| Configuration | QUICKSTART.md | DEPLOYMENT.md |
| Database | RUNNING.md | DEPLOYMENT.md section 3.2 |
| Bitcoin/LND | Docker Compose | DEPLOYMENT.md section 4 |
| Monitoring | None | DEPLOYMENT.md section 7 |
| Backups | Manual | DEPLOYMENT.md section 8 |

---

## ⏱️ Time Estimates

| Activity | Time |
|----------|------|
| Read QUICKSTART.md | 5 min |
| Read README.md | 10 min |
| Local setup + test | 5 min |
| Read DEVELOPMENT.md | 45 min |
| Read SPECIFICATION.md | 2 hours |
| Review all code | 3 hours |
| Local development (first feature) | 1 hour |
| Production deployment | 2-4 hours |
| Full mastery | 8-10 hours |

---

## 🆘 Common Scenarios

### I just cloned the repo
→ Read: QUICKSTART.md

### I want to understand the architecture
→ Read: README.md, then SPECIFICATION.md sections 1-3

### I want to add a feature
→ Read: DEVELOPMENT.md + relevant SPECIFICATION.md section

### I want to deploy to production
→ Read: DEPLOYMENT.md

### Something is broken
→ Read: RUNNING.md → "Debugging" + relevant doc section

### I want to scale to 10k+ users
→ Read: RUNNING.md → "Scaling Checklist" + DEPLOYMENT.md section 10.2

### I need to understand the code
→ Read: FILE_MANIFEST.md, then explore files mentioned

---

## 📞 Getting Help

1. **Check this index** - You might find an answer here
2. **Search the docs** - Ctrl+F in any markdown file
3. **Review code comments** - Source files have explanations
4. **Check logs** - `docker-compose logs -f backend`
5. **Read error messages** - Usually point to the issue
6. **Test via curl** - Verify API is working: `curl http://localhost:8080/health`

---

## 📝 Document Versions

All documents are written for:
- **Go version**: 1.21+
- **Node version**: 18+
- **Docker Compose**: 2.0+
- **Bitcoin Network**: Testnet (localhost dev), Mainnet (production)

---

## 🎓 Learning Order

**For complete understanding, read in this order:**

1. QUICKSTART.md (5 min) - Get it running
2. README.md (10 min) - Understand what it is
3. SPECIFICATION.md sections 1-4 (1.5 hours) - How it works
4. DEVELOPMENT.md (45 min) - How to develop
5. FILE_MANIFEST.md (30 min) - Where to find code
6. SPECIFICATION.md sections 5-9 (1 hour) - Advanced topics
7. DEPLOYMENT.md (1.5 hours) - Production setup
8. RUNNING.md (1 hour) - Operations

**Total**: ~6-7 hours for complete mastery

---

## 🚀 Quick Links

| Need | Link |
|------|------|
| Just run it | [QUICKSTART.md](QUICKSTART.md) |
| Understand it | [README.md](README.md) |
| Develop on it | [DEVELOPMENT.md](DEVELOPMENT.md) |
| Deploy it | [DEPLOYMENT.md](DEPLOYMENT.md) |
| Technical details | [SPECIFICATION.md](SPECIFICATION.md) |
| File reference | [FILE_MANIFEST.md](FILE_MANIFEST.md) |
| Run & debug | [RUNNING.md](RUNNING.md) |

---

**Last updated: January 2026**

For questions or confusion about the documentation, the most likely answer is in:
1. The document index above
2. The document's own table of contents
3. A related document in the "Cross-References" section

Happy coding! ⚡💚
