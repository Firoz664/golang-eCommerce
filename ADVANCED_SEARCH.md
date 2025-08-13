# Advanced Search with Elasticsearch Integration

## Overview

This implementation provides comprehensive search functionality with Elasticsearch integration for the ecommerce backend. The system supports advanced search features including full-text search, filtering, sorting, autocomplete, and search analytics.

## Features

### 🔍 **Core Search Features**
- **Full-text Search** - Multi-field search across product name, description, category, brand, tags
- **Fuzzy Matching** - Handles typos and similar terms automatically
- **Relevance Scoring** - Smart ranking based on search query relevance
- **Advanced Filters** - Price range, category, brand, rating, stock availability
- **Flexible Sorting** - By relevance, price, name, date, rating, popularity
- **Pagination** - Efficient result pagination with configurable page sizes

### 📝 **Autocomplete & Suggestions**
- **Real-time Autocomplete** - Fast as-you-type suggestions
- **Smart Suggestions** - Product names, categories, brands
- **Configurable Limits** - Customizable suggestion counts
- **Performance Optimized** - Sub-millisecond response times

### 📊 **Search Analytics**
- **Search Tracking** - Query logging and user behavior tracking
- **Trending Searches** - Popular search terms by time period
- **Click-through Tracking** - Search result interaction analytics
- **Performance Metrics** - Search response time monitoring

### 🎯 **Advanced Features**
- **Faceted Search** - Dynamic filter options based on results
- **Search Highlighting** - Matched terms highlighting in results
- **Synonym Support** - Configurable synonym matching
- **Graceful Degradation** - Fallback to MongoDB search when ES unavailable

## Architecture

### System Components

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Frontend      │    │   Backend API   │    │  Elasticsearch  │
│                 │───▶│                 │───▶│                 │
│ Search UI       │    │ Search Handlers │    │ Product Index   │
│ Autocomplete    │    │ Search Service  │    │ Mappings        │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                                │
                                ▼
                       ┌─────────────────┐
                       │    MongoDB      │
                       │                 │
                       │ Product Data    │
                       │ Fallback Search │
                       └─────────────────┘
```

### Key Components

1. **ElasticsearchClient** (`pkg/search/elasticsearch.go`)
   - Connection management and health monitoring
   - Configuration and authentication handling
   - Graceful error handling and fallbacks

2. **SearchService** (`internal/services/search_service.go`)
   - Core search functionality and query building
   - Product indexing and document management
   - Autocomplete and suggestions handling

3. **SearchHandler** (`internal/handlers/search_handler.go`)
   - REST API endpoints for search operations
   - Request validation and response formatting
   - Analytics and tracking endpoints

## API Endpoints

### Public Search Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/v1/search/products` | Advanced product search |
| `GET` | `/api/v1/search/autocomplete` | Search autocomplete suggestions |
| `GET` | `/api/v1/search/filters` | Available search filter options |
| `GET` | `/api/v1/search/trending` | Trending search queries |

### Protected Endpoints (Require Authentication)

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/v1/search/track` | Track search analytics |

### Admin Endpoints (Admin Only)

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/v1/admin/search/index/init` | Initialize search index |

## Usage Examples

### Basic Product Search
```bash
curl "http://localhost:8090/api/v1/search/products?q=laptop&limit=10"
```

### Advanced Search with Filters
```bash
curl "http://localhost:8090/api/v1/search/products?q=smartphone&categories=Electronics&minPrice=200&maxPrice=800&sortBy=price&sortOrder=asc"
```

### Autocomplete
```bash
curl "http://localhost:8090/api/v1/search/autocomplete?q=lap&limit=5"
```

### Search with Pagination
```bash
curl "http://localhost:8090/api/v1/search/products?q=electronics&page=2&limit=20"
```

## Search Query Parameters

### Product Search Parameters

