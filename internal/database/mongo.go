package database

import (
	"context"
	"fmt"
	"golang-ecomm/internal/config"
	"golang-ecomm/internal/utils"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.uber.org/zap"
)

type MongoDB struct {
	Client   *mongo.Client
	Database *mongo.Database
}

func NewMongoDB(cfg *config.Config) (*MongoDB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(cfg.Database.URI)
	
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	database := client.Database(cfg.Database.DBName)
	
	utils.Info("Successfully connected to MongoDB", 
		zap.String("database", cfg.Database.DBName))

	mongoDB := &MongoDB{
		Client:   client,
		Database: database,
	}

	if err := mongoDB.createIndexes(ctx); err != nil {
		return nil, fmt.Errorf("failed to create indexes: %w", err)
	}

	return mongoDB, nil
}

func (m *MongoDB) createIndexes(ctx context.Context) error {
	usersCollection := m.Database.Collection("users")
	
	userIndexes := []mongo.IndexModel{
		{
			Keys:    map[string]int{"email": 1},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: map[string]int{"created_at": 1},
		},
	}
	
	_, err := usersCollection.Indexes().CreateMany(ctx, userIndexes)
	if err != nil {
		return fmt.Errorf("failed to create user indexes: %w", err)
	}

	productsCollection := m.Database.Collection("products")
	
	productIndexes := []mongo.IndexModel{
		{
			Keys:    map[string]int{"sku": 1},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{
				{"name", "text"},
				{"description", "text"}, 
				{"category", "text"},
				{"brand", "text"},
			},
		},
		{
			Keys: map[string]int{"category": 1},
		},
		{
			Keys: map[string]int{"brand": 1},
		},
		{
			Keys: map[string]int{"price": 1},
		},
		{
			Keys: map[string]int{"is_active": 1},
		},
		{
			Keys: map[string]int{"created_at": -1},
		},
	}
	
	_, err = productsCollection.Indexes().CreateMany(ctx, productIndexes)
	if err != nil {
		return fmt.Errorf("failed to create product indexes: %w", err)
	}

	refreshTokensCollection := m.Database.Collection("refresh_tokens")
	
	refreshTokenIndexes := []mongo.IndexModel{
		{
			Keys:    map[string]int{"token": 1},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: map[string]int{"user_id": 1},
		},
		{
			Keys:    map[string]int{"expires_at": 1},
			Options: options.Index().SetExpireAfterSeconds(0),
		},
	}
	
	_, err = refreshTokensCollection.Indexes().CreateMany(ctx, refreshTokenIndexes)
	if err != nil {
		return fmt.Errorf("failed to create refresh token indexes: %w", err)
	}

	otpCollection := m.Database.Collection("otps")
	
	otpIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{{"email", 1}, {"type", 1}},
		},
		{
			Keys: bson.D{{"code", 1}},
		},
		{
			Keys: bson.D{{"user_id", 1}},
		},
		{
			Keys:    bson.D{{"expires_at", 1}},
			Options: options.Index().SetExpireAfterSeconds(0),
		},
		{
			Keys: bson.D{{"created_at", -1}},
		},
	}
	
	_, err = otpCollection.Indexes().CreateMany(ctx, otpIndexes)
	if err != nil {
		return fmt.Errorf("failed to create OTP indexes: %w", err)
	}

	mfaCollection := m.Database.Collection("mfa")
	
	mfaIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{{"user_id", 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{"is_enabled", 1}},
		},
		{
			Keys: bson.D{{"created_at", -1}},
		},
	}
	
	_, err = mfaCollection.Indexes().CreateMany(ctx, mfaIndexes)
	if err != nil {
		return fmt.Errorf("failed to create MFA indexes: %w", err)
	}

	backupCodesCollection := m.Database.Collection("backup_codes")
	
	backupCodeIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{{"user_id", 1}},
		},
		{
			Keys: bson.D{{"code", 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{"is_used", 1}},
		},
	}
	
	_, err = backupCodesCollection.Indexes().CreateMany(ctx, backupCodeIndexes)
	if err != nil {
		return fmt.Errorf("failed to create backup codes indexes: %w", err)
	}

	// Cart collection indexes
	cartsCollection := m.Database.Collection("carts")
	
	cartIndexes := []mongo.IndexModel{
		{
			Keys:    map[string]int{"user_id": 1},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: map[string]int{"items.product_id": 1},
		},
		{
			Keys: map[string]int{"updated_at": -1},
		},
	}
	
	_, err = cartsCollection.Indexes().CreateMany(ctx, cartIndexes)
	if err != nil {
		return fmt.Errorf("failed to create cart indexes: %w", err)
	}

	// Orders collection indexes
	ordersCollection := m.Database.Collection("orders")
	
	orderIndexes := []mongo.IndexModel{
		{
			Keys:    map[string]int{"order_number": 1},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: map[string]int{"user_id": 1},
		},
		{
			Keys: map[string]int{"status": 1},
		},
		{
			Keys: map[string]int{"payment_info.status": 1},
		},
		{
			Keys: map[string]int{"created_at": -1},
		},
		{
			Keys: map[string]int{"updated_at": -1},
		},
		{
			Keys: bson.D{
				{"user_id", 1},
				{"status", 1},
			},
		},
		{
			Keys: bson.D{
				{"user_id", 1},
				{"created_at", -1},
			},
		},
		{
			Keys: map[string]int{"items.product_id": 1},
		},
	}
	
	_, err = ordersCollection.Indexes().CreateMany(ctx, orderIndexes)
	if err != nil {
		return fmt.Errorf("failed to create order indexes: %w", err)
	}

	utils.Info("Successfully created database indexes")
	return nil
}

func (m *MongoDB) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	return m.Client.Disconnect(ctx)
}

func (m *MongoDB) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	return m.Client.Ping(ctx, readpref.Primary())
}