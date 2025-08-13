package repositories

import (
	"context"
	"fmt"
	"golang-ecomm/internal/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ProductRepository interface {
	Create(ctx context.Context, product *models.Product) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*models.Product, error)
	GetBySKU(ctx context.Context, sku string) (*models.Product, error)
	List(ctx context.Context, filter bson.M, opts *options.FindOptions) ([]models.Product, int64, error)
	Update(ctx context.Context, id primitive.ObjectID, req *models.UpdateProductRequest) error
	UpdateRaw(ctx context.Context, id primitive.ObjectID, update bson.M) error
	Delete(ctx context.Context, id primitive.ObjectID) error
	UpdateStock(ctx context.Context, id primitive.ObjectID, stock int) error
}

type productRepository struct {
	collection *mongo.Collection
}

func NewProductRepository(db *mongo.Database) ProductRepository {
	return &productRepository{
		collection: db.Collection("products"),
	}
}

func (r *productRepository) Create(ctx context.Context, product *models.Product) error {
	product.CreatedAt = time.Now()
	product.UpdatedAt = time.Now()
	product.IsActive = true
	
	result, err := r.collection.InsertOne(ctx, product)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return fmt.Errorf("product with SKU already exists")
		}
		return err
	}
	
	product.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *productRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.Product, error) {
	var product models.Product
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&product)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("product not found")
		}
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) GetBySKU(ctx context.Context, sku string) (*models.Product, error) {
	var product models.Product
	err := r.collection.FindOne(ctx, bson.M{"sku": sku}).Decode(&product)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("product not found")
		}
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) List(ctx context.Context, filter bson.M, opts *options.FindOptions) ([]models.Product, int64, error) {
	var products []models.Product
	
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)
	
	if err = cursor.All(ctx, &products); err != nil {
		return nil, 0, err
	}
	
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	
	return products, total, nil
}

func (r *productRepository) Update(ctx context.Context, id primitive.ObjectID, req *models.UpdateProductRequest) error {
	update := bson.M{"updated_at": time.Now()}
	
	if req.Name != "" {
		update["name"] = req.Name
	}
	if req.Description != "" {
		update["description"] = req.Description
	}
	if req.Price != nil {
		update["price"] = *req.Price
	}
	if req.Category != "" {
		update["category"] = req.Category
	}
	if req.Brand != "" {
		update["brand"] = req.Brand
	}
	if req.Stock != nil {
		update["stock"] = *req.Stock
	}
	if req.Images != nil {
		update["images"] = req.Images
	}
	if req.Tags != nil {
		update["tags"] = req.Tags
	}
	if req.IsActive != nil {
		update["is_active"] = *req.IsActive
	}
	
	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": update})
	if err != nil {
		return err
	}
	
	if result.MatchedCount == 0 {
		return fmt.Errorf("product not found")
	}
	
	return nil
}

func (r *productRepository) UpdateRaw(ctx context.Context, id primitive.ObjectID, update bson.M) error {
	update["updated_at"] = time.Now()
	
	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": update})
	if err != nil {
		return err
	}
	
	if result.MatchedCount == 0 {
		return fmt.Errorf("product not found")
	}
	
	return nil
}

func (r *productRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	
	if result.DeletedCount == 0 {
		return fmt.Errorf("product not found")
	}
	
	return nil
}

func (r *productRepository) UpdateStock(ctx context.Context, id primitive.ObjectID, stock int) error {
	update := bson.M{
		"stock":      stock,
		"updated_at": time.Now(),
	}
	
	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": update})
	if err != nil {
		return err
	}
	
	if result.MatchedCount == 0 {
		return fmt.Errorf("product not found")
	}
	
	return nil
}