package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang-ecomm/internal/models"
	"golang-ecomm/internal/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CartService struct {
	cartRepo    *repositories.CartRepository
	productRepo repositories.ProductRepository
}

func NewCartService(cartRepo *repositories.CartRepository, productRepo repositories.ProductRepository) *CartService {
	return &CartService{
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

func (s *CartService) GetCart(ctx context.Context, userID primitive.ObjectID) (*models.CartResponse, error) {
	cart, err := s.cartRepo.GetCartWithProducts(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}
	
	if cart == nil {
		// Return empty cart if not found
		return &models.CartResponse{
			Items:     []models.CartItem{},
			Total:     0,
			ItemCount: 0,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}, nil
	}
	
	return cart.ToResponse(), nil
}

func (s *CartService) AddToCart(ctx context.Context, userID primitive.ObjectID, req *models.AddToCartRequest) (*models.CartResponse, error) {
	// Validate product exists and is active
	product, err := s.productRepo.GetByID(ctx, req.ProductID)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}
	
	if product == nil {
		return nil, errors.New("product not found")
	}
	
	if !product.IsActive {
		return nil, errors.New("product is not active")
	}
	
	// Check stock availability
	if product.Stock < req.Quantity {
		return nil, fmt.Errorf("insufficient stock. Available: %d, requested: %d", product.Stock, req.Quantity)
	}
	
	// Get or create cart
	cart, err := s.cartRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}
	
	if cart == nil {
		// Create new cart
		cart = &models.Cart{
			UserID:    userID,
			Items:     []models.CartItem{},
			Total:     0,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		
		err = s.cartRepo.Create(ctx, cart)
		if err != nil {
			return nil, fmt.Errorf("failed to create cart: %w", err)
		}
	}
	
	// Add item to cart
	err = s.cartRepo.AddItem(ctx, userID, req.ProductID, req.Quantity, product.Price)
	if err != nil {
		return nil, fmt.Errorf("failed to add item to cart: %w", err)
	}
	
	// Return updated cart
	return s.GetCart(ctx, userID)
}

func (s *CartService) UpdateCartItem(ctx context.Context, userID, productID primitive.ObjectID, req *models.UpdateCartItemRequest) (*models.CartResponse, error) {
	// Validate product exists
	product, err := s.productRepo.GetByID(ctx, productID)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}
	
	if product == nil {
		return nil, errors.New("product not found")
	}
	
	// Check stock availability
	if product.Stock < req.Quantity {
		return nil, fmt.Errorf("insufficient stock. Available: %d, requested: %d", product.Stock, req.Quantity)
	}
	
	// Update cart item
	err = s.cartRepo.UpdateItemQuantity(ctx, userID, productID, req.Quantity)
	if err != nil {
		return nil, fmt.Errorf("failed to update cart item: %w", err)
	}
	
	// Return updated cart
	return s.GetCart(ctx, userID)
}

func (s *CartService) RemoveFromCart(ctx context.Context, userID, productID primitive.ObjectID) (*models.CartResponse, error) {
	err := s.cartRepo.RemoveItem(ctx, userID, productID)
	if err != nil {
		return nil, fmt.Errorf("failed to remove item from cart: %w", err)
	}
	
	// Return updated cart
	return s.GetCart(ctx, userID)
}

func (s *CartService) ClearCart(ctx context.Context, userID primitive.ObjectID) error {
	err := s.cartRepo.ClearCart(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to clear cart: %w", err)
	}
	
	return nil
}

func (s *CartService) ValidateCartForCheckout(ctx context.Context, userID primitive.ObjectID) (*models.Cart, error) {
	cart, err := s.cartRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}
	
	if cart == nil || len(cart.Items) == 0 {
		return nil, errors.New("cart is empty")
	}
	
	// Validate each item
	for i, item := range cart.Items {
		product, err := s.productRepo.GetByID(ctx, item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("failed to get product %s: %w", item.ProductID.Hex(), err)
		}
		
		if product == nil {
			return nil, fmt.Errorf("product %s not found", item.ProductID.Hex())
		}
		
		if !product.IsActive {
			return nil, fmt.Errorf("product %s is no longer active", product.Name)
		}
		
		if product.Stock < item.Quantity {
			return nil, fmt.Errorf("insufficient stock for product %s. Available: %d, requested: %d", 
				product.Name, product.Stock, item.Quantity)
		}
		
		// Update cart item with current product info
		cart.Items[i].Product = product
		cart.Items[i].Price = product.Price
		cart.Items[i].SubTotal = product.Price * float64(item.Quantity)
	}
	
	// Recalculate total
	cart.CalculateTotal()
	
	return cart, nil
}

func (s *CartService) GetItemCount(ctx context.Context, userID primitive.ObjectID) (int, error) {
	cart, err := s.cartRepo.GetByUserID(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("failed to get cart: %w", err)
	}
	
	if cart == nil {
		return 0, nil
	}
	
	return cart.GetItemCount(), nil
}