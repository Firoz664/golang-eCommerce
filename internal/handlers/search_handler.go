package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/services"
	"golang-ecomm/pkg/validation"
)

type SearchHandler struct {
	searchService *services.SearchService
	validator     *validation.Validator
}

func NewSearchHandler(searchService *services.SearchService, validator *validation.Validator) *SearchHandler {
	return &SearchHandler{
		searchService: searchService,
		validator:     validator,
	}
}

// SearchProducts godoc
// @Summary Advanced product search
// @Description Perform advanced product search with Elasticsearch or fallback to MongoDB
// @Tags Search
// @Accept json
// @Produce json
// @Param q query string false "Search query"
// @Param categories query string false "Filter by categories (comma-separated)"
// @Param brands query string false "Filter by brands (comma-separated)"
// @Param minPrice query number false "Minimum price filter"
// @Param maxPrice query number false "Maximum price filter"
// @Param minRating query number false "Minimum rating filter"
// @Param inStock query boolean false "Filter by stock availability"
// @Param sortBy query string false "Sort by field" Enums(relevance, price, name, created_at, rating, popularity)
// @Param sortOrder query string false "Sort order" Enums(asc, desc)
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(20)
// @Success 200 {object} models.SuccessResponse{data=models.SearchResponse} "Search completed successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid query parameters"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /search/products [get]
func (h *SearchHandler) SearchProducts(c *fiber.Ctx) error {
	req := &models.SearchRequest{}

	// Parse query parameters
	req.Query = c.Query("q", "")
	
	// Parse categories
	if categories := c.Query("categories"); categories != "" {
		req.Categories = strings.Split(categories, ",")
	}
	
	// Parse brands
	if brands := c.Query("brands"); brands != "" {
		req.Brands = strings.Split(brands, ",")
	}
	
	// Parse price filters
	if minPrice := c.Query("minPrice"); minPrice != "" {
		if price, err := strconv.ParseFloat(minPrice, 64); err == nil {
			req.MinPrice = &price
		}
	}
	
	if maxPrice := c.Query("maxPrice"); maxPrice != "" {
		if price, err := strconv.ParseFloat(maxPrice, 64); err == nil {
			req.MaxPrice = &price
		}
	}
	
	// Parse rating filter
	if minRating := c.Query("minRating"); minRating != "" {
		if rating, err := strconv.ParseFloat(minRating, 64); err == nil {
			req.MinRating = &rating
		}
	}
	
	// Parse stock filter
	if inStock := c.Query("inStock"); inStock != "" {
		if stock, err := strconv.ParseBool(inStock); err == nil {
			req.InStock = &stock
		}
	}
	
	// Parse sorting
	req.SortBy = c.Query("sortBy", "relevance")
	req.SortOrder = c.Query("sortOrder", "desc")
	
	// Parse pagination
	if page := c.Query("page"); page != "" {
		if p, err := strconv.Atoi(page); err == nil {
			req.Page = p
		}
	}
	
	if limit := c.Query("limit"); limit != "" {
		if l, err := strconv.Atoi(limit); err == nil {
			req.Limit = l
		}
	}

	// Validate request
	if err := h.validator.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "validation_error",
			Message: "Validation failed",
			Details: map[string]interface{}{"errors": err.Error()},
		})
	}

	// Perform search
	results, err := h.searchService.SearchProducts(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "search_error",
			Message: "Failed to perform search",
			Details: map[string]interface{}{"error": err.Error()},
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Search completed successfully",
		Data:    results,
	})
}

// GetAutocomplete godoc
// @Summary Get search autocomplete suggestions
// @Description Get autocomplete suggestions for search queries
// @Tags Search
// @Accept json
// @Produce json
// @Param q query string true "Search query prefix"
// @Param limit query int false "Maximum number of suggestions" default(10)
// @Success 200 {object} models.SuccessResponse{data=models.AutocompleteResponse} "Autocomplete suggestions retrieved successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid query parameters"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /search/autocomplete [get]
func (h *SearchHandler) GetAutocomplete(c *fiber.Ctx) error {
	req := &models.AutocompleteRequest{
		Query: c.Query("q", ""),
	}
	
	if limit := c.Query("limit"); limit != "" {
		if l, err := strconv.Atoi(limit); err == nil {
			req.Limit = l
		}
	}

	// Validate request
	if err := h.validator.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "validation_error",
			Message: "Validation failed",
			Details: map[string]interface{}{"errors": err.Error()},
		})
	}

	// Get autocomplete suggestions
	suggestions, err := h.searchService.GetAutocomplete(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "autocomplete_error",
			Message: "Failed to get autocomplete suggestions",
			Details: map[string]interface{}{"error": err.Error()},
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Autocomplete suggestions retrieved successfully",
		Data:    suggestions,
	})
}

