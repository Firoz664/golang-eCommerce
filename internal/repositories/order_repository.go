package repositories

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"golang-ecomm/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type OrderRepository struct {
	collection *mongo.Collection
}

func NewOrderRepository(db *mongo.Database) *OrderRepository {
	return &OrderRepository{
		collection: db.Collection("orders"),
	}
}

func (r *OrderRepository) Create(ctx context.Context, order *models.Order) error {
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()
	order.OrderNumber = r.generateOrderNumber()
	
	result, err := r.collection.InsertOne(ctx, order)
	if err != nil {
		return err
	}
	
	order.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *OrderRepository) GetByID(ctx context.Context, orderID primitive.ObjectID) (*models.Order, error) {
	var order models.Order
	err := r.collection.FindOne(ctx, bson.M{"_id": orderID}).Decode(&order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

func (r *OrderRepository) GetByOrderNumber(ctx context.Context, orderNumber string) (*models.Order, error) {
	var order models.Order
	err := r.collection.FindOne(ctx, bson.M{"order_number": orderNumber}).Decode(&order)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

func (r *OrderRepository) GetByUserID(ctx context.Context, userID primitive.ObjectID, req *models.OrderListRequest) ([]models.Order, int64, error) {
	filter := bson.M{"user_id": userID}
	
	// Add status filter if provided
	if req.Status != "" {
		filter["status"] = req.Status
	}
	
	// Add date range filter if provided
	if req.StartDate != "" || req.EndDate != "" {
		dateFilter := bson.M{}
		if req.StartDate != "" {
			startDate, err := time.Parse("2006-01-02", req.StartDate)
			if err == nil {
				dateFilter["$gte"] = startDate
			}
		}
		if req.EndDate != "" {
			endDate, err := time.Parse("2006-01-02", req.EndDate)
			if err == nil {
				endDate = endDate.Add(24 * time.Hour - time.Nanosecond)
				dateFilter["$lte"] = endDate
			}
		}
		if len(dateFilter) > 0 {
			filter["created_at"] = dateFilter
		}
	}
	
	// Count total documents
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	
	// Build sort
	sortField := "created_at"
	if req.SortBy != "" {
		switch req.SortBy {
		case "createdAt":
			sortField = "created_at"
		case "total":
			sortField = "total"
		case "orderNumber":
			sortField = "order_number"
		default:
			sortField = "created_at"
		}
	}
	
	sortOrder := -1 // desc by default
	if req.SortOrder == "asc" {
		sortOrder = 1
	}
	
	// Set default pagination
	page := 1
	if req.Page > 0 {
		page = req.Page
	}
	
	limit := 10
	if req.Limit > 0 && req.Limit <= 100 {
		limit = req.Limit
	}
	
	skip := (page - 1) * limit
	
	// Find with pagination and sort
	opts := options.Find().
		SetSort(bson.D{{Key: sortField, Value: sortOrder}}).
		SetSkip(int64(skip)).
		SetLimit(int64(limit))
	
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	
	var orders []models.Order
	if err = cursor.All(ctx, &orders); err != nil {
		return nil, 0, err
	}
	
	return orders, total, nil
}

func (r *OrderRepository) GetAll(ctx context.Context, req *models.OrderListRequest) ([]models.Order, int64, error) {
	filter := bson.M{}
	
	// Add status filter if provided
	if req.Status != "" {
		filter["status"] = req.Status
	}
	
	// Add date range filter if provided
	if req.StartDate != "" || req.EndDate != "" {
		dateFilter := bson.M{}
		if req.StartDate != "" {
			startDate, err := time.Parse("2006-01-02", req.StartDate)
			if err == nil {
				dateFilter["$gte"] = startDate
			}
		}
		if req.EndDate != "" {
			endDate, err := time.Parse("2006-01-02", req.EndDate)
			if err == nil {
				endDate = endDate.Add(24 * time.Hour - time.Nanosecond)
				dateFilter["$lte"] = endDate
			}
		}
		if len(dateFilter) > 0 {
			filter["created_at"] = dateFilter
		}
	}
	
	// Count total documents
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	
	// Build sort
	sortField := "created_at"
	if req.SortBy != "" {
		switch req.SortBy {
		case "createdAt":
			sortField = "created_at"
		case "total":
			sortField = "total"
		case "orderNumber":
			sortField = "order_number"
		default:
			sortField = "created_at"
		}
	}
	
	sortOrder := -1 // desc by default
	if req.SortOrder == "asc" {
		sortOrder = 1
	}
	
	// Set default pagination
	page := 1
	if req.Page > 0 {
		page = req.Page
	}
	
	limit := 10
	if req.Limit > 0 && req.Limit <= 100 {
		limit = req.Limit
	}
	
	skip := (page - 1) * limit
	
	// Find with pagination and sort
	opts := options.Find().
		SetSort(bson.D{{Key: sortField, Value: sortOrder}}).
		SetSkip(int64(skip)).
		SetLimit(int64(limit))
	
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	
	var orders []models.Order
	if err = cursor.All(ctx, &orders); err != nil {
		return nil, 0, err
	}
	
	return orders, total, nil
}

func (r *OrderRepository) Update(ctx context.Context, order *models.Order) error {
	order.UpdatedAt = time.Now()
	
	filter := bson.M{"_id": order.ID}
	update := bson.M{"$set": order}
	
	_, err := r.collection.UpdateOne(ctx, filter, update)
	return err
}

func (r *OrderRepository) UpdateStatus(ctx context.Context, orderID primitive.ObjectID, status models.OrderStatus, comment, changedBy string) error {
	now := time.Now()
	
	statusHistory := models.OrderStatusHistory{
		Status:    status,
		Comment:   comment,
		ChangedBy: changedBy,
		CreatedAt: now,
	}
	
	update := bson.M{
		"$set": bson.M{
			"status":     status,
			"updated_at": now,
		},
		"$push": bson.M{
			"status_history": statusHistory,
		},
	}
	
	// Add specific timestamp fields based on status
	switch status {
	case models.OrderStatusShipped:
		update["$set"].(bson.M)["shipped_at"] = now
	case models.OrderStatusDelivered:
		update["$set"].(bson.M)["delivered_at"] = now
	case models.OrderStatusCancelled:
		update["$set"].(bson.M)["cancelled_at"] = now
	}
	
	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": orderID}, update)
	return err
}

func (r *OrderRepository) UpdatePaymentStatus(ctx context.Context, orderID primitive.ObjectID, paymentStatus models.PaymentStatus, transactionID string) error {
	update := bson.M{
		"$set": bson.M{
			"payment_info.status":         paymentStatus,
			"payment_info.transaction_id": transactionID,
			"updated_at":                  time.Now(),
		},
	}
	
	if paymentStatus == models.PaymentStatusCompleted {
		update["$set"].(bson.M)["payment_info.processed_at"] = time.Now()
	}
	
	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": orderID}, update)
	return err
}

func (r *OrderRepository) GetOrdersWithProducts(ctx context.Context, userID primitive.ObjectID, req *models.OrderListRequest) ([]models.Order, int64, error) {
	matchStage := bson.M{"$match": bson.M{"user_id": userID}}
	
	// Add status filter if provided
	if req.Status != "" {
		matchStage["$match"].(bson.M)["status"] = req.Status
	}
	
	// Add date range filter if provided
	if req.StartDate != "" || req.EndDate != "" {
		dateFilter := bson.M{}
		if req.StartDate != "" {
			startDate, err := time.Parse("2006-01-02", req.StartDate)
			if err == nil {
				dateFilter["$gte"] = startDate
			}
		}
		if req.EndDate != "" {
			endDate, err := time.Parse("2006-01-02", req.EndDate)
			if err == nil {
				endDate = endDate.Add(24 * time.Hour - time.Nanosecond)
				dateFilter["$lte"] = endDate
			}
		}
		if len(dateFilter) > 0 {
			matchStage["$match"].(bson.M)["created_at"] = dateFilter
		}
	}
	
	// Count pipeline
	countPipeline := []bson.M{
		matchStage,
		{"$count": "total"},
	}
	
	countCursor, err := r.collection.Aggregate(ctx, countPipeline)
	if err != nil {
		return nil, 0, err
	}
	defer countCursor.Close(ctx)
	
	var countResult []bson.M
	if err = countCursor.All(ctx, &countResult); err != nil {
		return nil, 0, err
	}
	
	var total int64
	if len(countResult) > 0 {
		if t, ok := countResult[0]["total"].(int32); ok {
			total = int64(t)
		}
	}
	
	// Build sort
	sortField := "created_at"
	if req.SortBy != "" {
		switch req.SortBy {
		case "createdAt":
			sortField = "created_at"
		case "total":
			sortField = "total"
		case "orderNumber":
			sortField = "order_number"
		default:
			sortField = "created_at"
		}
	}
	
	sortOrder := -1 // desc by default
	if req.SortOrder == "asc" {
		sortOrder = 1
	}
	
	// Set default pagination
	page := 1
	if req.Page > 0 {
		page = req.Page
	}
	
	limit := 10
	if req.Limit > 0 && req.Limit <= 100 {
		limit = req.Limit
	}
	
	skip := (page - 1) * limit
	
	// Main pipeline with product lookup
	pipeline := []bson.M{
		matchStage,
		{"$lookup": bson.M{
			"from":         "products",
			"localField":   "items.product_id",
			"foreignField": "_id",
			"as":           "productDetails",
		}},
		{"$addFields": bson.M{
			"items": bson.M{
				"$map": bson.M{
					"input": "$items",
					"as":    "item",
					"in": bson.M{
						"product_id":   "$$item.product_id",
						"quantity":     "$$item.quantity",
						"price":        "$$item.price",
						"sub_total":    "$$item.sub_total",
						"product_name": "$$item.product_name",
						"product_sku":  "$$item.product_sku",
						"product": bson.M{
							"$arrayElemAt": []interface{}{
								bson.M{
									"$filter": bson.M{
										"input": "$productDetails",
										"cond":  bson.M{"$eq": []interface{}{"$$this._id", "$$item.product_id"}},
									},
								},
								0,
							},
						},
					},
				},
			},
		}},
		{"$project": bson.M{
			"productDetails": 0,
		}},
		{"$sort": bson.M{sortField: sortOrder}},
		{"$skip": skip},
		{"$limit": limit},
	}
	
	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	
	var orders []models.Order
	if err = cursor.All(ctx, &orders); err != nil {
		return nil, 0, err
	}
	
	return orders, total, nil
}

func (r *OrderRepository) generateOrderNumber() string {
	timestamp := time.Now().Unix()
	random := rand.Intn(9999)
	return fmt.Sprintf("ORD-%d-%04d", timestamp, random)
}