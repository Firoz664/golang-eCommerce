package handlers

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/services"
	"golang-ecomm/pkg/validation"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OrderHandler struct {
	orderService *services.OrderService
	validator    *validation.Validator
}

func NewOrderHandler(orderService *services.OrderService, validator *validation.Validator) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
		validator:    validator,
	}
}

// CreateOrder godoc
// @Summary Create a new order
// @Description Create a new order from the user's cart with shipping and payment information
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.CreateOrderRequest true "Order details including shipping and payment info"
// @Success 201 {object} models.SuccessResponse{data=models.Order} "Order created successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request body, cart validation failed, or insufficient stock"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 422 {object} models.ErrorResponse "Validation failed"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /orders [post]
func (h *OrderHandler) CreateOrder(c *fiber.Ctx) error {
	userID := c.Locals("userID")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
	}

	var req models.CreateOrderRequest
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
	order, err := h.orderService.CreateOrder(c.Context(), uid, &req)
	if err != nil {
		statusCode := fiber.StatusInternalServerError
		errorCode := "internal_server_error"
		
		// Handle specific error cases
		if strings.Contains(err.Error(), "cart validation failed") {
			statusCode = fiber.StatusBadRequest
			errorCode = "cart_validation_failed"
		} else if strings.Contains(err.Error(), "cart is empty") {
			statusCode = fiber.StatusBadRequest
			errorCode = "cart_empty"
		} else if strings.Contains(err.Error(), "insufficient stock") {
			statusCode = fiber.StatusBadRequest
			errorCode = "insufficient_stock"
		}

		return c.Status(statusCode).JSON(models.ErrorResponse{
			Error:   errorCode,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(models.SuccessResponse{
		Message: "Order created successfully",
		Data:    order,
	})
}

// GetOrder godoc
// @Summary Get order by ID
// @Description Retrieve a specific order by its ID (users can only access their own orders, admins can access any order)
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param orderId path string true "Order ID"
// @Success 200 {object} models.SuccessResponse{data=models.Order} "Order retrieved successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid order ID"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 403 {object} models.ErrorResponse "Access denied"
// @Failure 404 {object} models.ErrorResponse "Order not found"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /orders/{orderId} [get]
func (h *OrderHandler) GetOrder(c *fiber.Ctx) error {
	orderIDParam := c.Params("orderId")
	orderID, err := primitive.ObjectIDFromHex(orderIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_order_id",
			Message: "Invalid order ID format",
		})
	}

	// Get user ID from context (might be nil for admin access)
	var userID *primitive.ObjectID
	if uid := c.Locals("userID"); uid != nil {
		uidObj := uid.(primitive.ObjectID)
		userID = &uidObj
	}

	// Check if user is admin
	if role := c.Locals("userRole"); role != nil && role.(string) == "admin" {
		userID = nil // Admin can view any order
	}

	order, err := h.orderService.GetOrder(c.Context(), orderID, userID)
	if err != nil {
		statusCode := fiber.StatusInternalServerError
		errorCode := "internal_server_error"
		
		switch err.Error() {
		case "order not found":
			statusCode = fiber.StatusNotFound
			errorCode = "order_not_found"
		case "access denied":
			statusCode = fiber.StatusForbidden
			errorCode = "access_denied"
		}

		return c.Status(statusCode).JSON(models.ErrorResponse{
			Error:   errorCode,
			Message: err.Error(),
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Order retrieved successfully",
		Data:    order,
	})
}

// GetOrderByNumber godoc
// @Summary Get order by order number
// @Description Retrieve a specific order by its order number (users can only access their own orders, admins can access any order)
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param orderNumber path string true "Order Number"
// @Success 200 {object} models.SuccessResponse{data=models.Order} "Order retrieved successfully"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 403 {object} models.ErrorResponse "Access denied"
// @Failure 404 {object} models.ErrorResponse "Order not found"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /orders/number/{orderNumber} [get]
func (h *OrderHandler) GetOrderByNumber(c *fiber.Ctx) error {
	orderNumber := c.Params("orderNumber")

	// Get user ID from context (might be nil for admin access)
	var userID *primitive.ObjectID
	if uid := c.Locals("userID"); uid != nil {
		uidObj := uid.(primitive.ObjectID)
		userID = &uidObj
	}

	// Check if user is admin
	if role := c.Locals("userRole"); role != nil && role.(string) == "admin" {
		userID = nil // Admin can view any order
	}

	order, err := h.orderService.GetOrderByNumber(c.Context(), orderNumber, userID)
	if err != nil {
		statusCode := fiber.StatusInternalServerError
		errorCode := "internal_server_error"
		
		switch err.Error() {
		case "order not found":
			statusCode = fiber.StatusNotFound
			errorCode = "order_not_found"
		case "access denied":
			statusCode = fiber.StatusForbidden
			errorCode = "access_denied"
		}

		return c.Status(statusCode).JSON(models.ErrorResponse{
			Error:   errorCode,
			Message: err.Error(),
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Order retrieved successfully",
		Data:    order,
	})
}

// GetUserOrders godoc
// @Summary Get user's orders
// @Description Get a paginated list of orders for the authenticated user with optional filtering
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param status query string false "Filter by order status" Enums(pending, confirmed, processing, shipped, delivered, cancelled)
// @Param startDate query string false "Filter by start date (YYYY-MM-DD)"
// @Param endDate query string false "Filter by end date (YYYY-MM-DD)"
// @Param sortBy query string false "Sort by field" Enums(created_at, total, status)
// @Param sortOrder query string false "Sort order" Enums(asc, desc)
// @Success 200 {object} models.SuccessResponse{data=models.OrderListResponse} "Orders retrieved successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid query parameters"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /orders [get]
func (h *OrderHandler) GetUserOrders(c *fiber.Ctx) error {
	userID := c.Locals("userID")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(models.ErrorResponse{
			Error:   "unauthorized",
			Message: "User not authenticated",
		})
	}

	// Parse query parameters
	req := &models.OrderListRequest{}
	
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
	
	req.Status = models.OrderStatus(c.Query("status"))
	req.StartDate = c.Query("startDate")
	req.EndDate = c.Query("endDate")
	req.SortBy = c.Query("sortBy")
	req.SortOrder = c.Query("sortOrder")

	if err := h.validator.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "validation_error",
			Message: "Validation failed",
			Details: map[string]interface{}{"errors": err},
		})
	}

	uid := userID.(primitive.ObjectID)
	orders, err := h.orderService.GetUserOrders(c.Context(), uid, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "internal_server_error",
			Message: "Failed to get user orders",
			Details: map[string]interface{}{"error": err.Error()},
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Orders retrieved successfully",
		Data:    orders,
	})
}

