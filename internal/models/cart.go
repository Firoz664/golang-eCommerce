package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type CartItem struct {
	ProductID primitive.ObjectID `bson:"product_id" json:"productId" validate:"required"`
	Product   *Product           `bson:"product,omitempty" json:"product,omitempty"`
	Quantity  int                `bson:"quantity" json:"quantity" validate:"required,min=1"`
	Price     float64            `bson:"price" json:"price" validate:"required,gt=0"`
	SubTotal  float64            `bson:"sub_total" json:"subTotal"`
	AddedAt   time.Time          `bson:"added_at" json:"addedAt"`
}

type Cart struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID `bson:"user_id" json:"userId" validate:"required"`
	Items     []CartItem         `bson:"items" json:"items"`
	Total     float64            `bson:"total" json:"total"`
	CreatedAt time.Time          `bson:"created_at" json:"createdAt"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updatedAt"`
}

type AddToCartRequest struct {
	ProductID primitive.ObjectID `json:"productId" validate:"required"`
	Quantity  int                `json:"quantity" validate:"required,min=1"`
}

type UpdateCartItemRequest struct {
	Quantity int `json:"quantity" validate:"required,min=1"`
}

type CartResponse struct {
	ID        primitive.ObjectID `json:"id"`
	Items     []CartItem         `json:"items"`
	Total     float64            `json:"total"`
	ItemCount int                `json:"itemCount"`
	CreatedAt time.Time          `json:"createdAt"`
	UpdatedAt time.Time          `json:"updatedAt"`
}

func (c *Cart) CalculateTotal() {
	total := 0.0
	for i := range c.Items {
		c.Items[i].SubTotal = c.Items[i].Price * float64(c.Items[i].Quantity)
		total += c.Items[i].SubTotal
	}
	c.Total = total
}

func (c *Cart) GetItemCount() int {
	count := 0
	for _, item := range c.Items {
		count += item.Quantity
	}
	return count
}

func (c *Cart) ToResponse() *CartResponse {
	return &CartResponse{
		ID:        c.ID,
		Items:     c.Items,
		Total:     c.Total,
		ItemCount: c.GetItemCount(),
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}