package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"golang-ecomm/internal/models"
	"golang-ecomm/internal/repositories"
	"golang-ecomm/pkg/search"

	"github.com/elastic/go-elasticsearch/v8/esapi"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SearchService struct {
	esClient    *search.ElasticsearchClient
	productRepo repositories.ProductRepository
	indexName   string
}

func NewSearchService(esClient *search.ElasticsearchClient, productRepo repositories.ProductRepository) *SearchService {
	return &SearchService{
		esClient:    esClient,
		productRepo: productRepo,
		indexName:   "products",
	}
}

// InitializeIndex creates the Elasticsearch index with proper mappings
func (s *SearchService) InitializeIndex(ctx context.Context) error {
	if s.esClient == nil {
		return fmt.Errorf("Elasticsearch client not available")
	}

	mapping := `{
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
				"description": {
					"type": "text",
					"analyzer": "standard"
				},
				"price": {"type": "float"},
				"category": {
					"type": "keyword",
					"fields": {
						"text": {"type": "text"}
					}
				},
				"brand": {
					"type": "keyword",
					"fields": {
						"text": {"type": "text"}
					}
				},
				"sku": {"type": "keyword"},
				"stock": {"type": "integer"},
				"images": {"type": "keyword"},
				"tags": {"type": "keyword"},
				"is_active": {"type": "boolean"},
				"rating": {"type": "float"},
				"review_count": {"type": "integer"},
				"popularity": {"type": "float"},
				"created_at": {"type": "date"},
				"updated_at": {"type": "date"},
				"search_keywords": {"type": "text"},
				"suggest": {
					"type": "completion",
					"analyzer": "simple",
					"preserve_separators": true,
					"preserve_position_increments": true,
					"max_input_length": 50
				}
			}
		},
		"settings": {
			"number_of_shards": 1,
			"number_of_replicas": 0,
			"analysis": {
				"analyzer": {
					"custom_search_analyzer": {
						"type": "custom",
						"tokenizer": "standard",
						"filter": ["lowercase", "stop", "synonym"]
					}
				},
				"filter": {
					"synonym": {
						"type": "synonym",
						"synonyms": [
							"phone,mobile,smartphone",
							"laptop,computer,pc",
							"tv,television"
						]
					}
				}
			}
		}
	}`

	req := esapi.IndicesCreateRequest{
		Index: s.indexName,
		Body:  strings.NewReader(mapping),
	}

	res, err := req.Do(ctx, s.esClient.GetClient())
	if err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 400 { // 400 means index already exists
		return fmt.Errorf("failed to create index: %s", res.Status())
	}

	return nil
}

// IndexProduct indexes a single product to Elasticsearch
func (s *SearchService) IndexProduct(ctx context.Context, product *models.Product) error {
	if s.esClient == nil {
		return nil // Skip if ES not available
	}

	doc := s.convertToSearchDocument(product)
	
	data, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("failed to marshal product: %w", err)
	}

	req := esapi.IndexRequest{
		Index:      s.indexName,
		DocumentID: product.ID.Hex(),
		Body:       bytes.NewReader(data),
		Refresh:    "false",
	}

	res, err := req.Do(ctx, s.esClient.GetClient())
	if err != nil {
		return fmt.Errorf("failed to index product: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("failed to index product: %s", res.Status())
	}

	return nil
}

