package services

import (
	"context"
	"errors"
	"fmt"
	"math"

	"golang-ecomm/internal/models"
	"golang-ecomm/internal/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OrderService struct {
	orderRepo   *repositories.OrderRepository
	cartService *CartService
	productRepo repositories.ProductRepository
}

func NewOrderService(orderRepo *repositories.OrderRepository, cartService *CartService, productRepo repositories.ProductRepository) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		cartService: cartService,
		productRepo: productRepo,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, userID primitive.ObjectID, req *models.CreateOrderRequest) (*models.OrderResponse, error) {
	// Validate and get cart
	cart, err := s.cartService.ValidateCartForCheckout(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("cart validation failed: %w", err)
	}
	
	// Create order items from cart items
	orderItems := make([]models.OrderItem, len(cart.Items))
	for i, cartItem := range cart.Items {
		orderItems[i] = models.OrderItem{
			ProductID:   cartItem.ProductID,
			Product:     cartItem.Product,
			Quantity:    cartItem.Quantity,
			Price:       cartItem.Price,
			SubTotal:    cartItem.SubTotal,
			ProductName: cartItem.Product.Name,
			ProductSKU:  cartItem.Product.SKU,
		}
	}
	
	// Calculate shipping and tax
	shippingCost := s.calculateShippingCost(cart.Total)
	taxAmount := s.calculateTax(cart.Total)
	
	// Create order
	order := &models.Order{
		UserID:          userID,
		Items:           orderItems,
		Status:          models.OrderStatusPending,
		ShippingAddress: req.ShippingAddress,
		PaymentInfo: models.PaymentInfo{
			Method: req.PaymentMethod,
			Status: models.PaymentStatusPending,
		},
		SubTotal:       cart.Total,
		ShippingCost:   shippingCost,
		TaxAmount:      taxAmount,
		DiscountAmount: 0,
		Notes:          req.Notes,
		StatusHistory:  []models.OrderStatusHistory{},
	}
	
	// Calculate total
	order.CalculateTotal()
	
	// Add initial status history
	order.AddStatusHistory(models.OrderStatusPending, "Order created", "system")
	
	// Save order
	err = s.orderRepo.Create(ctx, order)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}
	
	// Update product stock
	err = s.updateProductStock(ctx, orderItems)
	if err != nil {
		// Log error but don't fail the order creation
		// In production, this should be handled with proper transaction rollback
		fmt.Printf("Warning: Failed to update product stock for order %s: %v\n", order.OrderNumber, err)
	}
	
	// Clear cart after successful order creation
	err = s.cartService.ClearCart(ctx, userID)
	if err != nil {
		// Log error but don't fail the order creation
		fmt.Printf("Warning: Failed to clear cart for user %s: %v\n", userID.Hex(), err)
	}
	
	return order.ToResponse(), nil
}

func (s *OrderService) GetOrder(ctx context.Context, orderID primitive.ObjectID, userID *primitive.ObjectID) (*models.OrderResponse, error) {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	
	if order == nil {
		return nil, errors.New("order not found")
	}
	
	// Check if user has permission to view this order (unless admin)
	if userID != nil && order.UserID != *userID {
		return nil, errors.New("access denied")
	}
	
	return order.ToResponse(), nil
}

func (s *OrderService) GetOrderByNumber(ctx context.Context, orderNumber string, userID *primitive.ObjectID) (*models.OrderResponse, error) {
	order, err := s.orderRepo.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	
	if order == nil {
		return nil, errors.New("order not found")
	}
	
	// Check if user has permission to view this order (unless admin)
	if userID != nil && order.UserID != *userID {
		return nil, errors.New("access denied")
	}
	
	return order.ToResponse(), nil
}

func (s *OrderService) GetUserOrders(ctx context.Context, userID primitive.ObjectID, req *models.OrderListRequest) (*models.OrderListResponse, error) {
	orders, total, err := s.orderRepo.GetOrdersWithProducts(ctx, userID, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get user orders: %w", err)
	}
	
	// Convert to response format
	orderResponses := make([]models.OrderResponse, len(orders))
	for i, order := range orders {
		orderResponses[i] = *order.ToResponse()
	}
	
	// Calculate pagination
	page := 1
	if req.Page > 0 {
		page = req.Page
	}
	
	limit := 10
	if req.Limit > 0 && req.Limit <= 100 {
		limit = req.Limit
	}
	
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	hasNext := page < totalPages
	hasPrev := page > 1
	
	pagination := models.PaginationResponse{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    hasNext,
		HasPrev:    hasPrev,
	}
	
	return &models.OrderListResponse{
		Orders:     orderResponses,
		Pagination: pagination,
	}, nil
}

func (s *OrderService) GetAllOrders(ctx context.Context, req *models.OrderListRequest) (*models.OrderListResponse, error) {
	orders, total, err := s.orderRepo.GetAll(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %w", err)
	}
	
	// Convert to response format
	orderResponses := make([]models.OrderResponse, len(orders))
	for i, order := range orders {
		orderResponses[i] = *order.ToResponse()
	}
	
	// Calculate pagination
	page := 1
	if req.Page > 0 {
		page = req.Page
	}
	
	limit := 10
	if req.Limit > 0 && req.Limit <= 100 {
		limit = req.Limit
	}
	
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	hasNext := page < totalPages
	hasPrev := page > 1
	
	pagination := models.PaginationResponse{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    hasNext,
		HasPrev:    hasPrev,
	}
	
	return &models.OrderListResponse{
		Orders:     orderResponses,
		Pagination: pagination,
	}, nil
}

