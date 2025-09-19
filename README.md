# Blog System API

A high-performance blog system API built with Go, featuring PostgreSQL for data storage, Redis for caching, and Elasticsearch for full-text search capabilities.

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

3. **Verify the API is running:**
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

# Get post with related posts
curl http://localhost:8080/api/v1/posts/1?include_related=true
```

### 3. Update a Post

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

### 4. Search Posts by Tag

**GET** `/posts/search-by-tag?tag={tag_name}`

Searches posts containing a specific tag using optimized GIN index.

```bash
curl "http://localhost:8080/api/v1/posts/search-by-tag?tag=go"
```

### 5. Full-Text Search

**GET** `/posts/search?q={query_string}`

Performs full-text search across post titles and content.

```bash
curl "http://localhost:8080/api/v1/posts/search?q=programming%20tutorial"
```

## Development

### Running Locally (without Docker)

1. **Start the required services:**

   ```bash
   docker-compose up -d
   ```

2. **Run the Go application:**
   ```bash
   go run cmd/server/main.go
   ```
