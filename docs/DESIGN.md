# Blog System Design Documentation

## Table of Contents
- [Database Schema Design](#database-schema-design)
- [API Design Patterns](#api-design-patterns)
- [Caching Strategy](#caching-strategy)
- [Search Implementation](#search-implementation)
- [Error Handling Strategy](#error-handling-strategy)
- [Security Considerations](#security-considerations)

## Database Schema Design

### Entity Relationship Diagram
```
┌─────────────────────────────────────┐
│               posts                 │
├─────────────────────────────────────┤
│ id (SERIAL PRIMARY KEY)             │
│ title (VARCHAR(255) NOT NULL)       │
│ content (TEXT NOT NULL)             │
│ tags (TEXT[] DEFAULT '{}')          │
│ created_at (TIMESTAMP DEFAULT NOW) │
│ updated_at (TIMESTAMP DEFAULT NOW) │
└─────────────────┬───────────────────┘
                  │
                  │ 1:N
                  │
┌─────────────────▼───────────────────┐
│           activity_logs             │
├─────────────────────────────────────┤
│ id (SERIAL PRIMARY KEY)             │
│ action (VARCHAR(100) NOT NULL)      │
│ post_id (INTEGER REFERENCES posts) │
│ logged_at (TIMESTAMP DEFAULT NOW)  │
└─────────────────────────────────────┘
```

### Table Specifications

#### Posts Table
```sql
CREATE TABLE posts (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    tags TEXT[] DEFAULT '{}',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- GIN Index for optimized tag-based searches
CREATE INDEX idx_posts_tags ON posts USING GIN (tags);

-- Trigger for automatic updated_at management
CREATE TRIGGER update_posts_updated_at 
    BEFORE UPDATE ON posts 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
```

**Design Decisions**:
- **SERIAL PRIMARY KEY**: Auto-incrementing integer for simplicity and performance
- **VARCHAR(255) for title**: Reasonable limit preventing excessively long titles
- **TEXT for content**: Unlimited content length for flexibility
- **TEXT[] for tags**: PostgreSQL array type with GIN index for efficient searches
- **Automatic timestamps**: Triggers ensure consistent timestamp management

#### Activity Logs Table
```sql
CREATE TABLE activity_logs (
    id SERIAL PRIMARY KEY,
    action VARCHAR(100) NOT NULL,
    post_id INTEGER REFERENCES posts(id) ON DELETE CASCADE,
    logged_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for efficient querying
CREATE INDEX idx_activity_logs_post_id ON activity_logs(post_id);
CREATE INDEX idx_activity_logs_logged_at ON activity_logs(logged_at);
```

**Design Decisions**:
- **Audit Trail**: Tracks all post-related activities for compliance and debugging
- **CASCADE DELETE**: Automatically removes logs when posts are deleted
- **Indexed Columns**: Optimized for queries by post_id and time-based filtering

### Index Strategy

#### GIN Index on Tags Array
```sql
CREATE INDEX idx_posts_tags ON posts USING GIN (tags);
```

**Benefits**:
- **O(log n) search complexity** for tag containment queries
- **Supports array operators**: `@>`, `&&`, `<@`
- **Optimized for queries**: `WHERE tags @> ARRAY['go']`

**Query Performance**:
- Tag-based searches: ~1-5ms for thousands of posts
- Multiple tag queries: Efficient intersection operations
- Partial tag matching: Supported with additional operators

#### B-tree Indexes
```sql
-- Primary key indexes (automatic)
-- Foreign key indexes for joins
CREATE INDEX idx_activity_logs_post_id ON activity_logs(post_id);
CREATE INDEX idx_activity_logs_logged_at ON activity_logs(logged_at);
```

## API Design Patterns

### RESTful Endpoint Structure

#### Resource-Based URLs
```
GET    /api/v1/posts           # List posts (future)
POST   /api/v1/posts           # Create post
GET    /api/v1/posts/{id}      # Get specific post
PUT    /api/v1/posts/{id}      # Update post
DELETE /api/v1/posts/{id}      # Delete post (future)

GET    /api/v1/posts/search-by-tag?tag={tag}  # Tag-based search
GET    /api/v1/posts/search?q={query}         # Full-text search
GET    /api/v1/health                         # Health check
```

#### HTTP Status Code Strategy
```go
// Success responses
200 OK          // Successful GET, PUT operations
201 Created     // Successful POST operations
204 No Content  // Successful DELETE operations

// Client error responses
400 Bad Request    // Invalid request payload or parameters
404 Not Found      // Resource not found
405 Method Not Allowed  // HTTP method not supported
422 Unprocessable Entity  // Validation errors

// Server error responses
500 Internal Server Error  // Unexpected server errors
503 Service Unavailable   // Service dependencies unavailable
```

### Request/Response Patterns

#### Standard Response Format
```json
{
  "id": 1,
  "title": "Post Title",
  "content": "Post content...",
  "tags": ["tag1", "tag2"],
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

#### Error Response Format
```json
{
  "error": "Validation failed",
  "message": "Title is required and cannot be empty",
  "code": "VALIDATION_ERROR",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

#### Search Response Format
```json
{
  "posts": [...],
  "total": 42,
  "query": "search term",
  "execution_time_ms": 15
}
```

### Content Negotiation
- **Accept**: `application/json` (primary)
- **Content-Type**: `application/json` for requests
- **Character Encoding**: UTF-8 default

### Validation Strategy

#### Request Validation
```go
type CreatePostRequest struct {
    Title   string   `json:"title" validate:"required,min=1,max=255"`
    Content string   `json:"content" validate:"required,min=1"`
    Tags    []string `json:"tags" validate:"dive,min=1,max=50"`
}
```

**Validation Rules**:
- **Title**: Required, 1-255 characters
- **Content**: Required, minimum 1 character
- **Tags**: Optional, each tag 1-50 characters, maximum 10 tags

## Caching Strategy

### Cache-Aside Pattern Implementation

#### Cache Key Strategy
```
Pattern: post:{id}
Examples:
- post:1
- post:42
- post:1337
```

#### Cache Flow Diagram
```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│   Client    │    │  API Server │    │    Redis    │
└──────┬──────┘    └──────┬──────┘    └──────┬──────┘
       │                  │                  │
       │ GET /posts/1     │                  │
       ├─────────────────►│                  │
       │                  │ GET post:1       │
       │                  ├─────────────────►│
       │                  │                  │
       │                  │ Cache Hit/Miss   │
       │                  │◄─────────────────┤
       │                  │                  │
       │   [If Miss]      │                  │
       │                  │ Query PostgreSQL │
       │                  │ SET post:1 TTL   │
       │                  ├─────────────────►│
       │                  │                  │
       │ Response         │                  │
       │◄─────────────────┤                  │
```

#### TTL Strategy
- **Default TTL**: 5 minutes (300 seconds)
- **Rationale**: Balance between performance and data freshness
- **Invalidation**: Immediate on updates/deletes

#### Cache Invalidation Patterns

**Write-Through Invalidation**:
```go
// On POST/PUT/DELETE operations
func (h *Handler) UpdatePost(id int, req *UpdatePostRequest) {
    // 1. Update database
    post, err := h.db.UpdatePost(id, req)
    
    // 2. Invalidate cache
    h.cache.DeletePost(id)
    
    // 3. Update search index
    h.search.IndexPost(post)
}
```

**Benefits**:
- **Consistency**: Ensures cache doesn't serve stale data
- **Simplicity**: Clear invalidation strategy
- **Performance**: Fast cache operations

## Search Implementation

### Elasticsearch Index Design

#### Index Mapping
```json
{
  "mappings": {
    "properties": {
      "id": {"type": "integer"},
      "title": {
        "type": "text",
        "analyzer": "standard"
      },
      "content": {
        "type": "text",
        "analyzer": "standard"
      },
      "tags": {"type": "keyword"}
    }
  }
}
```

#### Search Query Patterns

**Multi-Match Query**:
```json
{
  "query": {
    "multi_match": {
      "query": "programming tutorial",
      "fields": ["title", "content"],
      "type": "best_fields"
    }
  },
  "sort": [{"id": {"order": "desc"}}]
}
```

**Related Posts Query (Boolean)**:
```json
{
  "query": {
    "bool": {
      "should": [
        {"term": {"tags": "go"}},
        {"term": {"tags": "programming"}}
      ],
      "must_not": [
        {"term": {"id": 1}}
      ],
      "minimum_should_match": 1
    }
  },
  "size": 5
}
```

### Search Performance Optimization

#### Indexing Strategy
- **Real-time indexing**: Immediate after database operations
- **Refresh policy**: `"refresh": "true"` for immediate searchability
- **Bulk operations**: Future optimization for high-volume scenarios

#### Query Optimization
- **Field boosting**: Title matches weighted higher than content
- **Result limiting**: Default 10 results, configurable
- **Relevance scoring**: Elasticsearch default scoring with customization options

## Error Handling Strategy

### Error Classification

#### Client Errors (4xx)
```go
type ClientError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Field   string `json:"field,omitempty"`
}
```

**Categories**:
- **Validation Errors**: Invalid input data
- **Not Found Errors**: Resource doesn't exist
- **Method Errors**: Unsupported HTTP methods

#### Server Errors (5xx)
```go
type ServerError struct {
    Code      string `json:"code"`
    Message   string `json:"message"`
    RequestID string `json:"request_id"`
    Timestamp string `json:"timestamp"`
}
```

**Categories**:
- **Database Errors**: Connection or query failures
- **Cache Errors**: Redis connectivity issues
- **Search Errors**: Elasticsearch failures
- **Internal Errors**: Unexpected application errors

### Error Recovery Patterns

#### Graceful Degradation
```go
// Cache failure doesn't break the system
post, err := h.cache.GetPost(id)
if err != nil {
    log.Printf("Cache error: %v", err)
    // Fall back to database
    post, err = h.db.GetPostByID(id)
}
```

#### Circuit Breaker Pattern (Future)
- **Elasticsearch failures**: Fall back to database-only search
- **Redis failures**: Direct database access
- **Database failures**: Return cached data if available

### Logging Strategy

#### Structured Logging
```go
log.Printf("POST /posts - Created post ID: %d, Title: %s, Duration: %v", 
    post.ID, post.Title, duration)
```

#### Log Levels
- **INFO**: Normal operations, request/response logging
- **WARN**: Recoverable errors, fallback operations
- **ERROR**: Unrecoverable errors, system failures
- **DEBUG**: Detailed debugging information (development only)

## Security Considerations

### Input Validation
- **SQL Injection Prevention**: Parameterized queries with sqlx
- **XSS Prevention**: JSON encoding, no HTML rendering
- **Input Sanitization**: Length limits, character validation

### CORS Configuration
```go
c := cors.New(cors.Options{
    AllowedOrigins: []string{"*"}, // Configure for production
    AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    AllowedHeaders: []string{"*"},
})
```

### Future Security Enhancements
- **Authentication**: JWT token-based authentication
- **Authorization**: Role-based access control (RBAC)
- **Rate Limiting**: Request throttling per client
- **HTTPS**: TLS encryption for production
- **API Keys**: Service-to-service authentication
