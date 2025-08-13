package repositories

import (
	"context"
	"fmt"
	"golang-ecomm/internal/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type MFARepository interface {
	Create(ctx context.Context, mfa *models.MFA) error
	GetByUserID(ctx context.Context, userID primitive.ObjectID) (*models.MFA, error)
	Update(ctx context.Context, id primitive.ObjectID, update map[string]interface{}) error
	Delete(ctx context.Context, userID primitive.ObjectID) error
	
	CreateBackupCode(ctx context.Context, backupCode *models.BackupCode) error
	GetBackupCodesByUserID(ctx context.Context, userID primitive.ObjectID) ([]models.BackupCode, error)
	GetBackupCodeByCode(ctx context.Context, code string) (*models.BackupCode, error)
	MarkBackupCodeAsUsed(ctx context.Context, id primitive.ObjectID) error
	DeleteBackupCodesByUserID(ctx context.Context, userID primitive.ObjectID) error
}

type mfaRepository struct {
	mfaCollection         *mongo.Collection
	backupCodesCollection *mongo.Collection
}

func NewMFARepository(db *mongo.Database) MFARepository {
	return &mfaRepository{
		mfaCollection:         db.Collection("mfa"),
		backupCodesCollection: db.Collection("backup_codes"),
	}
}

func (r *mfaRepository) Create(ctx context.Context, mfa *models.MFA) error {
	mfa.ID = primitive.NewObjectID()
	mfa.CreatedAt = time.Now()
	mfa.UpdatedAt = time.Now()
	
	_, err := r.mfaCollection.InsertOne(ctx, mfa)
	if err != nil {
		return fmt.Errorf("failed to create MFA: %w", err)
	}
	
	return nil
}

func (r *mfaRepository) GetByUserID(ctx context.Context, userID primitive.ObjectID) (*models.MFA, error) {
	filter := bson.M{"user_id": userID}
	
	var mfa models.MFA
	err := r.mfaCollection.FindOne(ctx, filter).Decode(&mfa)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("MFA not found")
		}
		return nil, fmt.Errorf("failed to get MFA: %w", err)
	}
	
	return &mfa, nil
}

func (r *mfaRepository) Update(ctx context.Context, id primitive.ObjectID, update map[string]interface{}) error {
	update["updated_at"] = time.Now()
	
	filter := bson.M{"_id": id}
	updateDoc := bson.M{"$set": update}
	
	_, err := r.mfaCollection.UpdateOne(ctx, filter, updateDoc)
	if err != nil {
		return fmt.Errorf("failed to update MFA: %w", err)
	}
	
	return nil
}

func (r *mfaRepository) Delete(ctx context.Context, userID primitive.ObjectID) error {
	filter := bson.M{"user_id": userID}
	
	_, err := r.mfaCollection.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to delete MFA: %w", err)
	}
	
	return nil
}

func (r *mfaRepository) CreateBackupCode(ctx context.Context, backupCode *models.BackupCode) error {
	backupCode.ID = primitive.NewObjectID()
	backupCode.CreatedAt = time.Now()
	backupCode.IsUsed = false
	
	_, err := r.backupCodesCollection.InsertOne(ctx, backupCode)
	if err != nil {
		return fmt.Errorf("failed to create backup code: %w", err)
	}
	
	return nil
}

func (r *mfaRepository) GetBackupCodesByUserID(ctx context.Context, userID primitive.ObjectID) ([]models.BackupCode, error) {
	filter := bson.M{
		"user_id": userID,
		"is_used": false,
	}
	
	cursor, err := r.backupCodesCollection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get backup codes: %w", err)
	}
	defer cursor.Close(ctx)
	
	var backupCodes []models.BackupCode
	if err := cursor.All(ctx, &backupCodes); err != nil {
		return nil, fmt.Errorf("failed to decode backup codes: %w", err)
	}
	
	return backupCodes, nil
}

func (r *mfaRepository) GetBackupCodeByCode(ctx context.Context, code string) (*models.BackupCode, error) {
	filter := bson.M{
		"code":    code,
		"is_used": false,
	}
	
	var backupCode models.BackupCode
	err := r.backupCodesCollection.FindOne(ctx, filter).Decode(&backupCode)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("backup code not found")
		}
		return nil, fmt.Errorf("failed to get backup code: %w", err)
	}
	
	return &backupCode, nil
}

func (r *mfaRepository) MarkBackupCodeAsUsed(ctx context.Context, id primitive.ObjectID) error {
	filter := bson.M{"_id": id}
	update := bson.M{
		"$set": bson.M{
			"is_used": true,
			"used_at": time.Now(),
		},
	}
	
	_, err := r.backupCodesCollection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("failed to mark backup code as used: %w", err)
	}
	
	return nil
}

func (r *mfaRepository) DeleteBackupCodesByUserID(ctx context.Context, userID primitive.ObjectID) error {
	filter := bson.M{"user_id": userID}
	
	_, err := r.backupCodesCollection.DeleteMany(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to delete backup codes: %w", err)
	}
	
	return nil
}