// GetSearchFilters godoc
// @Summary Get available search filters
// @Description Get available filter options for search including categories, brands, price ranges, and availability
// @Tags Search
// @Accept json
// @Produce json
// @Param q query string false "Search query to get relevant filters"
// @Param category query string false "Category to get specific filters"
// @Success 200 {object} models.SuccessResponse{data=models.SearchFiltersResponse} "Search filters retrieved successfully"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /search/filters [get]
func (h *SearchHandler) GetSearchFilters(c *fiber.Ctx) error {
	_ = &models.SearchFiltersRequest{
		Query:    c.Query("q", ""),
		Category: c.Query("category", ""),
	}

	// For now, return empty filters - this would be implemented to get available filter options
	filters := &models.SearchFiltersResponse{
		Categories: []models.FacetItem{},
		Brands:     []models.FacetItem{},
		PriceRange: models.PriceRange{Min: 0, Max: 10000},
		RatingRange: models.RatingRange{Min: 0, Max: 5},
		Availability: []models.FacetItem{
			{Value: "in_stock", Count: 0},
			{Value: "out_of_stock", Count: 0},
		},
	}

	return c.JSON(models.SuccessResponse{
		Message: "Search filters retrieved successfully",
		Data:    filters,
	})
}

// GetTrending godoc
// @Summary Get trending searches
// @Description Get trending search queries by time period
// @Tags Search
// @Accept json
// @Produce json
// @Param period query string false "Time period for trending searches" Enums(day, week, month) default(day)
// @Success 200 {object} models.SuccessResponse{data=models.TrendingSearches} "Trending searches retrieved successfully"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /search/trending [get]
func (h *SearchHandler) GetTrending(c *fiber.Ctx) error {
	period := c.Query("period", "day") // day, week, month
	
	// For now, return mock trending searches
	trending := &models.TrendingSearches{
		Period: period,
		Searches: []models.TrendingSearchItem{
			{Query: "laptop", Count: 150, Rank: 1},
			{Query: "smartphone", Count: 120, Rank: 2},
			{Query: "headphones", Count: 95, Rank: 3},
			{Query: "tablet", Count: 80, Rank: 4},
			{Query: "camera", Count: 65, Rank: 5},
		},
	}

	return c.JSON(models.SuccessResponse{
		Message: "Trending searches retrieved successfully",
		Data:    trending,
	})
}

// TrackSearch godoc
// @Summary Track search analytics
// @Description Track search query and user interaction for analytics
// @Tags Search
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.SearchAnalyticsRequest true "Search analytics data"
// @Success 200 {object} models.SuccessResponse "Search tracked successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request body"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /search/track [post]
func (h *SearchHandler) TrackSearch(c *fiber.Ctx) error {
	var req models.SearchAnalyticsRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
			Details: map[string]interface{}{"error": err.Error()},
		})
	}

	// TODO: Implement search analytics tracking
	// This would typically store search queries, click-through rates, etc.

	return c.JSON(models.SuccessResponse{
		Message: "Search tracked successfully",
	})
}

// InitializeIndex godoc
// @Summary Initialize search index (Admin only)
// @Description Initialize or recreate the Elasticsearch search index (Admin access required)
// @Tags Search
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.SuccessResponse "Search index initialized successfully"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 403 {object} models.ErrorResponse "Admin access required"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /admin/search/index/init [post]
func (h *SearchHandler) InitializeIndex(c *fiber.Ctx) error {
	// This endpoint should be protected and only accessible by admins
	role := c.Locals("userRole")
	if role == nil || role.(string) != "admin" {
		return c.Status(fiber.StatusForbidden).JSON(models.ErrorResponse{
			Error:   "access_denied",
			Message: "Admin access required",
		})
	}

	err := h.searchService.InitializeIndex(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "index_error",
			Message: "Failed to initialize search index",
			Details: map[string]interface{}{"error": err.Error()},
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Search index initialized successfully",
	})
}