// GetAllOrders godoc
// @Summary Get all orders (Admin only)
// @Description Get a paginated list of all orders with optional filtering (Admin access required)
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param status query string false "Filter by order status" Enums(pending, confirmed, processing, shipped, delivered, cancelled)
// @Param startDate query string false "Filter by start date (YYYY-MM-DD)"
// @Param endDate query string false "Filter by end date (YYYY-MM-DD)"
// @Param sortBy query string false "Sort by field" Enums(created_at, total, status)
// @Param sortOrder query string false "Sort order" Enums(asc, desc)
// @Success 200 {object} models.SuccessResponse{data=models.OrderListResponse} "Orders retrieved successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid query parameters"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 403 {object} models.ErrorResponse "Admin access required"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /admin/orders [get]
func (h *OrderHandler) GetAllOrders(c *fiber.Ctx) error {
	// Check if user is admin
	role := c.Locals("userRole")
	if role == nil || role.(string) != "admin" {
		return c.Status(fiber.StatusForbidden).JSON(models.ErrorResponse{
			Error:   "access_denied",
			Message: "Admin access required",
		})
	}

	// Parse query parameters
	req := &models.OrderListRequest{}
	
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
	
	req.Status = models.OrderStatus(c.Query("status"))
	req.StartDate = c.Query("startDate")
	req.EndDate = c.Query("endDate")
	req.SortBy = c.Query("sortBy")
	req.SortOrder = c.Query("sortOrder")

	if err := h.validator.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "validation_error",
			Message: "Validation failed",
			Details: map[string]interface{}{"errors": err},
		})
	}

	orders, err := h.orderService.GetAllOrders(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "internal_server_error",
			Message: "Failed to get orders",
			Details: map[string]interface{}{"error": err.Error()},
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Orders retrieved successfully",
		Data:    orders,
	})
}

