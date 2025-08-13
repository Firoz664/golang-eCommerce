package services

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/repositories"
	"golang-ecomm/internal/utils"
	"golang-ecomm/pkg/auth"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/zap"
)

type MFAService interface {
	SetupTOTP(ctx context.Context, userID primitive.ObjectID, deviceName string) (*models.MFASetupResponse, error)
	VerifySetup(ctx context.Context, userID primitive.ObjectID, code string) error
	VerifyTOTP(ctx context.Context, userID primitive.ObjectID, code string) error
	VerifyBackupCode(ctx context.Context, userID primitive.ObjectID, code string) error
	DisableMFA(ctx context.Context, userID primitive.ObjectID, code string) error
	GetMFAStatus(ctx context.Context, userID primitive.ObjectID) (*models.MFAStatusResponse, error)
	GenerateNewBackupCodes(ctx context.Context, userID primitive.ObjectID) ([]string, error)
	
	GenerateMFAToken(userID primitive.ObjectID, email string) (string, error)
	ValidateMFAToken(token string) (primitive.ObjectID, string, error)
}

type mfaService struct {
	mfaRepo    repositories.MFARepository
	userRepo   repositories.UserRepository
	jwtManager *auth.JWTManager
}

func NewMFAService(mfaRepo repositories.MFARepository, userRepo repositories.UserRepository, jwtManager *auth.JWTManager) MFAService {
	return &mfaService{
		mfaRepo:    mfaRepo,
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

func (s *mfaService) SetupTOTP(ctx context.Context, userID primitive.ObjectID, deviceName string) (*models.MFASetupResponse, error) {
	if s.mfaRepo == nil {
		return nil, fmt.Errorf("MFA repository not initialized")
	}
	if s.userRepo == nil {
		return nil, fmt.Errorf("User repository not initialized")
	}
	
	utils.Info("Setting up TOTP", zap.String("user_id", userID.Hex()))
	
	existingMFA, err := s.mfaRepo.GetByUserID(ctx, userID)
	if err == nil && existingMFA != nil && existingMFA.IsEnabled {
		return nil, fmt.Errorf("MFA is already enabled for this user")
	}
	
	utils.Info("Getting user by ID", zap.String("user_id", userID.Hex()))

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	secret := s.generateTOTPSecret()
	
	key, err := otp.NewKeyFromURL(s.buildTOTPURL(user.Email, secret))
	if err != nil {
		return nil, fmt.Errorf("failed to create TOTP key: %w", err)
	}

	backupCodes := s.generateBackupCodes()

	mfa := &models.MFA{
		UserID:      userID,
		Method:      models.MFAMethodTOTP,
		Secret:      secret,
		IsEnabled:   false,
		IsVerified:  false,
		BackupCodes: backupCodes,
		DeviceName:  deviceName,
	}

	if existingMFA != nil {
		err = s.mfaRepo.Update(ctx, existingMFA.ID, map[string]interface{}{
			"secret":       secret,
			"backup_codes": backupCodes,
			"device_name":  deviceName,
			"is_enabled":   false,
			"is_verified":  false,
		})
	} else {
		err = s.mfaRepo.Create(ctx, mfa)
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to setup MFA: %w", err)
	}

	err = s.mfaRepo.DeleteBackupCodesByUserID(ctx, userID)
	if err != nil {
		utils.Warn("Failed to delete existing backup codes", zap.Error(err))
	}

	for _, code := range backupCodes {
		backupCode := &models.BackupCode{
			UserID: userID,
			Code:   code,
		}
		if err := s.mfaRepo.CreateBackupCode(ctx, backupCode); err != nil {
			utils.Warn("Failed to create backup code", zap.Error(err))
		}
	}

	return &models.MFASetupResponse{
		Secret:      secret,
		QRCodeURL:   key.URL(),
		BackupCodes: backupCodes,
	}, nil
}

func (s *mfaService) VerifySetup(ctx context.Context, userID primitive.ObjectID, code string) error {
	mfa, err := s.mfaRepo.GetByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("MFA not found: %w", err)
	}

	if mfa.IsEnabled {
		return fmt.Errorf("MFA is already enabled")
	}

	valid := totp.Validate(code, mfa.Secret)
	if !valid {
		return fmt.Errorf("invalid TOTP code")
	}

	err = s.mfaRepo.Update(ctx, mfa.ID, map[string]interface{}{
		"is_enabled":   true,
		"is_verified":  true,
		"last_used_at": time.Now(),
	})
	if err != nil {
		return fmt.Errorf("failed to enable MFA: %w", err)
	}

	err = s.userRepo.Update(ctx, userID, map[string]interface{}{
		"mfa_enabled": true,
	})
	if err != nil {
		return fmt.Errorf("failed to update user MFA status: %w", err)
	}

	utils.Info("MFA enabled successfully", zap.String("user_id", userID.Hex()))
	return nil
}

func (s *mfaService) VerifyTOTP(ctx context.Context, userID primitive.ObjectID, code string) error {
	mfa, err := s.mfaRepo.GetByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("MFA not found: %w", err)
	}

	if !mfa.IsEnabled {
		return fmt.Errorf("MFA is not enabled")
	}

	valid := totp.Validate(code, mfa.Secret)
	if !valid {
		return fmt.Errorf("invalid TOTP code")
	}

	err = s.mfaRepo.Update(ctx, mfa.ID, map[string]interface{}{
		"last_used_at": time.Now(),
	})
	if err != nil {
		utils.Warn("Failed to update last used time", zap.Error(err))
	}

	return nil
}