// DeleteProduct removes a product from Elasticsearch index
func (s *SearchService) DeleteProduct(ctx context.Context, productID primitive.ObjectID) error {
	if s.esClient == nil {
		return nil // Skip if ES not available
	}

	req := esapi.DeleteRequest{
		Index:      s.indexName,
		DocumentID: productID.Hex(),
		Refresh:    "false",
	}

	res, err := req.Do(ctx, s.esClient.GetClient())
	if err != nil {
		return fmt.Errorf("failed to delete product from index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 404 { // 404 is OK, means already deleted
		return fmt.Errorf("failed to delete product from index: %s", res.Status())
	}

	return nil
}

// SearchProducts performs advanced product search
func (s *SearchService) SearchProducts(ctx context.Context, req *models.SearchRequest) (*models.SearchResponse, error) {
	if s.esClient == nil {
		// Fallback to MongoDB search if Elasticsearch is not available
		return s.fallbackSearch(ctx, req)
	}

	startTime := time.Now()

	// Build Elasticsearch query
	query := s.buildSearchQuery(req)
	
	data, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query: %w", err)
	}

	// Set defaults
	page := 1
	if req.Page > 0 {
		page = req.Page
	}
	
	limit := 20
	if req.Limit > 0 && req.Limit <= 100 {
		limit = req.Limit
	}
	
	from := (page - 1) * limit

	esReq := esapi.SearchRequest{
		Index: []string{s.indexName},
		Body:  bytes.NewReader(data),
		From:  &from,
		Size:  &limit,
	}

	res, err := esReq.Do(ctx, s.esClient.GetClient())
	if err != nil {
		return nil, fmt.Errorf("failed to search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("search failed: %s", res.Status())
	}

	// Parse response
	var esResponse struct {
		Took int64 `json:"took"`
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				ID         string                 `json:"_id"`
				Score      float64                `json:"_score"`
				Source     models.ProductDocument `json:"_source"`
				Highlight  map[string][]string    `json:"highlight,omitempty"`
			} `json:"hits"`
		} `json:"hits"`
		Aggregations map[string]interface{} `json:"aggregations,omitempty"`
	}

	if err := json.NewDecoder(res.Body).Decode(&esResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Convert results
	products := make([]models.ProductSearchResult, len(esResponse.Hits.Hits))
	for i, hit := range esResponse.Hits.Hits {
		products[i] = s.convertToSearchResult(hit.Source, hit.Score, hit.Highlight)
	}

	// Build facets from aggregations
	facets := s.parseFacets(esResponse.Aggregations)

	totalPages := int(math.Ceil(float64(esResponse.Hits.Total.Value) / float64(limit)))
	hasNext := page < totalPages
	hasPrev := page > 1

	timeTaken := time.Since(startTime).Milliseconds()

	return &models.SearchResponse{
		Products:   products,
		Total:      esResponse.Hits.Total.Value,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
		HasNext:    hasNext,
		HasPrev:    hasPrev,
		TimeTaken:  timeTaken,
		Facets:     facets,
	}, nil
}

// GetAutocomplete provides search suggestions
func (s *SearchService) GetAutocomplete(ctx context.Context, req *models.AutocompleteRequest) (*models.AutocompleteResponse, error) {
	if s.esClient == nil {
		return &models.AutocompleteResponse{Suggestions: []models.AutocompleteSuggestion{}}, nil
	}

	startTime := time.Now()
	
	limit := 10
	if req.Limit > 0 && req.Limit <= 20 {
		limit = req.Limit
	}

	query := map[string]interface{}{
		"suggest": map[string]interface{}{
			"product_suggest": map[string]interface{}{
				"prefix": req.Query,
				"completion": map[string]interface{}{
					"field": "suggest",
					"size":  limit,
				},
			},
		},
	}

	data, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal autocomplete query: %w", err)
	}

	esReq := esapi.SearchRequest{
		Index: []string{s.indexName},
		Body:  bytes.NewReader(data),
	}

	res, err := esReq.Do(ctx, s.esClient.GetClient())
	if err != nil {
		return nil, fmt.Errorf("failed to get autocomplete: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("autocomplete failed: %s", res.Status())
	}

	var esResponse struct {
		Suggest map[string][]struct {
			Options []struct {
				Text  string  `json:"text"`
				Score float64 `json:"_score"`
			} `json:"options"`
		} `json:"suggest"`
	}

	if err := json.NewDecoder(res.Body).Decode(&esResponse); err != nil {
		return nil, fmt.Errorf("failed to parse autocomplete response: %w", err)
	}

	suggestions := []models.AutocompleteSuggestion{}
	if productSuggest, exists := esResponse.Suggest["product_suggest"]; exists && len(productSuggest) > 0 {
		for _, option := range productSuggest[0].Options {
			suggestions = append(suggestions, models.AutocompleteSuggestion{
				Text:  option.Text,
				Score: option.Score,
			})
		}
	}

	timeTaken := time.Since(startTime).Milliseconds()

	return &models.AutocompleteResponse{
		Suggestions: suggestions,
		TimeTaken:   timeTaken,
	}, nil
}

