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

type OTPRepository interface {
	Create(ctx context.Context, otp *models.OTP) error
	GetByEmailAndType(ctx context.Context, email string, otpType models.OTPType) (*models.OTP, error)
	GetValidByEmailAndCode(ctx context.Context, email, code string, otpType models.OTPType) (*models.OTP, error)
	MarkAsUsed(ctx context.Context, id primitive.ObjectID) error
	DeleteExpired(ctx context.Context) error
	InvalidateByEmailAndType(ctx context.Context, email string, otpType models.OTPType) error
}

type otpRepository struct {
	collection *mongo.Collection
}

func NewOTPRepository(db *mongo.Database) OTPRepository {
	return &otpRepository{
		collection: db.Collection("otps"),
	}
}

func (r *otpRepository) Create(ctx context.Context, otp *models.OTP) error {
	otp.ID = primitive.NewObjectID()
	otp.CreatedAt = time.Now()
	otp.IsUsed = false
	
	_, err := r.collection.InsertOne(ctx, otp)
	if err != nil {
		return fmt.Errorf("failed to create OTP: %w", err)
	}
	
	return nil
}

func (r *otpRepository) GetByEmailAndType(ctx context.Context, email string, otpType models.OTPType) (*models.OTP, error) {
	filter := bson.M{
		"email":      email,
		"type":       otpType,
		"is_used":    false,
		"expires_at": bson.M{"$gt": time.Now()},
	}
	
	opts := options.FindOne().SetSort(bson.D{{"created_at", -1}})
	
	var otp models.OTP
	err := r.collection.FindOne(ctx, filter, opts).Decode(&otp)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("no valid OTP found")
		}
		return nil, fmt.Errorf("failed to get OTP: %w", err)
	}
	
	return &otp, nil
}

func (r *otpRepository) GetValidByEmailAndCode(ctx context.Context, email, code string, otpType models.OTPType) (*models.OTP, error) {
	filter := bson.M{
		"email":      email,
		"code":       code,
		"type":       otpType,
		"is_used":    false,
		"expires_at": bson.M{"$gt": time.Now()},
	}
	
	var otp models.OTP
	err := r.collection.FindOne(ctx, filter).Decode(&otp)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("invalid or expired OTP")
		}
		return nil, fmt.Errorf("failed to get OTP: %w", err)
	}
	
	return &otp, nil
}

func (r *otpRepository) MarkAsUsed(ctx context.Context, id primitive.ObjectID) error {
	filter := bson.M{"_id": id}
	update := bson.M{
		"$set": bson.M{
			"is_used": true,
			"used_at": time.Now(),
		},
	}
	
	_, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to mark OTP as used: %w", err)
	}
	
	return nil
}

func (r *otpRepository) DeleteExpired(ctx context.Context) error {
	filter := bson.M{
		"expires_at": bson.M{"$lt": time.Now()},
	}
	
	_, err := r.collection.DeleteMany(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to delete expired OTPs: %w", err)
	}
	
	return nil
}

func (r *otpRepository) InvalidateByEmailAndType(ctx context.Context, email string, otpType models.OTPType) error {
	filter := bson.M{
		"email":   email,
		"type":    otpType,
		"is_used": false,
	}
	
	update := bson.M{
		"$set": bson.M{
			"is_used": true,
			"used_at": time.Now(),
		},
	}
	
	_, err := r.collection.UpdateMany(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to invalidate OTPs: %w", err)
	}
	
	return nil
}