package services

import (
	"context"
	"fmt"
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/repositories"
	"math"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ProductService interface {
	CreateProduct(ctx context.Context, req *models.CreateProductRequest, userID primitive.ObjectID) (*models.Product, error)
	GetProductByID(ctx context.Context, id primitive.ObjectID) (*models.Product, error)
	ListProducts(ctx context.Context, req *models.ProductListRequest) (*models.ProductListResponse, error)
	UpdateProduct(ctx context.Context, id primitive.ObjectID, req *models.UpdateProductRequest) (*models.Product, error)
	DeleteProduct(ctx context.Context, id primitive.ObjectID) error
}

type productService struct {
	productRepo   repositories.ProductRepository
	searchService *SearchService
}

func NewProductService(productRepo repositories.ProductRepository) ProductService {
	return &productService{
		productRepo: productRepo,
	}
}

func (ps *productService) SetSearchService(searchService *SearchService) {
	ps.searchService = searchService
}

func (s *productService) CreateProduct(ctx context.Context, req *models.CreateProductRequest, userID primitive.ObjectID) (*models.Product, error) {
	existing, _ := s.productRepo.GetBySKU(ctx, req.SKU)
	if existing != nil {
		return nil, fmt.Errorf("product with SKU already exists")
	}

	product := &models.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Category:    req.Category,
		Brand:       req.Brand,
		SKU:         req.SKU,
		Stock:       req.Stock,
		Images:      req.Images,
		Tags:        req.Tags,
		CreatedBy:   userID,
	}

	if err := s.productRepo.Create(ctx, product); err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	// Index product in Elasticsearch (async, don't fail if indexing fails)
	if s.searchService != nil {
		go func() {
			if err := s.searchService.IndexProduct(context.Background(), product); err != nil {
				// Log error but don't fail the product creation
				fmt.Printf("Warning: Failed to index product %s: %v\n", product.ID.Hex(), err)
			}
		}()
	}

	return product, nil
}

func (s *productService) GetProductByID(ctx context.Context, id primitive.ObjectID) (*models.Product, error) {
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return product, nil
}

func (s *productService) ListProducts(ctx context.Context, req *models.ProductListRequest) (*models.ProductListResponse, error) {
	filter := s.buildFilter(req)
	opts := s.buildFindOptions(req)

	products, total, err := s.productRepo.List(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}

	pagination := s.buildPagination(req, total)

	return &models.ProductListResponse{
		Products:   products,
		Pagination: pagination,
	}, nil
}

func (s *productService) UpdateProduct(ctx context.Context, id primitive.ObjectID, req *models.UpdateProductRequest) (*models.Product, error) {
	existing, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	update := bson.M{}
	
	if req.Name != "" {
		update["name"] = req.Name
	}
	if req.Description != "" {
		update["description"] = req.Description
	}
	if req.Price != nil {
		update["price"] = *req.Price
	}
	if req.Category != "" {
		update["category"] = req.Category
	}
	if req.Brand != "" {
		update["brand"] = req.Brand
	}
	if req.Stock != nil {
		update["stock"] = *req.Stock
	}
	if req.Images != nil {
		update["images"] = req.Images
	}
	if req.Tags != nil {
		update["tags"] = req.Tags
	}
	if req.IsActive != nil {
		update["is_active"] = *req.IsActive
	}

	if len(update) == 0 {
		return existing, nil
	}

	if err := s.productRepo.Update(ctx, id, req); err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	updatedProduct, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update product in Elasticsearch (async, don't fail if indexing fails)
	if s.searchService != nil {
		go func() {
			if err := s.searchService.IndexProduct(context.Background(), updatedProduct); err != nil {
				// Log error but don't fail the product update
				fmt.Printf("Warning: Failed to reindex product %s: %v\n", updatedProduct.ID.Hex(), err)
			}
		}()
	}

	return updatedProduct, nil
}

func (s *productService) DeleteProduct(ctx context.Context, id primitive.ObjectID) error {
	if err := s.productRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	// Remove product from Elasticsearch (async, don't fail if deletion fails)
	if s.searchService != nil {
		go func() {
			if err := s.searchService.DeleteProduct(context.Background(), id); err != nil {
				// Log error but don't fail the product deletion
				fmt.Printf("Warning: Failed to remove product %s from search index: %v\n", id.Hex(), err)
			}
		}()
	}

	return nil
}

func (s *productService) buildFilter(req *models.ProductListRequest) bson.M {
	filter := bson.M{}

	if req.Category != "" {
		filter["category"] = req.Category
	}
	
	if req.Brand != "" {
		filter["brand"] = req.Brand
	}

	if req.MinPrice > 0 || req.MaxPrice > 0 {
		priceFilter := bson.M{}
		if req.MinPrice > 0 {
			priceFilter["$gte"] = req.MinPrice
		}
		if req.MaxPrice > 0 {
			priceFilter["$lte"] = req.MaxPrice
		}
		filter["price"] = priceFilter
	}

	if req.Search != "" {
		filter["$text"] = bson.M{"$search": req.Search}
	}

	if req.IsActive != nil {
		filter["is_active"] = *req.IsActive
	} else {
		filter["is_active"] = true
	}

	return filter
}

func (s *productService) buildFindOptions(req *models.ProductListRequest) *options.FindOptions {
	opts := options.Find()

	page := req.Page
	if page < 1 {
		page = 1
	}

	limit := req.Limit
	if limit < 1 || limit > 100 {
		limit = 10
	}

	skip := (page - 1) * limit

	opts.SetSkip(int64(skip))
	opts.SetLimit(int64(limit))

	sortOrder := 1
	if req.SortOrder == "desc" {
		sortOrder = -1
	}

	sortBy := req.SortBy
	if sortBy == "" {
		sortBy = "created_at"
		sortOrder = -1
	}

	opts.SetSort(bson.M{sortBy: sortOrder})

	return opts
}

func (s *productService) buildPagination(req *models.ProductListRequest, total int64) models.PaginationResponse {
	page := req.Page
	if page < 1 {
		page = 1
	}

	limit := req.Limit
	if limit < 1 || limit > 100 {
		limit = 10
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return models.PaginationResponse{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}
}