// BulkIndexProducts indexes multiple products at once
func (s *SearchService) BulkIndexProducts(ctx context.Context, products []models.Product) error {
	if s.esClient == nil {
		return nil // Skip if ES not available
	}

	if len(products) == 0 {
		return nil
	}

	var buf bytes.Buffer
	for _, product := range products {
		meta := map[string]interface{}{
			"index": map[string]interface{}{
				"_index": s.indexName,
				"_id":    product.ID.Hex(),
			},
		}
		
		metaData, _ := json.Marshal(meta)
		buf.Write(metaData)
		buf.WriteByte('\n')
		
		doc := s.convertToSearchDocument(&product)
		docData, _ := json.Marshal(doc)
		buf.Write(docData)
		buf.WriteByte('\n')
	}

	req := esapi.BulkRequest{
		Body:    &buf,
		Refresh: "false",
	}

	res, err := req.Do(ctx, s.esClient.GetClient())
	if err != nil {
		return fmt.Errorf("failed to bulk index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("bulk index failed: %s", res.Status())
	}

	return nil
}

// Helper functions

func (s *SearchService) convertToSearchDocument(product *models.Product) models.ProductDocument {
	// Generate search keywords
	keywords := []string{
		strings.ToLower(product.Name),
		strings.ToLower(product.Description),
		strings.ToLower(product.Category),
		strings.ToLower(product.Brand),
		product.SKU,
	}
	
	// Add tags to keywords
	for _, tag := range product.Tags {
		keywords = append(keywords, strings.ToLower(tag))
	}

	// Generate suggestions for autocomplete
	suggests := []string{
		product.Name,
		product.Category,
		product.Brand,
	}
	suggests = append(suggests, product.Tags...)

	return models.ProductDocument{
		ID:             product.ID.Hex(),
		Name:           product.Name,
		Description:    product.Description,
		Price:          product.Price,
		Category:       product.Category,
		Brand:          product.Brand,
		SKU:            product.SKU,
		Stock:          product.Stock,
		Images:         product.Images,
		Tags:           product.Tags,
		IsActive:       product.IsActive,
		Rating:         0, // TODO: Calculate from reviews
		ReviewCount:    0, // TODO: Calculate from reviews
		Popularity:     0, // TODO: Calculate popularity score
		CreatedAt:      product.CreatedAt,
		UpdatedAt:      product.UpdatedAt,
		SearchKeywords: keywords,
		Suggest:        suggests,
	}
}

func (s *SearchService) convertToSearchResult(doc models.ProductDocument, score float64, highlights map[string][]string) models.ProductSearchResult {
	id, _ := primitive.ObjectIDFromHex(doc.ID)
	
	return models.ProductSearchResult{
		ID:          id,
		Name:        doc.Name,
		Description: doc.Description,
		Price:       doc.Price,
		Category:    doc.Category,
		Brand:       doc.Brand,
		SKU:         doc.SKU,
		Stock:       doc.Stock,
		Images:      doc.Images,
		Tags:        doc.Tags,
		IsActive:    doc.IsActive,
		Rating:      doc.Rating,
		ReviewCount: doc.ReviewCount,
		Popularity:  doc.Popularity,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
		Score:       score,
		Highlights:  highlights,
	}
}

func (s *SearchService) buildSearchQuery(req *models.SearchRequest) map[string]interface{} {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must":   []interface{}{},
				"filter": []interface{}{},
			},
		},
		"highlight": map[string]interface{}{
			"fields": map[string]interface{}{
				"name":        map[string]interface{}{},
				"description": map[string]interface{}{},
			},
		},
		"aggs": s.buildAggregations(),
	}

	boolQuery := query["query"].(map[string]interface{})["bool"].(map[string]interface{})

	// Text search
	if req.Query != "" {
		boolQuery["must"] = append(boolQuery["must"].([]interface{}), map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  req.Query,
				"fields": []string{"name^3", "description^2", "category", "brand", "tags", "search_keywords"},
				"type":   "best_fields",
				"fuzziness": "AUTO",
			},
		})
	} else {
		boolQuery["must"] = append(boolQuery["must"].([]interface{}), map[string]interface{}{
			"match_all": map[string]interface{}{},
		})
	}

	// Active products only
	boolQuery["filter"] = append(boolQuery["filter"].([]interface{}), map[string]interface{}{
		"term": map[string]interface{}{"is_active": true},
	})

	// Category filter
	if len(req.Categories) > 0 {
		boolQuery["filter"] = append(boolQuery["filter"].([]interface{}), map[string]interface{}{
			"terms": map[string]interface{}{"category": req.Categories},
		})
	}

	// Brand filter
	if len(req.Brands) > 0 {
		boolQuery["filter"] = append(boolQuery["filter"].([]interface{}), map[string]interface{}{
			"terms": map[string]interface{}{"brand": req.Brands},
		})
	}

	// Price range filter
	if req.MinPrice != nil || req.MaxPrice != nil {
		priceRange := map[string]interface{}{}
		if req.MinPrice != nil {
			priceRange["gte"] = *req.MinPrice
		}
		if req.MaxPrice != nil {
			priceRange["lte"] = *req.MaxPrice
		}
		boolQuery["filter"] = append(boolQuery["filter"].([]interface{}), map[string]interface{}{
			"range": map[string]interface{}{"price": priceRange},
		})
	}

	// Rating filter
	if req.MinRating != nil {
		boolQuery["filter"] = append(boolQuery["filter"].([]interface{}), map[string]interface{}{
			"range": map[string]interface{}{"rating": map[string]interface{}{"gte": *req.MinRating}},
		})
	}

	// Stock filter
	if req.InStock != nil && *req.InStock {
		boolQuery["filter"] = append(boolQuery["filter"].([]interface{}), map[string]interface{}{
			"range": map[string]interface{}{"stock": map[string]interface{}{"gt": 0}},
		})
	}

	// Sorting
	if req.SortBy != "" {
		var sortField string
		var sortOrder string = "desc"
		
		if req.SortOrder == "asc" {
			sortOrder = "asc"
		}

		switch req.SortBy {
		case "price":
			sortField = "price"
		case "name":
			sortField = "name.keyword"
		case "created_at":
			sortField = "created_at"
		case "rating":
			sortField = "rating"
		case "popularity":
			sortField = "popularity"
		default:
			// Relevance sorting (default)
			query["sort"] = []interface{}{
				map[string]interface{}{"_score": map[string]interface{}{"order": "desc"}},
			}
			return query
		}

		query["sort"] = []interface{}{
			map[string]interface{}{sortField: map[string]interface{}{"order": sortOrder}},
		}
	}

	return query
}