| Parameter | Type | Description | Example |
|-----------|------|-------------|---------|
| `q` | string | Search query | `laptop` |
| `categories` | string[] | Filter by categories | `Electronics,Computers` |
| `brands` | string[] | Filter by brands | `Apple,Samsung` |
| `minPrice` | float | Minimum price filter | `100.00` |
| `maxPrice` | float | Maximum price filter | `1000.00` |
| `minRating` | float | Minimum rating filter | `4.0` |
| `inStock` | boolean | Only in-stock products | `true` |
| `sortBy` | string | Sort field | `price`, `name`, `rating`, `popularity` |
| `sortOrder` | string | Sort direction | `asc`, `desc` |
| `page` | integer | Page number | `1` |
| `limit` | integer | Results per page | `20` |

## Response Format

### Search Response Structure
```json
{
  "message": "Search completed successfully",
  "data": {
    "products": [
      {
        "id": "507f1f77bcf86cd799439011",
        "name": "Gaming Laptop",
        "description": "High-performance gaming laptop",
        "price": 1299.99,
        "category": "Electronics",
        "brand": "TechBrand",
        "stock": 15,
        "rating": 4.5,
        "score": 8.5,
        "highlights": {
          "name": ["Gaming <em>Laptop</em>"],
          "description": ["High-performance gaming <em>laptop</em>"]
        }
      }
    ],
    "total": 156,
    "page": 1,
    "limit": 20,
    "totalPages": 8,
    "hasNext": true,
    "hasPrev": false,
    "timeTaken": 25,
    "facets": {
      "categories": [
        {"value": "Electronics", "count": 98},
        {"value": "Computers", "count": 45}
      ],
      "brands": [
        {"value": "TechBrand", "count": 23},
        {"value": "ProBrand", "count": 18}
      ],
      "priceRanges": [
        {"range": "$500 - $1000", "min": 500, "max": 1000, "count": 67}
      ]
    }
  }
}
```

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `ELASTICSEARCH_URL` | Elasticsearch server URL | `http://localhost:9200` |
| `ELASTICSEARCH_USERNAME` | ES username (optional) | - |
| `ELASTICSEARCH_PASSWORD` | ES password (optional) | - |
| `ELASTICSEARCH_VERIFY_SSL` | Verify SSL certificates | `false` |
| `ELASTICSEARCH_TIMEOUT` | Connection timeout (seconds) | `10` |

### Example Configuration
```bash
export ELASTICSEARCH_URL=http://localhost:9200
export ELASTICSEARCH_USERNAME=elastic
export ELASTICSEARCH_PASSWORD=changeme
export ELASTICSEARCH_VERIFY_SSL=true
export ELASTICSEARCH_TIMEOUT=30
```

## Elasticsearch Index Structure

### Product Document Mapping
```json
{
  "mappings": {
    "properties": {
      "id": {"type": "keyword"},
      "name": {
        "type": "text",
        "analyzer": "standard",
        "fields": {
          "keyword": {"type": "keyword"},
          "suggest": {"type": "completion"}
        }
      },
      "description": {"type": "text"},
      "price": {"type": "float"},
      "category": {"type": "keyword"},
      "brand": {"type": "keyword"},
      "rating": {"type": "float"},
      "stock": {"type": "integer"},
      "is_active": {"type": "boolean"},
      "tags": {"type": "keyword"},
      "search_keywords": {"type": "text"},
      "suggest": {"type": "completion"},
      "created_at": {"type": "date"},
      "updated_at": {"type": "date"}
    }
  }
}
```

## Installation & Setup

### 1. Install Elasticsearch (Optional)

**Using Docker:**
```bash
docker run -d \
  --name elasticsearch \
  -p 9200:9200 \
  -p 9300:9300 \
  -e "discovery.type=single-node" \
  -e "ES_JAVA_OPTS=-Xms512m -Xmx512m" \
  elasticsearch:8.11.0
```

**Using Package Manager:**
```bash
# Ubuntu/Debian
wget -qO - https://artifacts.elastic.co/GPG-KEY-elasticsearch | sudo apt-key add -
echo "deb https://artifacts.elastic.co/packages/8.x/apt stable main" | sudo tee /etc/apt/sources.list.d/elastic-8.x.list
sudo apt update && sudo apt install elasticsearch

# Start service
sudo systemctl start elasticsearch
sudo systemctl enable elasticsearch
```

