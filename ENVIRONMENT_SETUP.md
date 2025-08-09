# Environment Configuration Guide

This guide explains how to set up and manage different environments for the Go Circuit Breaker application.

## Available Environments

### 1. Development Environment
- **File**: `.env.development`
- **Purpose**: Local development with debugging enabled
- **Features**:
  - Debug mode enabled
  - Hot reload support
  - Relaxed security settings
  - Local database and Redis
  - Detailed logging

### 2. Production Environment
- **File**: `.env.production`
- **Purpose**: Production deployment
- **Features**:
  - Optimized performance settings
  - Enhanced security
  - SSL/TLS enabled
  - Connection pooling
  - Monitoring and metrics
  - Graceful shutdown

### 3. Testing Environment
- **File**: `.env.testing`
- **Purpose**: Automated testing and CI/CD
- **Features**:
  - Fast test execution
  - Isolated test databases
  - Mock services
  - Parallel testing support
  - Coverage reporting

## Quick Start

### Using Makefile (Recommended)

```bash
# Setup development environment
make env-dev

# Setup production environment
make env-prod

# Setup testing environment
make env-test

# Start development server
make dev

# Run tests
make test

# Build for production
make build-prod
```

### Using Scripts Directly

#### Windows (PowerShell)
```powershell
# Setup development environment
.\scripts\env-setup.ps1 -Environment development

# Setup production environment
.\scripts\env-setup.ps1 -Environment production

# Setup testing environment
.\scripts\env-setup.ps1 -Environment testing
```

#### Linux/macOS (Bash)
```bash
# Setup development environment
./scripts/env-setup.sh development

# Setup production environment
./scripts/env-setup.sh production

# Setup testing environment
./scripts/env-setup.sh testing
```

## Environment Variables

### Database Configuration
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=go_circuit_db
DB_SSL_MODE=disable
```

### Redis Configuration
```env
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

### JWT Configuration
```env
JWT_SECRET=your-super-secret-jwt-key-change-in-production
JWT_EXPIRY=24h
JWT_REFRESH_EXPIRY=168h
```

### Server Configuration
```env
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
SERVER_READ_TIMEOUT=30s
SERVER_WRITE_TIMEOUT=30s
```

## Docker Setup

### Development with Docker Compose
```bash
# Start all services
docker-compose up -d

# Start specific services
docker-compose up -d postgres redis

# View logs
docker-compose logs -f app

# Stop all services
docker-compose down
```

### Production Deployment
```bash
# Build production image
docker build -t go_book_api:prod .

# Run with production environment
docker run -d \
  --name go_book_api_prod \
  --env-file .env.production \
  -p 8080:8080 \
  go_book_api:prod
```

### Testing with Docker
```bash
# Start test databases
docker-compose --profile testing up -d

# Run tests
make test

# Cleanup test containers
docker-compose --profile testing down -v
```

## Monitoring and Observability

### Prometheus Metrics
- **URL**: http://localhost:9090
- **Metrics**: Application metrics, system metrics, custom business metrics

### Grafana Dashboards
- **URL**: http://localhost:3000
- **Credentials**: admin/admin
- **Dashboards**: Pre-configured dashboards for application monitoring

### Elasticsearch & Kibana
- **Elasticsearch**: http://localhost:9200
- **Kibana**: http://localhost:5601
- **Purpose**: Centralized logging and log analysis

### Jaeger Tracing
- **URL**: http://localhost:16686
- **Purpose**: Distributed tracing and request flow analysis

## SSL/TLS Configuration

### Generate Self-Signed Certificates (Development)
```bash
# Using provided script
./scripts/generate-ssl.sh

# Or using PowerShell on Windows
.\scripts\generate-ssl.ps1
```

### Production Certificates
For production, use certificates from a trusted CA:
1. Obtain certificates from Let's Encrypt, DigiCert, etc.
2. Place certificates in `config/nginx/ssl/`
3. Update `docker-compose.yml` volume mounts

## Database Migrations

### Run Migrations
```bash
# Using Makefile
make db-migrate

# Using Docker Compose
docker-compose --profile migration up migrate

# Manual execution
go run cmd/main.go migrate
```

### Seed Database
```bash
# Using Makefile
make db-seed

# Using Docker Compose
docker-compose --profile seeding up seed

# Manual execution
go run cmd/main.go seed
```

## Environment-Specific Features

### Development
- **Hot Reload**: Automatic restart on code changes
- **Debug Logging**: Detailed logs for debugging
- **CORS**: Permissive CORS settings
- **Profiling**: CPU and memory profiling enabled

### Production
- **Performance**: Optimized for high throughput
- **Security**: Enhanced security headers and settings
- **Monitoring**: Comprehensive metrics and alerting
- **Scaling**: Ready for horizontal scaling

### Testing
- **Isolation**: Separate test databases
- **Speed**: Optimized for fast test execution
- **Coverage**: Code coverage reporting
- **Mocking**: Mock external services

## Troubleshooting

### Common Issues

1. **Port Conflicts**
   ```bash
   # Check port usage
   netstat -tulpn | grep :8080
   
   # Kill process using port
   sudo kill -9 $(lsof -t -i:8080)
   ```

2. **Database Connection Issues**
   ```bash
   # Check database status
   docker-compose ps postgres
   
   # View database logs
   docker-compose logs postgres
   ```

3. **Redis Connection Issues**
   ```bash
   # Test Redis connection
   redis-cli ping
   
   # Check Redis logs
   docker-compose logs redis
   ```

### Environment Validation
```bash
# Check environment setup
make check

# Validate configuration
go run cmd/main.go validate

# Test database connection
go run cmd/main.go db-test
```

## Security Considerations

### Development
- Use default passwords (change for production)
- Disable SSL verification for local development
- Enable debug endpoints

### Production
- **Strong Passwords**: Use complex, unique passwords
- **SSL/TLS**: Enable HTTPS with valid certificates
- **Secrets Management**: Use environment variables or secret managers
- **Network Security**: Restrict network access
- **Regular Updates**: Keep dependencies updated

### Testing
- Use isolated test databases
- Mock external services
- Avoid real credentials in tests

## Performance Tuning

### Database
```env
# Connection pooling
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=300s
```

### Redis
```env
# Connection pooling
REDIS_POOL_SIZE=10
REDIS_MIN_IDLE_CONNS=5
REDIS_POOL_TIMEOUT=30s
```

### Application
```env
# Server timeouts
SERVER_READ_TIMEOUT=30s
SERVER_WRITE_TIMEOUT=30s
SERVER_IDLE_TIMEOUT=120s

# Rate limiting
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=60s
```

## Backup and Recovery

### Database Backup
```bash
# Create backup
docker exec go_book_api_postgres pg_dump -U postgres go_circuit_db > backup.sql

# Restore backup
docker exec -i go_book_api_postgres psql -U postgres go_circuit_db < backup.sql
```

### Redis Backup
```bash
# Create backup
docker exec go_book_api_redis redis-cli BGSAVE

# Copy backup file
docker cp go_book_api_redis:/data/dump.rdb ./redis-backup.rdb
```

## Contributing

When adding new environment variables:
1. Add to all environment files (`.env.development`, `.env.production`, `.env.testing`)
2. Update `.env.example`
3. Document in this README
4. Update validation scripts
5. Add to Docker Compose if needed

## Support

For issues related to environment setup:
1. Check this documentation
2. Review logs: `docker-compose logs`
3. Validate configuration: `make check`
4. Create an issue with environment details