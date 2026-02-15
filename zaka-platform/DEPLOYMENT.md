# Production Deployment Guide

## Project: Zaka Platform (formerly zaka-platform)

## Pre-Deployment Checklist

### Security Review

- [ ] All secrets moved to environment variables (no hardcoded keys)
- [ ] Database credentials stored in AWS Secrets Manager
- [ ] TLS certificates obtained (Let's Encrypt or vendor)
- [ ] Rate limiting enabled on all public endpoints
- [ ] Input validation on all API endpoints
- [ ] SQL injection tests passed
- [ ] CSRF tokens enabled on state-changing operations
- [ ] Authentication tokens use secure (HttpOnly, Secure) flags
- [ ] KYC/AML checks implemented (regulatory requirement for Zimbabwe)

### Performance Review

- [ ] Load test passed: 1000 concurrent orders
- [ ] Database query optimization complete
- [ ] Redis caching configured
- [ ] CDN configured for static assets
- [ ] Image optimization (avatars, QR codes)
- [ ] Monitoring alerts configured

### Operations Review

- [ ] Backup strategy tested (daily snapshots)
- [ ] Disaster recovery plan documented
- [ ] Log aggregation configured (ELK/Datadog)
- [ ] Incident response runbooks prepared
- [ ] On-call rotation scheduled

## Infrastructure Setup

### Option 1: AWS Deployment

#### 1. Create VPC & Networking

```bash
# Create VPC with public/private subnets
aws ec2 create-vpc --cidr-block 10.0.0.0/16

# Create security group
aws ec2 create-security-group \
  --group-name zaka-platform-sg \
  --description "Security group for escrow platform"

# Allow inbound HTTPS
aws ec2 authorize-security-group-ingress \
  --group-name zaka-platform-sg \
  --protocol tcp --port 443 --cidr 0.0.0.0/0

# Allow inbound HTTP (for Let's Encrypt validation)
aws ec2 authorize-security-group-ingress \
  --group-name zaka-platform-sg \
  --protocol tcp --port 80 --cidr 0.0.0.0/0
```

#### 2. RDS PostgreSQL Database

```bash
# Create RDS instance
aws rds create-db-instance \
  --db-instance-identifier escrow-prod-db \
  --db-instance-class db.t3.small \
  --engine postgres \
  --master-username escrow_admin \
  --allocated-storage 50 \
  --backup-retention-period 30 \
  --multi-az

# Get connection string
aws rds describe-db-instances \
  --db-instance-identifier escrow-prod-db \
  --query 'DBInstances[0].Endpoint'
```

**Environment Variable**:
```
DB_HOST=escrow-prod-db.cxxxxxx.us-east-1.rds.amazonaws.com
DB_PORT=5432
DB_NAME=escrow_prod
DB_USER=escrow_admin
DB_PASSWORD=<strong-password-from-secrets-manager>
```

#### 3. ElastiCache Redis

```bash
aws elasticache create-cache-cluster \
  --cache-cluster-id escrow-redis \
  --cache-node-type cache.t3.micro \
  --engine redis \
  --num-cache-nodes 1 \
  --security-group-ids sg-xxxxxxxx

# Get endpoint
aws elasticache describe-cache-clusters \
  --cache-cluster-id escrow-redis \
  --query 'CacheClusters[0].CacheNodes[0].Address'
```

**Environment Variable**:
```
REDIS_URL=redis://escrow-redis.xxxxxx.ng.0001.use1.cache.amazonaws.com:6379
```

#### 4. ECS (Container Orchestration)

Create `deployment/ecs-task-definition.json`:

```json
{
  "family": "zaka-platform",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "256",
  "memory": "512",
  "containerDefinitions": [
    {
      "name": "backend",
      "image": "your-ecr-repo/escrow-backend:latest",
      "portMappings": [{"containerPort": 8080}],
      "environment": [
        {"name": "PORT", "value": "8080"},
        {"name": "BITCOIN_NETWORK", "value": "mainnet"},
        {"name": "DB_HOST", "value": "escrow-prod-db.xxxxx.rds.amazonaws.com"}
      ],
      "secrets": [
        {
          "name": "DB_PASSWORD",
          "valueFrom": "arn:aws:secretsmanager:region:account:secret:escrow-db-password"
        }
      ],
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/zaka-platform",
          "awslogs-region": "us-east-1",
          "awslogs-stream-prefix": "ecs"
        }
      }
    },
    {
      "name": "web",
      "image": "your-ecr-repo/escrow-web:latest",
      "portMappings": [{"containerPort": 3000}],
      "environment": [
        {"name": "REACT_APP_API_URL", "value": "https://api.zimbabweescrow.com/api"}
      ]
    }
  ]
}
```

Deploy to ECS:

```bash
# Register task definition
aws ecs register-task-definition \
  --cli-input-json file://deployment/ecs-task-definition.json

# Create service
aws ecs create-service \
  --cluster zaka-platform-cluster \
  --service-name escrow-api \
  --task-definition zaka-platform \
  --desired-count 2 \
  --launch-type FARGATE \
  --network-configuration "awsvpcConfiguration={subnets=[subnet-xxxxx,subnet-xxxxx],securityGroups=[sg-xxxxx],assignPublicIp=DISABLED}"
```

#### 5. Application Load Balancer (ALB)

```bash
# Create ALB
aws elbv2 create-load-balancer \
  --name zaka-platform-alb \
  --subnets subnet-xxxxx subnet-xxxxx \
  --security-groups sg-xxxxxx

# Create target group for backend
aws elbv2 create-target-group \
  --name escrow-backend-targets \
  --protocol HTTP \
  --port 8080 \
  --vpc-id vpc-xxxxx

# Add listener (HTTP → HTTPS redirect + HTTPS termination)
aws elbv2 create-listener \
  --load-balancer-arn arn:aws:elasticloadbalancing:... \
  --protocol HTTPS \
  --port 443 \
  --certificates CertificateArn=arn:aws:acm:... \
  --default-actions Type=forward,TargetGroupArn=arn:aws:elasticloadbalancing:...
```

#### 6. CloudFront CDN (Optional, for static assets)

```bash
aws cloudfront create-distribution \
  --origin-domain-name d12345.cloudfront.net \
  --default-root-object index.html
```

### Option 2: Kubernetes Deployment (Preferred for scaling)

Create `deployment/k8s-config.yaml`:

```yaml
---
# Namespace
apiVersion: v1
kind: Namespace
metadata:
  name: escrow-prod

---
# Backend Deployment
apiVersion: apps/v1
kind: Deployment
metadata:
  name: escrow-backend
  namespace: escrow-prod
spec:
  replicas: 3
  selector:
    matchLabels:
      app: escrow-backend
  template:
    metadata:
      labels:
        app: escrow-backend
    spec:
      containers:
      - name: backend
        image: your-registry/escrow-backend:v1.0.0
        ports:
        - containerPort: 8080
        env:
        - name: PORT
          value: "8080"
        - name: BITCOIN_NETWORK
          value: "mainnet"
        - name: DB_HOST
          valueFrom:
            configMapKeyRef:
              name: escrow-config
              key: db-host
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: escrow-secrets
              key: db-password
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"

---
# Backend Service
apiVersion: v1
kind: Service
metadata:
  name: escrow-backend-svc
  namespace: escrow-prod
spec:
  selector:
    app: escrow-backend
  ports:
  - protocol: TCP
    port: 80
    targetPort: 8080
  type: ClusterIP

---
# Frontend Deployment
apiVersion: apps/v1
kind: Deployment
metadata:
  name: escrow-web
  namespace: escrow-prod
spec:
  replicas: 2
  selector:
    matchLabels:
      app: escrow-web
  template:
    metadata:
      labels:
        app: escrow-web
    spec:
      containers:
      - name: web
        image: your-registry/escrow-web:v1.0.0
        ports:
        - containerPort: 3000
        env:
        - name: REACT_APP_API_URL
          value: "https://api.zimbabweescrow.com/api"

---
# Frontend Service
apiVersion: v1
kind: Service
metadata:
  name: escrow-web-svc
  namespace: escrow-prod
spec:
  selector:
    app: escrow-web
  ports:
  - protocol: TCP
    port: 80
    targetPort: 3000
  type: LoadBalancer

---
# ConfigMap
apiVersion: v1
kind: ConfigMap
metadata:
  name: escrow-config
  namespace: escrow-prod
data:
  db-host: "escrow-prod-db.xxxxxx.rds.amazonaws.com"
  redis-url: "redis://escrow-redis.xxxxxx.cache.amazonaws.com:6379"
  bitcoin-network: "mainnet"

---
# Secrets
apiVersion: v1
kind: Secret
metadata:
  name: escrow-secrets
  namespace: escrow-prod
type: Opaque
stringData:
  db-password: <base64-encoded-password>
```

Deploy to Kubernetes:

```bash
# Create namespace and apply config
kubectl apply -f deployment/k8s-config.yaml

# Check deployment status
kubectl get deployments -n escrow-prod
kubectl get pods -n escrow-prod
kubectl get svc -n escrow-prod

# Scale if needed
kubectl scale deployment escrow-backend --replicas=5 -n escrow-prod

# View logs
kubectl logs -f deployment/escrow-backend -n escrow-prod
```

## Bitcoin & Lightning Configuration

### LND Mainnet Setup

Create `lnd.conf`:

```ini
[Application Options]
network=mainnet
debuglevel=info
logdir=./logs
datadir=./data

# Wallet configuration
wallet-unlock-password-file=/run/secrets/lnd-wallet-password

# Network
listen=0.0.0.0:9735
rpclisten=127.0.0.1:10010
restlisten=0.0.0.0:8081

# Bitcoin backend
bitcoin.active=true
bitcoin.mainnet=true
bitcoin.node=bitcoind

[bitcoind]
bitcoind.rpcuser=bitcoin_rpc_user
bitcoind.rpcpass=bitcoin_rpc_password
bitcoind.zmqpubrawblock=tcp://127.0.0.1:28332
bitcoind.zmqpubrawtx=tcp://127.0.0.1:28333

[Bitcoin]
bitcoin.defaultchanconfs=3
bitcoin.minhtlclimit=1000
bitcoin.maxhtlclimit=16777215

[Routing]
routing.assumechanvalid=true

[protocol]
protocol.wumpc=true
protocol.simple-taproot-sigsas=true
```

Docker deployment with Kubernetes persistent volumes:

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: lnd-data
  namespace: escrow-prod
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 500Gi

---
apiVersion: v1
kind: ConfigMap
metadata:
  name: lnd-config
  namespace: escrow-prod
data:
  lnd.conf: |
    [Application Options]
    network=mainnet
    ...

---
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: lnd
  namespace: escrow-prod
spec:
  serviceName: lnd
  replicas: 1
  selector:
    matchLabels:
      app: lnd
  template:
    metadata:
      labels:
        app: lnd
    spec:
      containers:
      - name: lnd
        image: btcinc/lnd:latest
        ports:
        - containerPort: 9735
          name: p2p
        - containerPort: 10010
          name: rpc
        - containerPort: 8081
          name: rest
        volumeMounts:
        - name: lnd-data
          mountPath: /root/.lnd
        - name: lnd-config
          mountPath: /root/.lnd/lnd.conf
          subPath: lnd.conf
  volumeClaimTemplates:
  - metadata:
      name: lnd-data
    spec:
      accessModes: [ "ReadWriteOnce" ]
      resources:
        requests:
          storage: 500Gi
```

### Bitcoin Core Mainnet

```yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: bitcoind
  namespace: escrow-prod
spec:
  serviceName: bitcoind
  replicas: 1
  selector:
    matchLabels:
      app: bitcoind
  template:
    metadata:
      labels:
        app: bitcoind
    spec:
      containers:
      - name: bitcoind
        image: btcinc/bitcoin:latest
        args:
          - "-mainnet"
          - "-dbcache=4000"
          - "-zmqpubrawblock=tcp://0.0.0.0:28332"
          - "-zmqpubrawtx=tcp://0.0.0.0:28333"
          - "-rpcbind=0.0.0.0"
          - "-rpcallowip=0.0.0.0/0"
        ports:
        - containerPort: 8333
          name: p2p
        - containerPort: 8332
          name: rpc
        - containerPort: 28332
          name: zmq-block
        - containerPort: 28333
          name: zmq-tx
        volumeMounts:
        - name: bitcoind-data
          mountPath: /data
        resources:
          requests:
            memory: "4Gi"
            cpu: "2"
          limits:
            memory: "8Gi"
            cpu: "4"
  volumeClaimTemplates:
  - metadata:
      name: bitcoind-data
    spec:
      accessModes: [ "ReadWriteOnce" ]
      resources:
        requests:
          storage: 600Gi
```

## Monitoring & Observability

### Prometheus Setup

Create `monitoring/prometheus.yml`:

```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

alerting:
  alertmanagers:
    - static_configs:
        - targets:
            - alertmanager:9093

rule_files:
  - 'alerts.yml'

scrape_configs:
  - job_name: 'escrow-backend'
    static_configs:
      - targets: ['escrow-backend-svc:8080']
    metrics_path: '/metrics'

  - job_name: 'lnd'
    static_configs:
      - targets: ['lnd:8081']

  - job_name: 'postgres'
    static_configs:
      - targets: ['postgres-exporter:9187']

  - job_name: 'redis'
    static_configs:
      - targets: ['redis-exporter:9121']
```

Deploy to Kubernetes:

```yaml
apiVersion: helm.sh/v1
kind: HelmChart
metadata:
  name: prometheus
  namespace: escrow-prod
spec:
  chart: prometheus-community/kube-prometheus-stack
  values:
    prometheus:
      prometheusSpec:
        retention: 30d
        storageSpec:
          volumeClaimTemplate:
            spec:
              accessModes: ["ReadWriteOnce"]
              resources:
                requests:
                  storage: 50Gi
```

### Alerting Rules

Create `monitoring/alerts.yml`:

```yaml
groups:
  - name: escrow_platform
    rules:
      - alert: HighTradeFailureRate
        expr: |
          (rate(escrow_dispute_resolved_total[5m]) / rate(escrow_trade_completed_total[5m])) > 0.1
        for: 5m
        annotations:
          summary: "High trade failure rate detected (>10%)"

      - alert: HTLCTimeoutIncreasing
        expr: |
          rate(escrow_htlc_timeout_total[5m]) > 1
        for: 10m
        annotations:
          summary: "HTLC timeout rate exceeding 1/min"

      - alert: DatabaseConnectionPoolExhausted
        expr: |
          db_connections_active / db_connections_max > 0.8
        for: 5m
        annotations:
          summary: "Database connection pool at >80% capacity"

      - alert: RedisMemoryHigh
        expr: |
          redis_memory_used_bytes / redis_memory_max_bytes > 0.85
        for: 5m
        annotations:
          summary: "Redis memory usage >85%"

      - alert: BackendAPIResponseTimeSlow
        expr: |
          histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m])) > 1
        for: 10m
        annotations:
          summary: "API p95 response time >1s"

      - alert: LNDChannelBalanceLow
        expr: |
          lnd_channel_balance_sats / lnd_channel_capacity_sats < 0.2
        for: 30m
        annotations:
          summary: "LND outbound channel balance <20%"
