# Blog System Architecture Overview

## Table of Contents

- [System Architecture](#system-architecture)
- [Component Overview](#component-overview)
- [Data Flow](#data-flow)
- [Integration Patterns](#integration-patterns)
- [Deployment Architecture](#deployment-architecture)
- [Technology Stack](#technology-stack)

## System Architecture

The blog system follows a microservices-inspired architecture with clear separation of concerns across multiple specialized services. The system is designed for high performance, scalability, and maintainability.

### High-Level Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                          Client Layer                           │
│                     (HTTP/REST Clients)                        │
└─────────────────────────┬───────────────────────────────────────┘
                          │
┌─────────────────────────▼───────────────────────────────────────┐
│                      Load Balancer                             │
│                     (Future: Nginx)                            │
└─────────────────────────┬───────────────────────────────────────┘
                          │
┌─────────────────────────▼───────────────────────────────────────┐
│                   Go API Server                                │
│                   (Port 8080)                                  │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐              │
│  │   Router    │ │  Handlers   │ │ Middleware  │              │
│  │             │ │             │ │             │              │
│  └─────────────┘ └─────────────┘ └─────────────┘              │
└─────┬─────────────────┬─────────────────┬───────────────────────┘
      │                 │                 │
      │                 │                 │
┌─────▼─────┐    ┌─────▼─────┐    ┌─────▼─────┐
│PostgreSQL │    │   Redis   │    │Elasticsearch│
│(Port 5433)│    │(Port 6380)│    │(Port 9200) │
│           │    │           │    │            │
│Primary DB │    │   Cache   │    │   Search   │
│ACID       │    │Key-Value  │    │Full-Text   │
│GIN Index  │    │TTL: 5min  │    │Bool Query  │
└───────────┘    └───────────┘    └────────────┘
```

## Component Overview

### 1. Go API Server

**Purpose**: Central application server handling all business logic and API endpoints.

**Key Responsibilities**:

- HTTP request routing and handling
- Business logic execution
- Data validation and transformation
- Authentication and authorization (future)
- Error handling and logging
- Service orchestration

**Technologies**: Go 1.23, Gorilla Mux, CORS middleware

### 2. PostgreSQL Database

**Purpose**: Primary data store ensuring ACID compliance and data integrity.

**Key Features**:

- ACID transactions for data consistency
- GIN indexes for optimized array operations
- Foreign key constraints
- Automatic timestamp management
- Connection pooling

**Schema Design**:

- `posts` table with GIN index on tags array
- `activity_logs` table for audit trail
- Optimized for read and write operations

### 3. Redis Cache

**Purpose**: High-performance caching layer implementing Cache-Aside pattern.

**Key Features**:

- In-memory key-value storage
- 5-minute TTL for cached posts
- Automatic cache invalidation
- Connection pooling
- Persistence with AOF

**Cache Strategy**:

- Cache-Aside pattern for read operations
- Write-through invalidation for updates
- Key format: `post:{id}`

### 4. Elasticsearch

**Purpose**: Full-text search engine with advanced querying capabilities.

**Key Features**:

- Real-time indexing
- Multi-field search across title and content
- Boolean queries for related posts
- Automatic index creation
- Relevance scoring

**Index Structure**:

- `posts` index with optimized mappings
- Text analysis for search optimization
- Tag-based relationship queries

## Data Flow

### 1. Post Creation Flow

```
Client → API Server → PostgreSQL (Transaction) → Activity Log → Elasticsearch (Index) → Response
```

1. Client sends POST request with post data
2. API validates request payload
3. Database transaction begins
4. Post inserted into `posts` table
5. Activity log entry created
6. Transaction committed
7. Post indexed in Elasticsearch
8. Success response returned

### 2. Post Retrieval Flow (Cache-Aside)

```
Client → API Server → Redis (Check) → [Hit: Return] or [Miss: PostgreSQL → Cache → Return]
```

1. Client requests post by ID
2. API checks Redis cache first
3. **Cache Hit**: Return cached data immediately
4. **Cache Miss**: Query PostgreSQL, cache result with TTL, return data

### 3. Post Update Flow (Cache Invalidation)

```
Client → API Server → PostgreSQL (Update) → Redis (Delete) → Elasticsearch (Reindex) → Response
```

1. Client sends PUT request with updates
2. API validates and updates PostgreSQL
3. Cache invalidated (key deleted from Redis)
4. Post reindexed in Elasticsearch
5. Updated post returned

### 4. Search Flow

```
Client → API Server → Elasticsearch (Query) → Results Processing → Response
```

1. Client sends search query
2. API constructs Elasticsearch query
3. Multi-match query executed
4. Results processed and formatted
5. Search results returned

## Integration Patterns

### 1. Cache-Aside Pattern

**Implementation**: Redis caching with manual cache management

**Benefits**:

- Improved read performance
- Reduced database load
- Fault tolerance (cache failures don't break system)

**Trade-offs**:

- Cache consistency complexity
- Additional infrastructure overhead

### 2. Database Transactions

**Implementation**: PostgreSQL ACID transactions for data integrity

**Use Cases**:

- Post creation with activity logging
- Ensuring atomicity across related operations

**Benefits**:

- Data consistency guarantees
- Rollback capabilities
- Concurrent access safety

### 3. Event-Driven Indexing

**Implementation**: Synchronous Elasticsearch indexing after database operations

**Benefits**:

- Real-time search capabilities
- Data synchronization
- Search performance optimization

**Considerations**:

- Eventual consistency between database and search index
- Error handling for indexing failures

## Deployment Architecture

### Docker Container Strategy

```
┌─────────────────────────────────────────────────────────────┐
│                    Docker Host                              │
│                                                             │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐          │
│  │   blog_api  │ │blog_postgres│ │ blog_redis  │          │
│  │             │ │             │ │             │          │
│  │   Go App    │ │ PostgreSQL  │ │   Redis     │          │
│  │ Port: 8080  │ │ Port: 5433  │ │ Port: 6380  │          │
│  └─────────────┘ └─────────────┘ └─────────────┘          │
│                                                             │
│  ┌─────────────┐                                          │
│  │blog_elastic │                                          │
│  │             │                                          │
│  │Elasticsearch│                                          │
│  │ Port: 9200  │                                          │
│  └─────────────┘                                          │
│                                                             │
│  Docker Volumes:                                           │
│  • postgres_data (Database persistence)                    │
│  • redis_data (Cache persistence)                          │
│  • elasticsearch_data (Index persistence)                  │
└─────────────────────────────────────────────────────────────┘
```

### Container Dependencies

- **API Container**: Depends on all data services being healthy
- **Health Checks**: Implemented for all services
- **Service Discovery**: Docker internal networking
- **Data Persistence**: Named volumes for stateful services

### Network Architecture

- **Internal Network**: Docker bridge network for service communication
- **External Access**: Only API server exposed to host
- **Security**: Services isolated within Docker network
- **Port Mapping**: Non-conflicting host ports (5433, 6380, 9200, 8080)

## Technology Stack

### Backend Services

- **API Server**: Go 1.23 with Gorilla Mux
- **Database**: PostgreSQL 15 Alpine
- **Cache**: Redis 7 Alpine
- **Search**: Elasticsearch 8.11.0

### Development & Operations

- **Containerization**: Docker & Docker Compose
- **Build System**: Multi-stage Docker builds
- **Configuration**: Environment variables
- **Logging**: Structured logging with standard Go log package

### Key Libraries

- **Database**: sqlx, lib/pq (PostgreSQL driver)
- **Cache**: go-redis/v9
- **Search**: elastic/go-elasticsearch/v8
- **HTTP**: gorilla/mux, rs/cors
- **JSON**: Standard Go encoding/json

## Performance Characteristics

### Expected Performance

- **API Response Time**: < 100ms for cached reads
- **Database Queries**: < 50ms for indexed operations
- **Cache Operations**: < 5ms for Redis operations
- **Search Queries**: < 200ms for full-text search

### Scalability Considerations

- **Horizontal Scaling**: API servers can be load-balanced
- **Database Scaling**: Read replicas for read-heavy workloads
- **Cache Scaling**: Redis clustering for high availability
- **Search Scaling**: Elasticsearch cluster for large datasets

### Resource Requirements

- **API Server**: 512MB RAM, 1 CPU core
- **PostgreSQL**: 1GB RAM, 1 CPU core
- **Redis**: 256MB RAM, 0.5 CPU core
- **Elasticsearch**: 1GB RAM, 1 CPU core