func (s *OrderService) UpdateOrderStatus(ctx context.Context, orderID primitive.ObjectID, req *models.UpdateOrderStatusRequest, changedBy string) (*models.OrderResponse, error) {
	// Get current order
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	
	if order == nil {
		return nil, errors.New("order not found")
	}
	
	// Validate status transition
	if !s.isValidStatusTransition(order.Status, req.Status) {
		return nil, fmt.Errorf("invalid status transition from %s to %s", order.Status, req.Status)
	}
	
	// Update order status
	err = s.orderRepo.UpdateStatus(ctx, orderID, req.Status, req.Comment, changedBy)
	if err != nil {
		return nil, fmt.Errorf("failed to update order status: %w", err)
	}
	
	// Get updated order
	updatedOrder, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated order: %w", err)
	}
	
	return updatedOrder.ToResponse(), nil
}

func (s *OrderService) CancelOrder(ctx context.Context, orderID primitive.ObjectID, userID *primitive.ObjectID, reason string) (*models.OrderResponse, error) {
	// Get current order
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	
	if order == nil {
		return nil, errors.New("order not found")
	}
	
	// Check if user has permission to cancel this order
	if userID != nil && order.UserID != *userID {
		return nil, errors.New("access denied")
	}
	
	// Check if order can be cancelled
	if !order.CanBeCancelled() {
		return nil, fmt.Errorf("order cannot be cancelled in current status: %s", order.Status)
	}
	
	changedBy := "user"
	if userID == nil {
		changedBy = "admin"
	}
	
	// Update order status to cancelled
	req := &models.UpdateOrderStatusRequest{
		Status:  models.OrderStatusCancelled,
		Comment: reason,
	}
	
	return s.UpdateOrderStatus(ctx, orderID, req, changedBy)
}

func (s *OrderService) ProcessPayment(ctx context.Context, orderID primitive.ObjectID, transactionID string, success bool) error {
	var status models.PaymentStatus
	if success {
		status = models.PaymentStatusCompleted
	} else {
		status = models.PaymentStatusFailed
	}
	
	err := s.orderRepo.UpdatePaymentStatus(ctx, orderID, status, transactionID)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %w", err)
	}
	
	// If payment successful, update order status to confirmed
	if success {
		_, err = s.UpdateOrderStatus(ctx, orderID, &models.UpdateOrderStatusRequest{
			Status:  models.OrderStatusConfirmed,
			Comment: "Payment completed successfully",
		}, "system")
		if err != nil {
			return fmt.Errorf("failed to update order status after payment: %w", err)
		}
	}
	
	return nil
}

func (s *OrderService) calculateShippingCost(subtotal float64) float64 {
	// Simple shipping calculation
	// Free shipping over $100, otherwise $10
	if subtotal >= 100 {
		return 0
	}
	return 10
}

func (s *OrderService) calculateTax(subtotal float64) float64 {
	// Simple tax calculation - 10% tax rate
	return subtotal * 0.1
}

func (s *OrderService) updateProductStock(ctx context.Context, items []models.OrderItem) error {
	for _, item := range items {
		// In a real application, this should be done atomically
		product, err := s.productRepo.GetByID(ctx, item.ProductID)
		if err != nil {
			return fmt.Errorf("failed to get product %s: %w", item.ProductID.Hex(), err)
		}
		
		if product == nil {
			return fmt.Errorf("product %s not found", item.ProductID.Hex())
		}
		
		newStock := product.Stock - item.Quantity
		if newStock < 0 {
			newStock = 0
		}
		
		updateReq := &models.UpdateProductRequest{
			Stock: &newStock,
		}
		
		err = s.productRepo.Update(ctx, item.ProductID, updateReq)
		if err != nil {
			return fmt.Errorf("failed to update stock for product %s: %w", item.ProductID.Hex(), err)
		}
	}
	
	return nil
}

func (s *OrderService) isValidStatusTransition(current, new models.OrderStatus) bool {
	validTransitions := map[models.OrderStatus][]models.OrderStatus{
		models.OrderStatusPending: {
			models.OrderStatusConfirmed,
			models.OrderStatusCancelled,
		},
		models.OrderStatusConfirmed: {
			models.OrderStatusProcessing,
			models.OrderStatusCancelled,
		},
		models.OrderStatusProcessing: {
			models.OrderStatusShipped,
			models.OrderStatusCancelled,
		},
		models.OrderStatusShipped: {
			models.OrderStatusDelivered,
		},
		models.OrderStatusDelivered: {
			models.OrderStatusRefunded,
		},
		models.OrderStatusCancelled: {},
		models.OrderStatusRefunded:  {},
	}
	
	allowedStatuses, exists := validTransitions[current]
	if !exists {
		return false
	}
	
	for _, status := range allowedStatuses {
		if status == new {
			return true
		}
	}
	
	return false
}