```

### Grafana Dashboards

Pre-built dashboards available for:
- Platform metrics (trades/disputes)
- Database performance
- Redis cache hit rate
- LND channel balance & payments
- API response times

## Logging Strategy

### Centralized Logging (ELK Stack)

```yaml
# Filebeat on each K8s node
apiVersion: daemonset
kind: DaemonSet
metadata:
  name: filebeat
  namespace: escrow-prod
spec:
  template:
    spec:
      containers:
      - name: filebeat
        image: docker.elastic.co/beats/filebeat:latest
        volumeMounts:
        - name: varlog
          mountPath: /var/log
        - name: varlibdockercontainers
          mountPath: /var/lib/docker/containers
          readOnly: true
        - name: filebeat-config
          mountPath: /etc/filebeat
      volumes:
      - name: varlog
        hostPath:
          path: /var/log
      - name: varlibdockercontainers
        hostPath:
          path: /var/lib/docker/containers
      - name: filebeat-config
        configMap:
          name: filebeat-config

---
# Elasticsearch & Kibana
helm install elasticsearch elastic/elasticsearch -n escrow-prod
helm install kibana elastic/kibana -n escrow-prod
```

### Structured Logging in Go

```go
// Already implemented in backend with sirupsen/logrus
log := logrus.New()
log.SetFormatter(&logrus.JSONFormatter{})

