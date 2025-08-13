package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusConfirmed  OrderStatus = "confirmed"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
	OrderStatusRefunded   OrderStatus = "refunded"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusCompleted PaymentStatus = "completed"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

type PaymentMethod string

const (
	PaymentMethodCard    PaymentMethod = "card"
	PaymentMethodPaypal  PaymentMethod = "paypal"
	PaymentMethodCash    PaymentMethod = "cash"
	PaymentMethodStripe  PaymentMethod = "stripe"
)

type OrderItem struct {
	ProductID   primitive.ObjectID `bson:"product_id" json:"productId" validate:"required"`
	Product     *Product           `bson:"product,omitempty" json:"product,omitempty"`
	Quantity    int                `bson:"quantity" json:"quantity" validate:"required,min=1"`
	Price       float64            `bson:"price" json:"price" validate:"required,gt=0"`
	SubTotal    float64            `bson:"sub_total" json:"subTotal"`
	ProductName string             `bson:"product_name" json:"productName"`
	ProductSKU  string             `bson:"product_sku" json:"productSku"`
}

type ShippingAddress struct {
	Street     string `bson:"street" json:"street" validate:"required"`
	City       string `bson:"city" json:"city" validate:"required"`
	State      string `bson:"state" json:"state" validate:"required"`
	PostalCode string `bson:"postal_code" json:"postalCode" validate:"required"`
	Country    string `bson:"country" json:"country" validate:"required"`
	Phone      string `bson:"phone,omitempty" json:"phone,omitempty"`
}

type PaymentInfo struct {
	Method            PaymentMethod `bson:"method" json:"method" validate:"required"`
	Status            PaymentStatus `bson:"status" json:"status"`
	TransactionID     string        `bson:"transaction_id,omitempty" json:"transactionId,omitempty"`
	PaymentGateway    string        `bson:"payment_gateway,omitempty" json:"paymentGateway,omitempty"`
	ProcessedAt       *time.Time    `bson:"processed_at,omitempty" json:"processedAt,omitempty"`
	FailureReason     string        `bson:"failure_reason,omitempty" json:"failureReason,omitempty"`
}

type OrderStatusHistory struct {
	Status    OrderStatus `bson:"status" json:"status"`
	Comment   string      `bson:"comment,omitempty" json:"comment,omitempty"`
	ChangedBy string      `bson:"changed_by,omitempty" json:"changedBy,omitempty"`
	CreatedAt time.Time   `bson:"created_at" json:"createdAt"`
}

type Order struct {
	ID              primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	OrderNumber     string               `bson:"order_number" json:"orderNumber" validate:"required"`
	UserID          primitive.ObjectID   `bson:"user_id" json:"userId" validate:"required"`
	User            *User                `bson:"user,omitempty" json:"user,omitempty"`
	Items           []OrderItem          `bson:"items" json:"items" validate:"required,min=1"`
	Status          OrderStatus          `bson:"status" json:"status"`
	PaymentInfo     PaymentInfo          `bson:"payment_info" json:"paymentInfo"`
	ShippingAddress ShippingAddress      `bson:"shipping_address" json:"shippingAddress" validate:"required"`
	SubTotal        float64              `bson:"sub_total" json:"subTotal"`
	ShippingCost    float64              `bson:"shipping_cost" json:"shippingCost"`
	TaxAmount       float64              `bson:"tax_amount" json:"taxAmount"`
	DiscountAmount  float64              `bson:"discount_amount" json:"discountAmount"`
	Total           float64              `bson:"total" json:"total"`
	Notes           string               `bson:"notes,omitempty" json:"notes,omitempty"`
	StatusHistory   []OrderStatusHistory `bson:"status_history" json:"statusHistory"`
	CreatedAt       time.Time            `bson:"created_at" json:"createdAt"`
	UpdatedAt       time.Time            `bson:"updated_at" json:"updatedAt"`
	ShippedAt       *time.Time           `bson:"shipped_at,omitempty" json:"shippedAt,omitempty"`
	DeliveredAt     *time.Time           `bson:"delivered_at,omitempty" json:"deliveredAt,omitempty"`
	CancelledAt     *time.Time           `bson:"cancelled_at,omitempty" json:"cancelledAt,omitempty"`
}

