package repositories

import (
	"context"
	"time"

	"golang-ecomm/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CartRepository struct {
	collection *mongo.Collection
}

func NewCartRepository(db *mongo.Database) *CartRepository {
	return &CartRepository{
		collection: db.Collection("carts"),
	}
}

func (r *CartRepository) GetByUserID(ctx context.Context, userID primitive.ObjectID) (*models.Cart, error) {
	var cart models.Cart
	err := r.collection.FindOne(ctx, bson.M{"user_id": userID}).Decode(&cart)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &cart, nil
}

func (r *CartRepository) Create(ctx context.Context, cart *models.Cart) error {
	cart.CreatedAt = time.Now()
	cart.UpdatedAt = time.Now()
	
	result, err := r.collection.InsertOne(ctx, cart)
	if err != nil {
		return err
	}
	
	cart.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *CartRepository) Update(ctx context.Context, cart *models.Cart) error {
	cart.UpdatedAt = time.Now()
	
	filter := bson.M{"_id": cart.ID}
	update := bson.M{"$set": cart}
	
	_, err := r.collection.UpdateOne(ctx, filter, update)
	return err
}

func (r *CartRepository) Delete(ctx context.Context, userID primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"user_id": userID})
	return err
}

func (r *CartRepository) AddItem(ctx context.Context, userID, productID primitive.ObjectID, quantity int, price float64) error {
	now := time.Now()
	
	// Try to update existing item
	filter := bson.M{
		"user_id": userID,
		"items.product_id": productID,
	}
	
	update := bson.M{
		"$inc": bson.M{"items.$.quantity": quantity},
		"$set": bson.M{
			"items.$.sub_total": bson.M{"$multiply": []interface{}{"$items.$.price", bson.M{"$add": []interface{}{"$items.$.quantity", quantity}}}},
			"updated_at": now,
		},
	}
	
	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	
	// If no existing item found, add new item
	if result.MatchedCount == 0 {
		newItem := models.CartItem{
			ProductID: productID,
			Quantity:  quantity,
			Price:     price,
			SubTotal:  price * float64(quantity),
			AddedAt:   now,
		}
		
		filter := bson.M{"user_id": userID}
		update := bson.M{
			"$push": bson.M{"items": newItem},
			"$set":  bson.M{"updated_at": now},
		}
		
		_, err = r.collection.UpdateOne(ctx, filter, update, options.Update().SetUpsert(true))
		if err != nil {
			return err
		}
	}
	
	return r.recalculateTotal(ctx, userID)
}

func (r *CartRepository) UpdateItemQuantity(ctx context.Context, userID, productID primitive.ObjectID, quantity int) error {
	filter := bson.M{
		"user_id": userID,
		"items.product_id": productID,
	}
	
	update := bson.M{
		"$set": bson.M{
			"items.$.quantity": quantity,
			"items.$.sub_total": bson.M{"$multiply": []interface{}{"$items.$.price", quantity}},
			"updated_at": time.Now(),
		},
	}
	
	_, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	
	return r.recalculateTotal(ctx, userID)
}

func (r *CartRepository) RemoveItem(ctx context.Context, userID, productID primitive.ObjectID) error {
	filter := bson.M{"user_id": userID}
	update := bson.M{
		"$pull": bson.M{"items": bson.M{"product_id": productID}},
		"$set":  bson.M{"updated_at": time.Now()},
	}
	
	_, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	
	return r.recalculateTotal(ctx, userID)
}

func (r *CartRepository) ClearCart(ctx context.Context, userID primitive.ObjectID) error {
	filter := bson.M{"user_id": userID}
	update := bson.M{
		"$set": bson.M{
			"items": []models.CartItem{},
			"total": 0,
			"updated_at": time.Now(),
		},
	}
	
	_, err := r.collection.UpdateOne(ctx, filter, update)
	return err
}

func (r *CartRepository) recalculateTotal(ctx context.Context, userID primitive.ObjectID) error {
	pipeline := []bson.M{
		{"$match": bson.M{"user_id": userID}},
		{"$addFields": bson.M{
			"total": bson.M{
				"$sum": "$items.sub_total",
			},
		}},
		{"$merge": bson.M{
			"into": "carts",
			"whenMatched": "replace",
		}},
	}
	
	_, err := r.collection.Aggregate(ctx, pipeline)
	return err
}

func (r *CartRepository) GetCartWithProducts(ctx context.Context, userID primitive.ObjectID) (*models.Cart, error) {
	pipeline := []bson.M{
		{"$match": bson.M{"user_id": userID}},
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
						"product_id": "$$item.product_id",
						"quantity":   "$$item.quantity",
						"price":      "$$item.price",
						"sub_total":  "$$item.sub_total",
						"added_at":   "$$item.added_at",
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
	}
	
	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	
	var carts []models.Cart
	if err = cursor.All(ctx, &carts); err != nil {
		return nil, err
	}
	
	if len(carts) == 0 {
		return nil, nil
	}
	
	return &carts[0], nil
}