log.WithFields(logrus.Fields{
    "trade_id": tradeID,
    "status": status,
    "duration_ms": elapsed,
}).Info("Trade settled")
```

This outputs structured JSON that Filebeat can parse and send to Elasticsearch.

## Backup & Disaster Recovery

### Database Backups

```bash
# Daily snapshot to S3
0 2 * * * aws rds create-db-snapshot --db-instance-identifier escrow-prod-db --db-snapshot-identifier escrow-prod-db-$(date +\%Y\%m\%d)

# Verify restoration process weekly
0 3 * * 0 ./restore-test.sh  # Restore to staging, verify tables
```

### Key Material Backups

```bash
# Backup LND wallet seed words securely
# Store in AWS Secrets Manager (encrypted, rotated quarterly)
aws secretsmanager create-secret \
  --name escrow-lnd-seed \
  --secret-string file://lnd-seed.secure

# Backup escrow preimage key material
# Hardware security module (HSM) in production
```

### Disaster Recovery Runbook

1. **Database Loss**: Restore from RDS snapshot (15-min recovery time)
2. **LND Node Loss**: Restore wallet from seed, rescan blockchain (1-2 hours)
3. **Escrow Preimage Loss**: Use manual dispute resolution for affected HTLCs
4. **Complete Service Outage**: Fail over to standby K8s cluster in different region

## Performance Tuning

### Database

```sql
-- Set work_mem for complex queries
SET work_mem = '256MB';