// UpdateOrderStatus godoc
// @Summary Update order status (Admin only)
// @Description Update the status of an order (Admin access required)
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param orderId path string true "Order ID"
// @Param request body models.UpdateOrderStatusRequest true "New status information"
// @Success 200 {object} models.SuccessResponse{data=models.Order} "Order status updated successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request body, order ID, or status transition"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 403 {object} models.ErrorResponse "Admin access required"
// @Failure 404 {object} models.ErrorResponse "Order not found"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /admin/orders/{orderId}/status [put]
func (h *OrderHandler) UpdateOrderStatus(c *fiber.Ctx) error {
	// Check if user is admin
	role := c.Locals("userRole")
	if role == nil || role.(string) != "admin" {
		return c.Status(fiber.StatusForbidden).JSON(models.ErrorResponse{
			Error:   "access_denied",
			Message: "Admin access required",
		})
	}

	orderIDParam := c.Params("orderId")
	orderID, err := primitive.ObjectIDFromHex(orderIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_order_id",
			Message: "Invalid order ID format",
		})
	}

	var req models.UpdateOrderStatusRequest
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

	// Get user info for audit trail
	userID := c.Locals("userID")
	changedBy := "admin"
	if uid, ok := userID.(primitive.ObjectID); ok {
		changedBy = uid.Hex()
	}

	order, err := h.orderService.UpdateOrderStatus(c.Context(), orderID, &req, changedBy)
	if err != nil {
		statusCode := fiber.StatusInternalServerError
		errorCode := "internal_server_error"
		
		if err.Error() == "order not found" {
			statusCode = fiber.StatusNotFound
			errorCode = "order_not_found"
		} else if strings.Contains(err.Error(), "invalid status transition") {
			statusCode = fiber.StatusBadRequest
			errorCode = "invalid_status_transition"
		}

		return c.Status(statusCode).JSON(models.ErrorResponse{
			Error:   errorCode,
			Message: err.Error(),
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Order status updated successfully",
		Data:    order,
	})
}

// CancelOrder godoc
// @Summary Cancel an order
// @Description Cancel an order (users can cancel their own orders, admins can cancel any order)
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param orderId path string true "Order ID"
// @Param request body object{reason=string} true "Cancellation reason"
// @Success 200 {object} models.SuccessResponse{data=models.Order} "Order cancelled successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request body, order ID, or order cannot be cancelled"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 403 {object} models.ErrorResponse "Access denied"
// @Failure 404 {object} models.ErrorResponse "Order not found"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /orders/{orderId}/cancel [post]
func (h *OrderHandler) CancelOrder(c *fiber.Ctx) error {
	orderIDParam := c.Params("orderId")
	orderID, err := primitive.ObjectIDFromHex(orderIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_order_id",
			Message: "Invalid order ID format",
		})
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
			Details: map[string]interface{}{"error": err.Error()},
		})
	}

	// Get user ID from context (might be nil for admin access)
	var userID *primitive.ObjectID
	if uid := c.Locals("userID"); uid != nil {
		uidObj := uid.(primitive.ObjectID)
		userID = &uidObj
	}

	// Check if user is admin
	if role := c.Locals("userRole"); role != nil && role.(string) == "admin" {
		userID = nil // Admin can cancel any order
	}

	order, err := h.orderService.CancelOrder(c.Context(), orderID, userID, req.Reason)
	if err != nil {
		statusCode := fiber.StatusInternalServerError
		errorCode := "internal_server_error"
		
		switch err.Error() {
		case "order not found":
			statusCode = fiber.StatusNotFound
			errorCode = "order_not_found"
		case "access denied":
			statusCode = fiber.StatusForbidden
			errorCode = "access_denied"
		default:
			if strings.Contains(err.Error(), "cannot be cancelled") {
				statusCode = fiber.StatusBadRequest
				errorCode = "order_cannot_be_cancelled"
			}
		}

		return c.Status(statusCode).JSON(models.ErrorResponse{
			Error:   errorCode,
			Message: err.Error(),
		})
	}

	return c.JSON(models.SuccessResponse{
		Message: "Order cancelled successfully",
		Data:    order,
	})
}

// ProcessPayment godoc
// @Summary Process payment for an order
// @Description Process payment transaction result for an order
// @Tags Orders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param orderId path string true "Order ID"
// @Param request body object{transactionId=string,success=boolean} true "Payment transaction details"
// @Success 200 {object} models.SuccessResponse "Payment processed successfully"
// @Failure 400 {object} models.ErrorResponse "Invalid request body or order ID"
// @Failure 401 {object} models.ErrorResponse "Unauthorized"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /orders/{orderId}/payment [post]
func (h *OrderHandler) ProcessPayment(c *fiber.Ctx) error {
	orderIDParam := c.Params("orderId")
	orderID, err := primitive.ObjectIDFromHex(orderIDParam)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error:   "invalid_order_id",
			Message: "Invalid order ID format",
		})
	}

	var req struct {
		TransactionID string `json:"transactionId" validate:"required"`
		Success       bool   `json:"success"`
	}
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

	err = h.orderService.ProcessPayment(c.Context(), orderID, req.TransactionID, req.Success)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{
			Error:   "internal_server_error",
			Message: "Failed to process payment",
			Details: map[string]interface{}{"error": err.Error()},
		})
	}

	message := "Payment processed successfully"
	if !req.Success {
		message = "Payment processing failed"
	}

	return c.JSON(models.SuccessResponse{
		Message: message,
	})
}