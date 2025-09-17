# Operational Documentation

## Table of Contents
- [Deployment Procedures](#deployment-procedures)
- [Monitoring and Health Checks](#monitoring-and-health-checks)
- [Troubleshooting Guide](#troubleshooting-guide)
- [Scaling Considerations](#scaling-considerations)
- [Backup and Recovery](#backup-and-recovery)
- [Performance Tuning](#performance-tuning)

## Deployment Procedures

### Prerequisites
- Docker Engine 20.10+
- Docker Compose 2.0+
- Minimum 4GB RAM, 2 CPU cores
- 10GB available disk space

### Initial Deployment

#### 1. Environment Setup
```bash
# Clone repository
git clone <repository-url>
cd FinalProject

# Verify Docker installation
docker --version
docker compose version

# Check system resources
docker system df
```

#### 2. Configuration Review
```bash
# Review docker-compose.yml
cat docker-compose.yml

# Verify port availability
netstat -tulpn | grep -E ':(5433|6380|8080|9200)'

# Check environment variables (optional)
cat .env  # If using environment file
```

#### 3. Service Deployment
```bash
# Build and start all services
docker compose up --build -d

# Verify all services are running
docker compose ps

# Check service health
docker compose logs --tail=50
```

#### 4. Health Verification
```bash
# API health check
curl http://localhost:8080/api/v1/health

# Database connectivity
docker compose exec postgres pg_isready -U bloguser -d blogdb

# Redis connectivity
docker compose exec redis redis-cli ping

# Elasticsearch connectivity
curl http://localhost:9200/_cluster/health
```

### Production Deployment Considerations

#### Environment Variables
```bash
# Production environment file (.env.prod)
DB_HOST=postgres
DB_PORT=5432
DB_USER=bloguser
DB_PASSWORD=<secure-password>
DB_NAME=blogdb

REDIS_HOST=redis
REDIS_PORT=6379

ELASTICSEARCH_URL=http://elasticsearch:9200

SERVER_PORT=8080
```

#### Security Hardening
```yaml
# docker-compose.prod.yml
services:
  postgres:
    environment:
      POSTGRES_PASSWORD_FILE: /run/secrets/db_password
    secrets:
      - db_password
  
  api:
    environment:
      - ENVIRONMENT=production
    restart: unless-stopped

secrets:
  db_password:
    file: ./secrets/db_password.txt
```

## Monitoring and Health Checks

### Built-in Health Checks

#### Docker Health Checks
```yaml
# Configured in docker-compose.yml
healthcheck:
  test: ["CMD-SHELL", "pg_isready -U bloguser -d blogdb"]
  interval: 10s
  timeout: 5s
  retries: 5
```

#### API Health Endpoint
```bash
# Health check endpoint
GET /api/v1/health

# Response format
{
  "status": "healthy",
  "service": "blog-api",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### Service Monitoring

#### Container Status Monitoring
```bash
# Check all container status
docker compose ps

# Monitor container resource usage
docker stats

# View container logs
docker compose logs -f [service-name]
```

#### Database Monitoring
```bash
# PostgreSQL connection monitoring
docker compose exec postgres psql -U bloguser -d blogdb -c "SELECT count(*) FROM posts;"

# Check active connections
docker compose exec postgres psql -U bloguser -d blogdb -c "SELECT count(*) FROM pg_stat_activity;"

# Monitor database size
docker compose exec postgres psql -U bloguser -d blogdb -c "SELECT pg_size_pretty(pg_database_size('blogdb'));"
```

#### Cache Monitoring
```bash
# Redis info
docker compose exec redis redis-cli info memory

# Check cached keys
docker compose exec redis redis-cli keys "post:*"

# Monitor cache hit ratio
docker compose exec redis redis-cli info stats | grep keyspace
```

#### Search Engine Monitoring
```bash
# Elasticsearch cluster health
curl http://localhost:9200/_cluster/health?pretty

# Index statistics
curl http://localhost:9200/posts/_stats?pretty

# Node information
curl http://localhost:9200/_nodes/stats?pretty
```

### Log Management

#### Centralized Logging
```bash
# View all service logs
docker compose logs

# Follow logs in real-time
docker compose logs -f

# Filter logs by service
docker compose logs api
docker compose logs postgres
```

#### Log Rotation Configuration
```yaml
# docker-compose.yml logging configuration
services:
  api:
    logging:
      driver: "json-file"
      options:
        max-size: "10m"
        max-file: "3"
```

## Troubleshooting Guide

### Common Issues and Solutions

#### 1. Port Conflicts
**Symptoms**: `port is already allocated` error
```bash
# Check port usage
netstat -tulpn | grep :5432
lsof -i :5432

# Solution: Stop conflicting services or change ports
docker compose down
# Edit docker-compose.yml to use different ports
docker compose up -d
```

#### 2. Database Connection Issues
**Symptoms**: `connection refused` or `timeout` errors
```bash
# Check PostgreSQL container status
docker compose ps postgres

# Verify database is accepting connections
docker compose exec postgres pg_isready -U bloguser

# Check logs for errors
docker compose logs postgres

# Solution: Restart PostgreSQL service
docker compose restart postgres
```

#### 3. Cache Connection Issues
**Symptoms**: Redis connection timeouts
```bash
# Check Redis container status
docker compose ps redis

# Test Redis connectivity
docker compose exec redis redis-cli ping

# Check Redis logs
docker compose logs redis

# Solution: Restart Redis service
docker compose restart redis
```

#### 4. Search Service Issues
**Symptoms**: Elasticsearch connection errors
```bash
# Check Elasticsearch status
curl http://localhost:9200/_cluster/health

# Check container logs
docker compose logs elasticsearch

# Check disk space (common issue)
df -h

# Solution: Restart Elasticsearch
docker compose restart elasticsearch
```

#### 5. API Service Issues
**Symptoms**: HTTP 500 errors, service unavailable
```bash
# Check API container status
docker compose ps api

# View API logs
docker compose logs api

# Check dependencies
curl http://localhost:8080/api/v1/health

# Solution: Restart API service
docker compose restart api
```

### Performance Issues

#### High Memory Usage
```bash
# Check container memory usage
docker stats --no-stream

# Check system memory
free -h

# Solution: Adjust container limits
# Edit docker-compose.yml
services:
  elasticsearch:
    environment:
      - "ES_JAVA_OPTS=-Xms512m -Xmx512m"
```

#### Slow Database Queries
```bash
# Enable query logging in PostgreSQL
docker compose exec postgres psql -U bloguser -d blogdb -c "ALTER SYSTEM SET log_statement = 'all';"

# Check slow queries
docker compose logs postgres | grep "duration"

# Solution: Add indexes, optimize queries
```

#### Cache Miss Issues
```bash
# Check cache hit ratio
docker compose exec redis redis-cli info stats

# Monitor cache keys
docker compose exec redis redis-cli monitor

# Solution: Adjust TTL, check cache invalidation logic
```

## Scaling Considerations

### Horizontal Scaling

#### API Server Scaling
```yaml
# docker-compose.scale.yml
services:
  api:
    deploy:
      replicas: 3
  
  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf
    depends_on:
      - api
```

#### Load Balancer Configuration
```nginx
# nginx.conf
upstream api_servers {
    server api_1:8080;
    server api_2:8080;
    server api_3:8080;
}

server {
    listen 80;
    location / {
        proxy_pass http://api_servers;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### Vertical Scaling

#### Resource Allocation
```yaml
# docker-compose.yml resource limits
services:
  postgres:
    deploy:
      resources:
        limits:
          memory: 2G
          cpus: '1.0'
        reservations:
          memory: 1G
          cpus: '0.5'
```

#### Database Scaling
```bash
# PostgreSQL configuration tuning
# Edit postgresql.conf
shared_buffers = 256MB
effective_cache_size = 1GB
work_mem = 4MB
maintenance_work_mem = 64MB
```

### Auto-scaling (Future)

#### Container Orchestration
```yaml
# Kubernetes deployment example
apiVersion: apps/v1
kind: Deployment
metadata:
  name: blog-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: blog-api
  template:
    metadata:
      labels:
        app: blog-api
    spec:
      containers:
      - name: api
        image: blog-system:latest
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
```

## Backup and Recovery

### Database Backup

#### Automated Backup Script
```bash
#!/bin/bash
# backup.sh
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="/backups"
DB_NAME="blogdb"

# Create backup
docker compose exec -T postgres pg_dump -U bloguser -d $DB_NAME > "$BACKUP_DIR/backup_$DATE.sql"

# Compress backup
gzip "$BACKUP_DIR/backup_$DATE.sql"

# Remove old backups (keep 7 days)
find $BACKUP_DIR -name "backup_*.sql.gz" -mtime +7 -delete
```

#### Backup Verification
```bash
# Test backup integrity
gunzip -c backup_20240115_103000.sql.gz | head -20

# Verify backup size
ls -lh /backups/
```

### Data Recovery

#### Database Restore
```bash
# Stop services
docker compose down

# Start only database
docker compose up -d postgres

# Restore from backup
gunzip -c backup_20240115_103000.sql.gz | docker compose exec -T postgres psql -U bloguser -d blogdb

# Restart all services
docker compose up -d
```

#### Point-in-Time Recovery
```bash
# Enable WAL archiving (production setup)
# postgresql.conf
wal_level = replica
archive_mode = on
archive_command = 'cp %p /var/lib/postgresql/wal_archive/%f'
```

### Cache Recovery
```bash
# Redis persistence is handled automatically with AOF
# Check AOF file
docker compose exec redis ls -la /data/

# Manual cache warming (if needed)
curl http://localhost:8080/api/v1/posts/1  # Populates cache
```

### Search Index Recovery
```bash
# Reindex all posts from database
curl -X POST http://localhost:8080/api/v1/admin/reindex  # Future endpoint

# Manual index recreation
curl -X DELETE http://localhost:9200/posts
# Restart API service to recreate index
docker compose restart api
```

## Performance Tuning

### Database Optimization

#### PostgreSQL Configuration
```bash
# postgresql.conf optimizations
shared_buffers = 25% of RAM
effective_cache_size = 75% of RAM
work_mem = 4MB
maintenance_work_mem = 64MB
checkpoint_completion_target = 0.9
wal_buffers = 16MB
```

#### Index Monitoring
```sql
-- Check index usage
SELECT schemaname, tablename, indexname, idx_scan, idx_tup_read, idx_tup_fetch 
FROM pg_stat_user_indexes 
ORDER BY idx_scan DESC;

-- Identify unused indexes
SELECT schemaname, tablename, indexname 
FROM pg_stat_user_indexes 
WHERE idx_scan = 0;
```

### Cache Optimization

#### Redis Configuration
```bash
# redis.conf optimizations
maxmemory 256mb
maxmemory-policy allkeys-lru
save 900 1
save 300 10
save 60 10000
```

#### Cache Strategy Tuning
```go
// Adjust TTL based on usage patterns
const (
    PostCacheTTL = 5 * time.Minute   // Frequently accessed
    SearchCacheTTL = 1 * time.Minute // Search results
)
```

### Application Performance

#### Connection Pool Tuning
```go
// Optimize based on concurrent load
db.SetMaxOpenConns(25)        // Adjust based on load testing
db.SetMaxIdleConns(25)        // Keep connections ready
db.SetConnMaxLifetime(5 * time.Minute)
```

#### HTTP Server Tuning
```go
server := &http.Server{
    ReadTimeout:  15 * time.Second,
    WriteTimeout: 15 * time.Second,
    IdleTimeout:  60 * time.Second,
    MaxHeaderBytes: 1 << 20, // 1MB
}
```

### Monitoring Performance Metrics

#### Key Performance Indicators
- **Response Time**: < 100ms for cached requests
- **Throughput**: > 1000 requests/second
- **Error Rate**: < 0.1%
- **Cache Hit Ratio**: > 80%
- **Database Connection Usage**: < 80% of pool

#### Performance Testing
```bash
# Load testing with Apache Bench
ab -n 1000 -c 10 http://localhost:8080/api/v1/posts/1

# Stress testing
ab -n 10000 -c 100 http://localhost:8080/api/v1/health
```
