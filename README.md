# Blog System API

A high-performance blog system API built with Go, featuring PostgreSQL for data storage, Redis for caching, and Elasticsearch for full-text search capabilities.

## Features

- **PostgreSQL Integration**: Optimized database queries with GIN indexes for tag-based searches
- **Redis Caching**: Cache-Aside pattern implementation with automatic cache invalidation
- **Elasticsearch Search**: Full-text search across post titles and content
- **Transaction Support**: ACID compliance for data integrity
- **Related Posts**: Advanced feature using Elasticsearch bool queries
- **Docker Compose**: Complete containerized setup
- **Graceful Shutdown**: Proper resource cleanup and connection handling

## Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   PostgreSQL    │    │      Redis      │    │ Elasticsearch   │
│   (Primary DB)  │    │    (Cache)      │    │   (Search)      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 │
                    ┌─────────────────┐
                    │   Go API Server │
                    │   (Port 8080)   │
                    └─────────────────┘
```

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Git

### Running the Application

1. **Clone the repository:**
   ```bash
   git clone <repository-url>
   cd FinalProject
   ```

2. **Start all services:**
   ```bash
   docker-compose up --build
   ```

3. **Wait for all services to be healthy** (approximately 30-60 seconds)

4. **Verify the API is running:**
   ```bash
   curl http://localhost:8080/api/v1/health
   ```

## API Endpoints

### Base URL
```
http://localhost:8080/api/v1
```

### 1. Create a Post
**POST** `/posts`

Creates a new blog post with transaction support for activity logging.

```bash
curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My First Blog Post",
    "content": "This is the content of my first blog post. It contains useful information about Go programming.",
    "tags": ["go", "programming", "tutorial"]
  }'
```

**Response:**
```json
{
  "id": 1,
  "title": "My First Blog Post",
  "content": "This is the content of my first blog post...",
  "tags": ["go", "programming", "tutorial"],
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

### 2. Get a Post (with Cache-Aside Pattern)
**GET** `/posts/{id}`

Retrieves a post by ID using Redis caching with 5-minute TTL.

```bash
# Get post without related posts
curl http://localhost:8080/api/v1/posts/1

# Get post with related posts (bonus feature)
curl http://localhost:8080/api/v1/posts/1?include_related=true
```

### 3. Update a Post (with Cache Invalidation)
**PUT** `/posts/{id}`

Updates a post and invalidates the cache.

```bash
curl -X PUT http://localhost:8080/api/v1/posts/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated Blog Post Title",
    "content": "Updated content with new information.",
    "tags": ["go", "programming", "advanced"]
  }'
```

### 4. Search Posts by Tag (PostgreSQL GIN Index)
**GET** `/posts/search-by-tag?tag={tag_name}`

Searches posts containing a specific tag using optimized GIN index.

```bash
curl "http://localhost:8080/api/v1/posts/search-by-tag?tag=go"
```

### 5. Full-Text Search (Elasticsearch)
**GET** `/posts/search?q={query_string}`

Performs full-text search across post titles and content.

```bash
curl "http://localhost:8080/api/v1/posts/search?q=programming%20tutorial"
```

### 6. Health Check
**GET** `/health`

Returns the API health status.

```bash
curl http://localhost:8080/api/v1/health
```

## Testing the Complete Workflow

Here's a complete test sequence to verify all functionality:

```bash
# 1. Create some test posts
curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -d '{"title": "Go Basics", "content": "Learn Go programming fundamentals", "tags": ["go", "basics"]}'

curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -d '{"title": "Advanced Go", "content": "Advanced Go programming techniques", "tags": ["go", "advanced"]}'

curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -d '{"title": "Python Tutorial", "content": "Python programming guide", "tags": ["python", "tutorial"]}'

# 2. Test cache-aside pattern (first call - cache miss, second call - cache hit)
curl http://localhost:8080/api/v1/posts/1
curl http://localhost:8080/api/v1/posts/1

# 3. Test tag-based search
curl "http://localhost:8080/api/v1/posts/search-by-tag?tag=go"

# 4. Test full-text search
curl "http://localhost:8080/api/v1/posts/search?q=programming"

# 5. Test cache invalidation
curl -X PUT http://localhost:8080/api/v1/posts/1 \
  -H "Content-Type: application/json" \
  -d '{"title": "Updated Go Basics", "content": "Updated content about Go"}'

# 6. Test related posts feature
curl "http://localhost:8080/api/v1/posts/1?include_related=true"
```

## Project Structure

```
/
├── api/                    # HTTP handlers and routing
│   ├── handler.go         # Request handlers
│   └── router.go          # Route definitions and middleware
├── cmd/server/            # Application entry point
│   └── main.go           # Main application
├── config/               # Configuration management
│   └── config.go         # Environment-based configuration
├── internal/             # Internal packages
│   ├── cache/           # Redis caching logic
│   ├── database/        # PostgreSQL operations
│   ├── model/           # Data models and validation
│   └── search/          # Elasticsearch integration
├── migrations/          # Database migrations
│   └── 001_init.sql    # Initial schema
├── docker-compose.yml   # Multi-service setup
├── Dockerfile          # Go application container
├── go.mod             # Go module definition
├── go.sum             # Go module checksums
├── README.md          # This file
└── TODO.md            # Project task tracking
```

## Environment Variables

The application supports the following environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `bloguser` | PostgreSQL username |
| `DB_PASSWORD` | `blogpass` | PostgreSQL password |
| `DB_NAME` | `blogdb` | PostgreSQL database name |
| `REDIS_HOST` | `localhost` | Redis host |
| `REDIS_PORT` | `6379` | Redis port |
| `ELASTICSEARCH_URL` | `http://localhost:9200` | Elasticsearch URL |
| `SERVER_PORT` | `8080` | API server port |

## Development

### Running Locally (without Docker)

1. **Start the required services:**
   ```bash
   docker-compose up postgres redis elasticsearch
   ```

2. **Run the Go application:**
   ```bash
   go run cmd/server/main.go
   ```

### Running Tests

```bash
go test ./...
```

## Performance Features

- **GIN Index**: Optimized tag-based searches in PostgreSQL
- **Connection Pooling**: Configured for PostgreSQL connections
- **Redis Caching**: 5-minute TTL with automatic invalidation
- **Elasticsearch Indexing**: Real-time search index updates
- **Graceful Shutdown**: Proper cleanup of resources

## Troubleshooting

### Common Issues

1. **Services not starting**: Wait for health checks to pass
2. **Connection refused**: Ensure all services are healthy
3. **Search not working**: Verify Elasticsearch index creation
4. **Cache issues**: Check Redis connectivity

### Logs

View application logs:
```bash
docker-compose logs api
```

View all service logs:
```bash
docker-compose logs
```

## License

This project is part of a training exercise and is for educational purposes.