### 2. Configure Application

Update `.env` file:
```bash
ELASTICSEARCH_URL=http://localhost:9200
```

### 3. Initialize Search Index

**Option A: Via API (Recommended)**
```bash
curl -X POST "http://localhost:8090/api/v1/admin/search/index/init" \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN"
```

**Option B: Via Script**
```bash
go run scripts/index-products.go
```

## Performance & Scaling

### Optimization Tips

1. **Index Tuning**
   - Configure appropriate shard and replica counts
   - Optimize refresh intervals for bulk indexing
   - Use custom analyzers for specific use cases

2. **Query Optimization**
   - Implement query result caching
   - Use filtered queries for better performance
   - Limit result sizes and implement proper pagination

3. **Hardware Recommendations**
   - SSD storage for better I/O performance
   - Adequate RAM for index caching
   - Multiple nodes for high availability

### Monitoring

- **Response Times** - Track search query performance
- **Index Size** - Monitor disk usage and growth
- **Error Rates** - Watch for indexing and search failures
- **Resource Usage** - CPU, memory, and disk utilization

## Troubleshooting

### Common Issues

**1. Elasticsearch Connection Failed**
```
WARN Elasticsearch connection failed, search features will be limited
```
- **Solution**: Ensure Elasticsearch is running and accessible
- **Alternative**: System gracefully falls back to MongoDB search

**2. Index Not Found**
```
failed to search: index_not_found_exception
```
- **Solution**: Initialize the search index using admin endpoint

**3. Search Results Empty**
```
{"total": 0, "products": []}
```
- **Check**: Verify products exist and are indexed
- **Run**: Bulk indexing script to populate search index

**4. Slow Search Performance**
```
High timeTaken values in responses
```
- **Solutions**: 
  - Optimize Elasticsearch configuration
  - Review query complexity
  - Check system resources

### Debug Commands

```bash
# Check Elasticsearch health
curl http://localhost:9200/_cluster/health

# View index information
curl http://localhost:9200/products/_stats

# Search index directly
curl "http://localhost:9200/products/_search?q=laptop&pretty"

# Check index mappings
curl http://localhost:9200/products/_mapping?pretty
```

## Future Enhancements

### Planned Features

1. **Machine Learning Integration**
   - Personalized search results
   - Recommendation engine integration
   - Search result ranking optimization

2. **Advanced Analytics**
   - Search conversion tracking
   - A/B testing for search algorithms
   - User behavior analysis

3. **Enhanced Autocomplete**
   - Category-based suggestions
   - Historical search integration
   - Typo correction and spell checking

4. **Search API Improvements**
   - GraphQL support
   - Real-time search updates
   - Advanced filtering UI components

## Testing

### Test Scripts

1. **Basic Functionality Test**
   ```bash
   ./test-search-system.sh
   ```

2. **Fallback Mode Test**
   ```bash
   ./test-search-fallback.sh
   ```

3. **Bulk Indexing Test**
   ```bash
   go run scripts/index-products.go
   ```

### Test Coverage

- ✅ **Connection Handling** - ES available/unavailable scenarios
- ✅ **Index Management** - Create, update, delete operations  
- ✅ **Search Queries** - Various search patterns and filters
- ✅ **Autocomplete** - Suggestion generation and ranking
- ✅ **Error Handling** - Graceful degradation and error responses
- ✅ **Performance** - Response time and throughput testing

## Contributing

### Code Structure

```
pkg/search/
├── elasticsearch.go      # ES client and connection
internal/
├── models/search.go      # Search request/response models
├── services/search_service.go  # Core search logic
├── handlers/search_handler.go  # HTTP endpoints
scripts/
├── index-products.go     # Bulk indexing utility
tests/
├── test-search-system.sh # Integration tests
```

### Development Guidelines

1. **Error Handling** - Always provide fallback functionality
2. **Performance** - Optimize for sub-second response times
3. **Testing** - Include both unit and integration tests
4. **Documentation** - Update API docs for any changes
5. **Backwards Compatibility** - Maintain existing API contracts

## License

This implementation is part of the golang-ecomm project and follows the same licensing terms.