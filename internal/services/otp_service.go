package services

import (
	"context"
	"crypto/rand"
	"fmt"
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/repositories"
	"golang-ecomm/internal/utils"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/zap"
)

type OTPService interface {
	GenerateAndSendOTP(ctx context.Context, email string, otpType models.OTPType, userID *primitive.ObjectID) error
	VerifyOTP(ctx context.Context, email, code string, otpType models.OTPType) (*models.OTP, error)
	ResendOTP(ctx context.Context, email string, otpType models.OTPType) error
	CleanupExpiredOTPs(ctx context.Context) error
}

type otpService struct {
	otpRepo      repositories.OTPRepository
	emailService EmailService
}

func NewOTPService(otpRepo repositories.OTPRepository, emailService EmailService) OTPService {
	return &otpService{
		otpRepo:      otpRepo,
		emailService: emailService,
	}
}

func (s *otpService) GenerateAndSendOTP(ctx context.Context, email string, otpType models.OTPType, userID *primitive.ObjectID) error {
	if err := s.otpRepo.InvalidateByEmailAndType(ctx, email, otpType); err != nil {
		utils.Warn("Failed to invalidate existing OTPs", zap.Error(err))
	}
	
	code := s.generateOTPCode()
	
	otp := &models.OTP{
		Code:      code,
		Email:     email,
		UserID:    userID,
		Type:      otpType,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}
	
	if err := s.otpRepo.Create(ctx, otp); err != nil {
		return fmt.Errorf("failed to create OTP: %w", err)
	}
	
	if err := s.emailService.SendOTPEmail(email, code, otpType); err != nil {
		utils.Error("Failed to send OTP email", zap.Error(err), zap.String("email", email))
		return fmt.Errorf("failed to send OTP email: %w", err)
	}
	
	utils.Info("OTP generated and sent", 
		zap.String("email", email),
		zap.String("type", string(otpType)),
		zap.Time("expires_at", otp.ExpiresAt))
	
	return nil
}

func (s *otpService) VerifyOTP(ctx context.Context, email, code string, otpType models.OTPType) (*models.OTP, error) {
	otp, err := s.otpRepo.GetValidByEmailAndCode(ctx, email, code, otpType)
	if err != nil {
		return nil, err
	}
	
	if err := s.otpRepo.MarkAsUsed(ctx, otp.ID); err != nil {
		return nil, fmt.Errorf("failed to mark OTP as used: %w", err)
	}
	
	utils.Info("OTP verified successfully", 
		zap.String("email", email),
		zap.String("type", string(otpType)),
		zap.String("otp_id", otp.ID.Hex()))
	
	return otp, nil
}

func (s *otpService) ResendOTP(ctx context.Context, email string, otpType models.OTPType) error {
	existingOTP, err := s.otpRepo.GetByEmailAndType(ctx, email, otpType)
	if err == nil && existingOTP != nil {
		if time.Since(existingOTP.CreatedAt) < 2*time.Minute {
			return fmt.Errorf("please wait at least 2 minutes before requesting a new OTP")
		}
	}
	
	return s.GenerateAndSendOTP(ctx, email, otpType, existingOTP.UserID)
}

func (s *otpService) CleanupExpiredOTPs(ctx context.Context) error {
	return s.otpRepo.DeleteExpired(ctx)
}

func (s *otpService) generateOTPCode() string {
	const digits = "0123456789"
	const otpLength = 6
	
	bytes := make([]byte, otpLength)
	if _, err := rand.Read(bytes); err != nil {
		utils.Warn("Failed to generate secure OTP, falling back to timestamp", zap.Error(err))
		return fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
	}
	
	for i := 0; i < otpLength; i++ {
		bytes[i] = digits[int(bytes[i])%len(digits)]
	}
	
	return string(bytes)
}