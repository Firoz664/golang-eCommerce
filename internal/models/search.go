package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// SearchRequest represents a search query request
type SearchRequest struct {
	Query         string             `json:"query" form:"q"`
	Categories    []string           `json:"categories" form:"categories"`
	Brands        []string           `json:"brands" form:"brands"`
	MinPrice      *float64           `json:"minPrice" form:"minPrice" validate:"omitempty,gte=0"`
	MaxPrice      *float64           `json:"maxPrice" form:"maxPrice" validate:"omitempty,gte=0"`
	MinRating     *float64           `json:"minRating" form:"minRating" validate:"omitempty,gte=0,lte=5"`
	InStock       *bool              `json:"inStock" form:"inStock"`
	SortBy        string             `json:"sortBy" form:"sortBy" validate:"omitempty,oneof=relevance price name created_at rating popularity"`
	SortOrder     string             `json:"sortOrder" form:"sortOrder" validate:"omitempty,oneof=asc desc"`
	Page          int                `json:"page" form:"page" validate:"omitempty,min=1"`
	Limit         int                `json:"limit" form:"limit" validate:"omitempty,min=1,max=100"`
	Filters       map[string]interface{} `json:"filters"`
}

// ProductDocument represents a product document for Elasticsearch indexing
type ProductDocument struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Category    string    `json:"category"`
	Brand       string    `json:"brand"`
	SKU         string    `json:"sku"`
	Stock       int       `json:"stock"`
	Images      []string  `json:"images"`
	Tags        []string  `json:"tags"`
	IsActive    bool      `json:"is_active"`
	Rating      float64   `json:"rating"`
	ReviewCount int       `json:"review_count"`
	Popularity  float64   `json:"popularity"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	
	// Search-specific fields
	SearchKeywords []string `json:"search_keywords"`
	Suggest        []string `json:"suggest"`
}

// SearchResponse represents search results
type SearchResponse struct {
	Products    []ProductSearchResult `json:"products"`
	Total       int64                 `json:"total"`
	Page        int                   `json:"page"`
	Limit       int                   `json:"limit"`
	TotalPages  int                   `json:"totalPages"`
	HasNext     bool                  `json:"hasNext"`
	HasPrev     bool                  `json:"hasPrev"`
	TimeTaken   int64                 `json:"timeTaken"` // in milliseconds
	Suggestions []string              `json:"suggestions,omitempty"`
	Facets      SearchFacets          `json:"facets"`
}

// ProductSearchResult represents a product in search results
type ProductSearchResult struct {
	ID          primitive.ObjectID `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Price       float64            `json:"price"`
	Category    string             `json:"category"`
	Brand       string             `json:"brand"`
	SKU         string             `json:"sku"`
	Stock       int                `json:"stock"`
	Images      []string           `json:"images"`
	Tags        []string           `json:"tags"`
	IsActive    bool               `json:"isActive"`
	Rating      float64            `json:"rating"`
	ReviewCount int                `json:"reviewCount"`
	Popularity  float64            `json:"popularity"`
	CreatedAt   time.Time          `json:"createdAt"`
	UpdatedAt   time.Time          `json:"updatedAt"`
	Score       float64            `json:"score"` // Search relevance score
	Highlights  map[string][]string `json:"highlights,omitempty"`
}

// SearchFacets represents search facets/aggregations
type SearchFacets struct {
	Categories []FacetItem `json:"categories"`
	Brands     []FacetItem `json:"brands"`
	PriceRanges []PriceRangeFacet `json:"priceRanges"`
	Ratings    []FacetItem `json:"ratings"`
	Availability []FacetItem `json:"availability"`
}

// FacetItem represents a facet item with count
type FacetItem struct {
	Value string `json:"value"`
	Count int64  `json:"count"`
}

// PriceRangeFacet represents price range facet
type PriceRangeFacet struct {
	Range string `json:"range"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Count int64   `json:"count"`
}

// AutocompleteRequest represents autocomplete request
type AutocompleteRequest struct {
	Query string `json:"query" form:"q" validate:"required,min=1"`
	Limit int    `json:"limit" form:"limit" validate:"omitempty,min=1,max=20"`
}

// AutocompleteResponse represents autocomplete response
type AutocompleteResponse struct {
	Suggestions []AutocompleteSuggestion `json:"suggestions"`
	TimeTaken   int64                    `json:"timeTaken"`
}

// AutocompleteSuggestion represents a single autocomplete suggestion
type AutocompleteSuggestion struct {
	Text     string  `json:"text"`
	Category string  `json:"category,omitempty"`
	Count    int64   `json:"count,omitempty"`
	Score    float64 `json:"score"`
}

// SearchAnalyticsRequest represents search analytics tracking
type SearchAnalyticsRequest struct {
	Query     string    `json:"query"`
	UserID    string    `json:"userId,omitempty"`
	SessionID string    `json:"sessionId,omitempty"`
	Results   int64     `json:"results"`
	ClickedID string    `json:"clickedId,omitempty"`
	Position  int       `json:"position,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// TrendingSearches represents trending/popular searches
type TrendingSearches struct {
	Searches  []TrendingSearchItem `json:"searches"`
	Period    string              `json:"period"`
	UpdatedAt time.Time           `json:"updatedAt"`
}

// TrendingSearchItem represents a trending search item
type TrendingSearchItem struct {
	Query string `json:"query"`
	Count int64  `json:"count"`
	Rank  int    `json:"rank"`
}

// SearchFiltersRequest for getting available filters
type SearchFiltersRequest struct {
	Query    string   `json:"query,omitempty"`
	Category string   `json:"category,omitempty"`
}

// SearchFiltersResponse represents available search filters
type SearchFiltersResponse struct {
	Categories   []FacetItem `json:"categories"`
	Brands       []FacetItem `json:"brands"`
	PriceRange   PriceRange  `json:"priceRange"`
	RatingRange  RatingRange `json:"ratingRange"`
	Availability []FacetItem `json:"availability"`
}

// PriceRange represents price range information
type PriceRange struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

// RatingRange represents rating range information
type RatingRange struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}