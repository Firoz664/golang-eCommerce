package handlers

import (
	"golang-ecomm/internal/middleware"
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/services"
	"golang-ecomm/pkg/validation"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ProductHandler struct {
	productService services.ProductService
}

func NewProductHandler(productService services.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

// CreateProduct godoc
// @Summary Create a new product
// @Description Create a new product (Admin only)
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.CreateProductRequest true "Product details"
// @Success 201 {object} models.SuccessResponse{data=models.Product} "Product created successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request body"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 403 {object} models.ErrorResponse "Admin access required"
// @Failure 422 {object} models.ErrorResponse "Validation failed"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /products [post]
func (h *ProductHandler) CreateProduct(c *fiber.Ctx) error {
	var req models.CreateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.ValidateStruct(&req); err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}

	userID := middleware.GetUserIDFromContext(c)

	product, err := h.productService.CreateProduct(c.Context(), &req, userID)
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(&models.SuccessResponse{
		Message: "Product created successfully",
		Data:    product,
	})
}

// GetProduct godoc
// @Summary Get product by ID
// @Description Retrieve a specific product by its ID
// @Tags Products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} models.SuccessResponse{data=models.Product} "Product retrieved successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid product ID"
// @Failure 404 {object} models.ErrorResponse "Product not found"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /products/{id} [get]
func (h *ProductHandler) GetProduct(c *fiber.Ctx) error {
	id := c.Params("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
	}

	product, err := h.productService.GetProductByID(c.Context(), objectID)
	if err != nil {
		return err
	}

	return c.JSON(&models.SuccessResponse{
		Message: "Product retrieved successfully",
		Data:    product,
	})
}

// ListProducts godoc
// @Summary List products with filtering and pagination
// @Description Get a paginated list of products with optional filtering by category, price range, etc.
// @Tags Products
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param category query string false "Filter by category"
// @Param minPrice query number false "Minimum price filter"
// @Param maxPrice query number false "Maximum price filter"
// @Param sortBy query string false "Sort by field" Enums(name, price, created_at, rating)
// @Param sortOrder query string false "Sort order" Enums(asc, desc)
// @Success 200 {object} models.SuccessResponse{data=models.ProductListResponse} "Products retrieved successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid query parameters"
// @Failure 422 {object} models.ErrorResponse "Validation failed"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /products [get]
func (h *ProductHandler) ListProducts(c *fiber.Ctx) error {
	var req models.ProductListRequest

	if err := c.QueryParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid query parameters")
	}

	if err := validation.ValidateStruct(&req); err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}

	response, err := h.productService.ListProducts(c.Context(), &req)
	if err != nil {
		return err
	}

	return c.JSON(&models.SuccessResponse{
		Message: "Products retrieved successfully",
		Data:    response,
	})
}

// UpdateProduct godoc
// @Summary Update product
// @Description Update an existing product (Admin only)
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Product ID"
// @Param request body models.UpdateProductRequest true "Updated product details"
// @Success 200 {object} models.SuccessResponse{data=models.Product} "Product updated successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request body or product ID"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 403 {object} models.ErrorResponse "Admin access required"
// @Failure 404 {object} models.ErrorResponse "Product not found"
// @Failure 422 {object} models.ErrorResponse "Validation failed"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /products/{id} [put]
func (h *ProductHandler) UpdateProduct(c *fiber.Ctx) error {
	id := c.Params("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
	}

	var req models.UpdateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.ValidateStruct(&req); err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}

	product, err := h.productService.UpdateProduct(c.Context(), objectID, &req)
	if err != nil {
		return err
	}

	return c.JSON(&models.SuccessResponse{
		Message: "Product updated successfully",
		Data:    product,
	})
}

// DeleteProduct godoc
// @Summary Delete product
// @Description Delete an existing product (Admin only)
// @Tags Products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Product ID"
// @Success 200 {object} models.SuccessResponse "Product deleted successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid product ID"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 403 {object} models.ErrorResponse "Admin access required"
// @Failure 404 {object} models.ErrorResponse "Product not found"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /products/{id} [delete]
func (h *ProductHandler) DeleteProduct(c *fiber.Ctx) error {
	id := c.Params("id")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
	}

	if err := h.productService.DeleteProduct(c.Context(), objectID); err != nil {
		return err
	}

	return c.JSON(&models.SuccessResponse{
		Message: "Product deleted successfully",
	})
}