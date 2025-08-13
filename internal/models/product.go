package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Product struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name        string             `bson:"name" json:"name" validate:"required"`
	Description string             `bson:"description" json:"description" validate:"required"`
	Price       float64            `bson:"price" json:"price" validate:"required,gt=0"`
	Category    string             `bson:"category" json:"category" validate:"required"`
	Brand       string             `bson:"brand" json:"brand" validate:"required"`
	SKU         string             `bson:"sku" json:"sku" validate:"required"`
	Stock       int                `bson:"stock" json:"stock" validate:"required,gte=0"`
	Images      []string           `bson:"images" json:"images"`
	Tags        []string           `bson:"tags" json:"tags"`
	IsActive    bool               `bson:"is_active" json:"isActive"`
	CreatedAt   time.Time          `bson:"created_at" json:"createdAt"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updatedAt"`
	CreatedBy   primitive.ObjectID `bson:"created_by" json:"createdBy"`
}

type CreateProductRequest struct {
	Name        string   `json:"name" validate:"required"`
	Description string   `json:"description" validate:"required"`
	Price       float64  `json:"price" validate:"required,gt=0"`
	Category    string   `json:"category" validate:"required"`
	Brand       string   `json:"brand" validate:"required"`
	SKU         string   `json:"sku" validate:"required"`
	Stock       int      `json:"stock" validate:"required,gte=0"`
	Images      []string `json:"images"`
	Tags        []string `json:"tags"`
}

type UpdateProductRequest struct {
	Name        string   `json:"name,omitempty"`
	Description string   `json:"description,omitempty"`
	Price       *float64 `json:"price,omitempty" validate:"omitempty,gt=0"`
	Category    string   `json:"category,omitempty"`
	Brand       string   `json:"brand,omitempty"`
	Stock       *int     `json:"stock,omitempty" validate:"omitempty,gte=0"`
	Images      []string `json:"images,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	IsActive    *bool    `json:"isActive,omitempty"`
}

type ProductListRequest struct {
	Page        int     `query:"page" validate:"omitempty,min=1"`
	Limit       int     `query:"limit" validate:"omitempty,min=1,max=100"`
	Category    string  `query:"category"`
	Brand       string  `query:"brand"`
	MinPrice    float64 `query:"minPrice" validate:"omitempty,gte=0"`
	MaxPrice    float64 `query:"maxPrice" validate:"omitempty,gte=0"`
	Search      string  `query:"search"`
	SortBy      string  `query:"sortBy" validate:"omitempty,oneof=name price createdAt"`
	SortOrder   string  `query:"sortOrder" validate:"omitempty,oneof=asc desc"`
	IsActive    *bool   `query:"isActive"`
}

type ProductListResponse struct {
	Products   []Product          `json:"products"`
	Pagination PaginationResponse `json:"pagination"`
}

type PaginationResponse struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"totalPages"`
	HasNext    bool  `json:"hasNext"`
	HasPrev    bool  `json:"hasPrev"`
}