-- Enable parallel queries
ALTER SYSTEM SET max_parallel_workers_per_gather = 4;

-- Connection pooling via PgBouncer
-- Max 1000 connections, 25 per database
```

### Redis

```yaml
# K8s Redis with persistence
redis-cli CONFIG SET maxmemory 2gb
redis-cli CONFIG SET maxmemory-policy allkeys-lru
redis-cli CONFIG SET appendonly yes
redis-cli CONFIG REWRITE
```

### API Server

Go already uses:
- Gin framework (low-overhead routing)
- Connection pooling for DB/Redis
- Goroutine per request (efficient)

Add rate limiting:

```go
// In cmd/server.go
import "github.com/gin-contrib/ratelimit"

store := ratelimit.InMemoryStore(&rate.Limit{
    Freq: rate.Every(time.Second),
    Burst: 100,
})
middleware := ratelimit.RateLimiter(store, ratelimit.DefaultKeyFunc)

router.Use(middleware)
```

## Security Hardening

### Network Security

```yaml
# Network Policy: Only allow traffic between backend and frontend
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: escrow-backend-netpol
  namespace: escrow-prod
spec:
  podSelector:
    matchLabels:
      app: escrow-backend
  policyTypes:
  - Ingress
  ingress:
  - from:
    - podSelector:
        matchLabels:
          app: escrow-web
    ports:
    - protocol: TCP
      port: 8080