type CreateOrderRequest struct {
	ShippingAddress ShippingAddress `json:"shippingAddress" validate:"required"`
	PaymentMethod   PaymentMethod   `json:"paymentMethod" validate:"required"`
	Notes           string          `json:"notes,omitempty"`
}

type UpdateOrderStatusRequest struct {
	Status  OrderStatus `json:"status" validate:"required"`
	Comment string      `json:"comment,omitempty"`
}

type OrderListRequest struct {
	Page      int         `query:"page" validate:"omitempty,min=1"`
	Limit     int         `query:"limit" validate:"omitempty,min=1,max=100"`
	Status    OrderStatus `query:"status"`
	StartDate string      `query:"startDate"`
	EndDate   string      `query:"endDate"`
	SortBy    string      `query:"sortBy" validate:"omitempty,oneof=createdAt total orderNumber"`
	SortOrder string      `query:"sortOrder" validate:"omitempty,oneof=asc desc"`
}

type OrderResponse struct {
	ID              primitive.ObjectID   `json:"id"`
	OrderNumber     string               `json:"orderNumber"`
	Status          OrderStatus          `json:"status"`
	PaymentInfo     PaymentInfo          `json:"paymentInfo"`
	ShippingAddress ShippingAddress      `json:"shippingAddress"`
	Items           []OrderItem          `json:"items"`
	SubTotal        float64              `json:"subTotal"`
	ShippingCost    float64              `json:"shippingCost"`
	TaxAmount       float64              `json:"taxAmount"`
	DiscountAmount  float64              `json:"discountAmount"`
	Total           float64              `json:"total"`
	Notes           string               `json:"notes,omitempty"`
	StatusHistory   []OrderStatusHistory `json:"statusHistory"`
	CreatedAt       time.Time            `json:"createdAt"`
	UpdatedAt       time.Time            `json:"updatedAt"`
	ShippedAt       *time.Time           `json:"shippedAt,omitempty"`
	DeliveredAt     *time.Time           `json:"deliveredAt,omitempty"`
	CancelledAt     *time.Time           `json:"cancelledAt,omitempty"`
}

type OrderListResponse struct {
	Orders     []OrderResponse    `json:"orders"`
	Pagination PaginationResponse `json:"pagination"`
}

func (o *Order) CalculateTotal() {
	subTotal := 0.0
	for i := range o.Items {
		o.Items[i].SubTotal = o.Items[i].Price * float64(o.Items[i].Quantity)
		subTotal += o.Items[i].SubTotal
	}
	o.SubTotal = subTotal
	o.Total = o.SubTotal + o.ShippingCost + o.TaxAmount - o.DiscountAmount
}

func (o *Order) AddStatusHistory(status OrderStatus, comment, changedBy string) {
	history := OrderStatusHistory{
		Status:    status,
		Comment:   comment,
		ChangedBy: changedBy,
		CreatedAt: time.Now(),
	}
	o.StatusHistory = append(o.StatusHistory, history)
	o.Status = status
	o.UpdatedAt = time.Now()

	switch status {
	case OrderStatusShipped:
		now := time.Now()
		o.ShippedAt = &now
	case OrderStatusDelivered:
		now := time.Now()
		o.DeliveredAt = &now
	case OrderStatusCancelled:
		now := time.Now()
		o.CancelledAt = &now
	}
}

func (o *Order) ToResponse() *OrderResponse {
	return &OrderResponse{
		ID:              o.ID,
		OrderNumber:     o.OrderNumber,
		Status:          o.Status,
		PaymentInfo:     o.PaymentInfo,
		ShippingAddress: o.ShippingAddress,
		Items:           o.Items,
		SubTotal:        o.SubTotal,
		ShippingCost:    o.ShippingCost,
		TaxAmount:       o.TaxAmount,
		DiscountAmount:  o.DiscountAmount,
		Total:           o.Total,
		Notes:           o.Notes,
		StatusHistory:   o.StatusHistory,
		CreatedAt:       o.CreatedAt,
		UpdatedAt:       o.UpdatedAt,
		ShippedAt:       o.ShippedAt,
		DeliveredAt:     o.DeliveredAt,
		CancelledAt:     o.CancelledAt,
	}
}

func (o *Order) CanBeCancelled() bool {
	return o.Status == OrderStatusPending || o.Status == OrderStatusConfirmed
}

func (o *Order) CanBeRefunded() bool {
	return o.Status == OrderStatusDelivered && o.PaymentInfo.Status == PaymentStatusCompleted
}