func (s *SearchService) buildAggregations() map[string]interface{} {
	return map[string]interface{}{
		"categories": map[string]interface{}{
			"terms": map[string]interface{}{
				"field": "category",
				"size":  20,
			},
		},
		"brands": map[string]interface{}{
			"terms": map[string]interface{}{
				"field": "brand",
				"size":  20,
			},
		},
		"price_ranges": map[string]interface{}{
			"range": map[string]interface{}{
				"field": "price",
				"ranges": []interface{}{
					map[string]interface{}{"to": 50, "key": "Under $50"},
					map[string]interface{}{"from": 50, "to": 100, "key": "$50 - $100"},
					map[string]interface{}{"from": 100, "to": 500, "key": "$100 - $500"},
					map[string]interface{}{"from": 500, "to": 1000, "key": "$500 - $1000"},
					map[string]interface{}{"from": 1000, "key": "Over $1000"},
				},
			},
		},
		"avg_price": map[string]interface{}{
			"avg": map[string]interface{}{"field": "price"},
		},
	}
}

func (s *SearchService) parseFacets(aggs map[string]interface{}) models.SearchFacets {
	facets := models.SearchFacets{}

	// Categories
	if categoriesAgg, exists := aggs["categories"].(map[string]interface{}); exists {
		if buckets, exists := categoriesAgg["buckets"].([]interface{}); exists {
			for _, bucket := range buckets {
				if b, ok := bucket.(map[string]interface{}); ok {
					facets.Categories = append(facets.Categories, models.FacetItem{
						Value: b["key"].(string),
						Count: int64(b["doc_count"].(float64)),
					})
				}
			}
		}
	}

	// Brands
	if brandsAgg, exists := aggs["brands"].(map[string]interface{}); exists {
		if buckets, exists := brandsAgg["buckets"].([]interface{}); exists {
			for _, bucket := range buckets {
				if b, ok := bucket.(map[string]interface{}); ok {
					facets.Brands = append(facets.Brands, models.FacetItem{
						Value: b["key"].(string),
						Count: int64(b["doc_count"].(float64)),
					})
				}
			}
		}
	}

	// Price ranges
	if priceRangesAgg, exists := aggs["price_ranges"].(map[string]interface{}); exists {
		if buckets, exists := priceRangesAgg["buckets"].([]interface{}); exists {
			for _, bucket := range buckets {
				if b, ok := bucket.(map[string]interface{}); ok {
					priceRange := models.PriceRangeFacet{
						Range: b["key"].(string),
						Count: int64(b["doc_count"].(float64)),
					}
					if from, exists := b["from"]; exists {
						priceRange.Min = from.(float64)
					}
					if to, exists := b["to"]; exists {
						priceRange.Max = to.(float64)
					}
					facets.PriceRanges = append(facets.PriceRanges, priceRange)
				}
			}
		}
	}

	return facets
}

// fallbackSearch provides basic search functionality when Elasticsearch is not available
func (s *SearchService) fallbackSearch(ctx context.Context, req *models.SearchRequest) (*models.SearchResponse, error) {
	// This would implement a basic MongoDB text search as fallback
	// For now, return empty results
	return &models.SearchResponse{
		Products:   []models.ProductSearchResult{},
		Total:      0,
		Page:       1,
		Limit:      20,
		TotalPages: 0,
		HasNext:    false,
		HasPrev:    false,
		TimeTaken:  0,
		Facets:     models.SearchFacets{},
	}, nil
}