```

### Secrets Management

```bash
# Rotate DB password quarterly
./scripts/rotate-db-password.sh

# Verify key material access
aws secretsmanager describe-secret --secret-id escrow-db-password
```

### API Security

- [ ] Enable HTTPS only (redirect HTTP to HTTPS)
- [ ] HSTS headers (Strict-Transport-Security)
- [ ] CORS whitelist known domains only
- [ ] Disable debug endpoints in production
- [ ] Rate limit login attempts (5 attempts / 15 min)
- [ ] Require MFA for admin accounts

## Rollback Procedure

```bash
# If deployment causes issues:

# 1. Check current version
kubectl get deployment escrow-backend -o jsonpath='{.spec.template.spec.containers[0].image}'

# 2. Rollout previous version
kubectl rollout undo deployment escrow-backend

# 3. Verify status
kubectl rollout status deployment escrow-backend

# 4. Check application logs
kubectl logs -f deployment/escrow-backend

# 5. Manual rollback if needed
kubectl set image deployment/escrow-backend \
  escrow-backend=your-registry/escrow-backend:v1.0.0
```

## Monitoring checklist

- [ ] Prometheus scraping all targets
- [ ] Grafana dashboards created and tested
- [ ] Alert manager configured for Slack/PagerDuty
- [ ] ELK stack receiving logs
- [ ] Database backups running and tested
- [ ] LND channel balance monitored
- [ ] API response time SLAs set (p95 < 500ms)
- [ ] Error rate < 0.1%
- [ ] Uptime target: 99.5%

---

**For questions, contact the ops team or review AWS/K8s documentation.**