func (s *mfaService) VerifyBackupCode(ctx context.Context, userID primitive.ObjectID, code string) error {
	backupCode, err := s.mfaRepo.GetBackupCodeByCode(ctx, code)
	if err != nil {
		return fmt.Errorf("invalid backup code")
	}

	if backupCode.UserID != userID {
		return fmt.Errorf("backup code does not belong to user")
	}

	err = s.mfaRepo.MarkBackupCodeAsUsed(ctx, backupCode.ID)
	if err != nil {
		return fmt.Errorf("failed to mark backup code as used: %w", err)
	}

	return nil
}

func (s *mfaService) DisableMFA(ctx context.Context, userID primitive.ObjectID, code string) error {
	if err := s.VerifyTOTP(ctx, userID, code); err != nil {
		return err
	}

	err := s.mfaRepo.Delete(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to delete MFA: %w", err)
	}

	err = s.mfaRepo.DeleteBackupCodesByUserID(ctx, userID)
	if err != nil {
		utils.Warn("Failed to delete backup codes", zap.Error(err))
	}

	err = s.userRepo.Update(ctx, userID, map[string]interface{}{
		"mfa_enabled": false,
	})
	if err != nil {
		return fmt.Errorf("failed to update user MFA status: %w", err)
	}

	utils.Info("MFA disabled successfully", zap.String("user_id", userID.Hex()))
	return nil
}

func (s *mfaService) GetMFAStatus(ctx context.Context, userID primitive.ObjectID) (*models.MFAStatusResponse, error) {
	mfa, err := s.mfaRepo.GetByUserID(ctx, userID)
	if err != nil {
		return &models.MFAStatusResponse{IsEnabled: false}, nil
	}

	return &models.MFAStatusResponse{
		IsEnabled:  mfa.IsEnabled,
		Method:     mfa.Method,
		DeviceName: mfa.DeviceName,
		LastUsedAt: mfa.LastUsedAt,
		CreatedAt:  &mfa.CreatedAt,
	}, nil
}

func (s *mfaService) GenerateNewBackupCodes(ctx context.Context, userID primitive.ObjectID) ([]string, error) {
	mfa, err := s.mfaRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("MFA not found: %w", err)
	}

	if !mfa.IsEnabled {
		return nil, fmt.Errorf("MFA is not enabled")
	}

	err = s.mfaRepo.DeleteBackupCodesByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to delete existing backup codes: %w", err)
	}

	newCodes := s.generateBackupCodes()

	for _, code := range newCodes {
		backupCode := &models.BackupCode{
			UserID: userID,
			Code:   code,
		}
		if err := s.mfaRepo.CreateBackupCode(ctx, backupCode); err != nil {
			return nil, fmt.Errorf("failed to create backup code: %w", err)
		}
	}

	err = s.mfaRepo.Update(ctx, mfa.ID, map[string]interface{}{
		"backup_codes": newCodes,
	})
	if err != nil {
		utils.Warn("Failed to update MFA backup codes", zap.Error(err))
	}

	return newCodes, nil
}

func (s *mfaService) GenerateMFAToken(userID primitive.ObjectID, email string) (string, error) {
	return s.jwtManager.GenerateAccessToken(userID, email, "mfa_required")
}

func (s *mfaService) ValidateMFAToken(token string) (primitive.ObjectID, string, error) {
	claims, err := s.jwtManager.ValidateAccessToken(token)
	if err != nil {
		return primitive.NilObjectID, "", fmt.Errorf("invalid MFA token: %w", err)
	}

	if claims.Role != "mfa_required" {
		return primitive.NilObjectID, "", fmt.Errorf("invalid token type")
	}

	return claims.UserID, claims.Email, nil
}

func (s *mfaService) generateTOTPSecret() string {
	secret := make([]byte, 20)
	rand.Read(secret)
	return base32.StdEncoding.EncodeToString(secret)
}

func (s *mfaService) buildTOTPURL(email, secret string) string {
	return fmt.Sprintf("otpauth://totp/E-Commerce:%s?secret=%s&issuer=E-Commerce", email, secret)
}

func (s *mfaService) generateBackupCodes() []string {
	codes := make([]string, 8)
	for i := 0; i < 8; i++ {
		codes[i] = s.generateBackupCode()
	}
	return codes
}

func (s *mfaService) generateBackupCode() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 8)
	rand.Read(b)
	for i := 0; i < len(b); i++ {
		b[i] = charset[int(b[i])%len(charset)]
	}
	return strings.ToUpper(string(b))
}