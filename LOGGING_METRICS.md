# Logging and Metrics with ELK Stack

This document describes the logging and metrics implementation for the Go Circuit Breaker application using the ELK stack (Elasticsearch, Logstash, Kibana) and Prometheus/Grafana.

## Overview

The application now includes comprehensive logging and metrics collection to monitor:
- API response times
- Database query performance
- Application errors and events
- System metrics

## Components

### 1. Logging (ELK Stack)

#### Elasticsearch
- **Purpose**: Store and index application logs
- **Port**: 9200
- **Index**: `go-circuit-logs`

#### Kibana
- **Purpose**: Visualize and search logs
- **Port**: 5601
- **URL**: http://localhost:5601

#### Logger Features
- Structured JSON logging
- Automatic log shipping to Elasticsearch
- API request/response logging
- Database query time logging
- Error logging with context

### 2. Metrics (Prometheus + Grafana)

#### Prometheus
- **Purpose**: Collect and store metrics
- **Port**: 9090
- **URL**: http://localhost:9090

#### Grafana
- **Purpose**: Visualize metrics dashboards
- **Port**: 3000
- **URL**: http://localhost:3000
- **Default Login**: admin/admin

#### Available Metrics

##### HTTP Metrics
- `http_requests_total`: Total number of HTTP requests
- `http_request_duration_seconds`: HTTP request duration histogram
- `http_requests_in_flight`: Number of requests currently being processed

##### Database Metrics
- `db_query_duration_seconds`: Database query duration histogram
- `db_queries_total`: Total number of database queries
- `db_connections_active`: Number of active database connections

##### Application Metrics
- `active_users`: Number of currently active users
- `cache_operations_total`: Cache hit/miss statistics
- `circuit_breaker_state`: Circuit breaker state monitoring

## Configuration

### Environment Variables

```bash
# Elasticsearch Configuration
ELASTICSEARCH_URL=http://localhost:9200
ELASTICSEARCH_INDEX=go-circuit-logs

# Logging Configuration
LOG_LEVEL=info
LOG_FORMAT=json
```

### Log Levels
- `debug`: Detailed information for debugging
- `info`: General information about application flow
- `warn`: Warning messages
- `error`: Error conditions
- `fatal`: Critical errors that cause application termination

## Usage

### Starting the Stack

1. **Start all services**:
   ```bash
   docker-compose up -d
   ```

2. **Wait for services to be ready**:
   - Elasticsearch: http://localhost:9200/_cluster/health
   - Kibana: http://localhost:5601
   - Prometheus: http://localhost:9090
   - Grafana: http://localhost:3000

3. **Access the application**:
   - API: http://localhost:8080
   - Metrics endpoint: http://localhost:8080/metrics
   - Health check: http://localhost:8080/health

### Kibana Setup

1. Open Kibana at http://localhost:5601
2. Go to "Stack Management" > "Index Patterns"
3. Create index pattern: `go-circuit-logs*`
4. Set time field: `@timestamp`
5. Go to "Discover" to view logs

### Grafana Setup

1. Open Grafana at http://localhost:3000
2. Login with admin/admin
3. Prometheus datasource is automatically configured
4. Import the pre-built dashboard: "Go Circuit Breaker Dashboard"

## Log Structure

### API Request Logs
```json
{
  "@timestamp": "2024-01-15T10:30:00Z",
  "level": "info",
  "message": "API request processed",
  "service": "go-circuit-breaker",
  "method": "GET",
  "path": "/api/books",
  "status_code": 200,
  "duration_ms": 45.2,
  "ip": "192.168.1.100",
  "user_agent": "Mozilla/5.0...",
  "user_id": "123"
}
```

### Database Query Logs
```json
{
  "@timestamp": "2024-01-15T10:30:00Z",
  "level": "debug",
  "message": "Database query executed",
  "service": "go-circuit-breaker",
  "query": "SELECT * FROM books WHERE id = $1",
  "query_time_ms": 12.5
}
```

### Error Logs
```json
{
  "@timestamp": "2024-01-15T10:30:00Z",
  "level": "error",
  "message": "Error occurred",
  "service": "go-circuit-breaker",
  "error": "database connection failed",
  "context": "user registration",
  "user_id": "123"
}
```

## Monitoring Queries

### Prometheus Queries

#### API Performance
```promql
# Request rate
rate(http_requests_total[5m])

# 95th percentile response time
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))

# Error rate
rate(http_requests_total{status_code=~"5.."}[5m])
```

#### Database Performance
```promql
# Query rate
rate(db_queries_total[5m])

# 95th percentile query time
histogram_quantile(0.95, rate(db_query_duration_seconds_bucket[5m]))

# Error rate
rate(db_queries_total{status="error"}[5m])
```

### Kibana Queries

#### Find slow API requests
```
level:"info" AND message:"API request processed" AND duration_ms:>1000
```

#### Find database errors
```
level:"error" AND message:"Database query failed"
```

#### Find requests by user
```
user_id:"123" AND level:"info"
```

## Alerting

### Recommended Alerts

1. **High Error Rate**: Error rate > 5%
2. **Slow Response Time**: 95th percentile > 1s
3. **Database Issues**: Query error rate > 1%
4. **High Memory Usage**: Memory usage > 80%
5. **Service Down**: No metrics received for 1 minute

## Troubleshooting

### Common Issues

1. **Elasticsearch not starting**:
   - Check available memory (requires at least 512MB)
   - Verify port 9200 is not in use

2. **Logs not appearing in Kibana**:
   - Check Elasticsearch health
   - Verify index pattern configuration
   - Check application logs for Elasticsearch connection errors

3. **Metrics not appearing in Grafana**:
   - Verify Prometheus is scraping the application
   - Check `/metrics` endpoint is accessible
   - Verify Prometheus configuration

### Log Commands

```bash
# View application logs
docker-compose logs app

# View Elasticsearch logs
docker-compose logs elasticsearch

# View Kibana logs
docker-compose logs kibana

# View Prometheus logs
docker-compose logs prometheus

# View Grafana logs
docker-compose logs grafana
```

## Performance Impact

- **Logging**: Minimal impact (~1-2ms per request)
- **Metrics**: Very low impact (~0.1ms per request)
- **Elasticsearch**: Async logging prevents blocking
- **Memory**: Additional ~50MB for instrumentation

## Security Considerations

- Logs may contain sensitive information - configure log retention
- Elasticsearch and Kibana are configured without authentication for development
- For production, enable security features and authentication
- Consider log anonymization for PII data