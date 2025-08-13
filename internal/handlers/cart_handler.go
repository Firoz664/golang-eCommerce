package handlers

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/services"
	"golang-ecomm/pkg/validation"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CartHandler struct {
	cartService *services.CartService
	validator   *validation.Validator
}

func NewCartHandler(cartService *services.CartService, validator *validation.Validator) *CartHandler {
	return &CartHandler{
		cartService: cartService,
		validator:   validator,
	}
}

// GetCart godoc
// @Summary Get user's cart
// @Description Retrieve the authenticated user's shopping cart
// @Tags Cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.SuccessResponse{data=models.CartResponse} "Cart retrieved successfully"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /cart [get]
func (h *CartHandler) GetCart(c *fiber.Ctx) error {
	userID := c.Locals("userID")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
	}

	uid := userID.(primitive.ObjectID)
	cart, err := h.cartService.GetCart(c.Context(), uid)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "internal_server_error",
			Message: "Failed to get cart",
			Details: map[string]interface{}{"error": err.Error()},
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Cart retrieved successfully",
		Data:    cart,
	})
}

// AddToCart godoc
// @Summary Add item to cart
// @Description Add a product to the authenticated user's shopping cart
// @Tags Cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.AddToCartRequest true "Product details to add to cart"
// @Success 200 {object} models.SuccessResponse{data=models.CartResponse} "Item added to cart successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request body or insufficient stock"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 404 {object} models.ErrorResponse "Product not found"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /cart/items [post]
func (h *CartHandler) AddToCart(c *fiber.Ctx) error {
	userID := c.Locals("userID")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
	}

	var req models.AddToCartRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
			Details: map[string]interface{}{"error": err.Error()},
		})
	}

	if err := h.validator.Validate(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "validation_error",
			Message: "Validation failed",
			Details: map[string]interface{}{"errors": err},
		})
	}

	uid := userID.(primitive.ObjectID)
	cart, err := h.cartService.AddToCart(c.Context(), uid, &req)
	if err != nil {
		statusCode := fiber.StatusInternalServerError
		errorCode := "internal_server_error"
		
		// Handle specific error cases
		switch err.Error() {
		case "product not found":
			statusCode = fiber.StatusNotFound
			errorCode = "product_not_found"
		case "product is not active":
			statusCode = fiber.StatusBadRequest
			errorCode = "product_inactive"
		default:
			if strings.Contains(err.Error(), "insufficient stock") {
				statusCode = fiber.StatusBadRequest
				errorCode = "insufficient_stock"
			}
		}

		return c.Status(statusCode).JSON(models.ErrorResponse{
			Error:   errorCode,
			Message: err.Error(),
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Item added to cart successfully",
		Data:    cart,
	})
}

// UpdateCartItem godoc
// @Summary Update cart item quantity
// @Description Update the quantity of a specific item in the user's cart
// @Tags Cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param productId path string true "Product ID to update"
// @Param request body models.UpdateCartItemRequest true "New quantity for the item"
// @Success 200 {object} models.SuccessResponse{data=models.CartResponse} "Cart item updated successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request body, product ID, or insufficient stock"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 404 {object} models.ErrorResponse "Product not found"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /cart/items/{productId} [put]
func (h *CartHandler) UpdateCartItem(c *fiber.Ctx) error {
	userID := c.Locals("userID")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
	}

	productIDParam := c.Params("productId")
	productID, err := primitive.ObjectIDFromHex(productIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_product_id",
			Message: "Invalid product ID format",
		})
	}

	var req models.UpdateCartItemRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
			Details: map[string]interface{}{"error": err.Error()},
		})
	}

	if err := h.validator.Validate(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "validation_error",
			Message: "Validation failed",
			Details: map[string]interface{}{"errors": err},
		})
	}

	uid := userID.(primitive.ObjectID)
	cart, err := h.cartService.UpdateCartItem(c.Context(), uid, productID, &req)
	if err != nil {
		statusCode := fiber.StatusInternalServerError
		errorCode := "internal_server_error"
		
		// Handle specific error cases
		switch err.Error() {
		case "product not found":
			statusCode = fiber.StatusNotFound
			errorCode = "product_not_found"
		default:
			if strings.Contains(err.Error(), "insufficient stock") {
				statusCode = fiber.StatusBadRequest
				errorCode = "insufficient_stock"
			}
		}

		return c.Status(statusCode).JSON(models.ErrorResponse{
			Error:   errorCode,
			Message: err.Error(),
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Cart item updated successfully",
		Data:    cart,
	})
}

// RemoveFromCart godoc
// @Summary Remove item from cart
// @Description Remove a specific product from the user's cart
// @Tags Cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param productId path string true "Product ID to remove"
// @Success 200 {object} models.SuccessResponse{data=models.CartResponse} "Item removed from cart successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid product ID"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /cart/items/{productId} [delete]
func (h *CartHandler) RemoveFromCart(c *fiber.Ctx) error {
	userID := c.Locals("userID")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
	}

	productIDParam := c.Params("productId")
	productID, err := primitive.ObjectIDFromHex(productIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_product_id",
			Message: "Invalid product ID format",
		})
	}

	uid := userID.(primitive.ObjectID)
	cart, err := h.cartService.RemoveFromCart(c.Context(), uid, productID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "internal_server_error",
			Message: "Failed to remove item from cart",
			Details: map[string]interface{}{"error": err.Error()},
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Item removed from cart successfully",
		Data:    cart,
	})
}

// ClearCart godoc
// @Summary Clear all items from cart
// @Description Remove all items from the user's shopping cart
// @Tags Cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.SuccessResponse "Cart cleared successfully"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /cart [delete]
func (h *CartHandler) ClearCart(c *fiber.Ctx) error {
	userID := c.Locals("userID")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
	}

	uid := userID.(primitive.ObjectID)
	err := h.cartService.ClearCart(c.Context(), uid)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "internal_server_error",
			Message: "Failed to clear cart",
			Details: map[string]interface{}{"error": err.Error()},
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Cart cleared successfully",
	})
}

// GetItemCount godoc
// @Summary Get cart item count
// @Description Get the total number of items in the user's cart
// @Tags Cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.SuccessResponse{data=object} "Cart item count retrieved successfully"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /cart/count [get]
func (h *CartHandler) GetItemCount(c *fiber.Ctx) error {
	userID := c.Locals("userID")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
	}

	uid := userID.(primitive.ObjectID)
	count, err := h.cartService.GetItemCount(c.Context(), uid)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "internal_server_error",
			Message: "Failed to get cart item count",
			Details: map[string]interface{}{"error": err.Error()},
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Cart item count retrieved successfully",
		Data: map[string]interface{}{
			"count": count,
		},
	})
}