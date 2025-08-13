package services

import (
	"context"
	"fmt"
	"golang-ecomm/internal/config"
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/repositories"
	"golang-ecomm/internal/utils"
	"golang-ecomm/pkg/auth"
	"golang-ecomm/pkg/cache"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/zap"
)

type AuthService interface {
	Register(ctx context.Context, req *models.CreateUserRequest) (*models.UserResponse, error)
	Login(ctx context.Context, req *models.LoginRequest) (*models.LoginResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*models.RefreshTokenResponse, error)
	Logout(ctx context.Context, refreshToken string) error
	ForgotPassword(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, token, newPassword string) error
	VerifyEmail(ctx context.Context, email, code string) error
}

type authService struct {
	userRepo    repositories.UserRepository
	jwtManager  *auth.JWTManager
	redisClient *cache.RedisClient
	config      *config.Config
	otpService  OTPService
}

func NewAuthService(userRepo repositories.UserRepository, jwtManager *auth.JWTManager, redisClient *cache.RedisClient, config *config.Config, otpService OTPService) AuthService {
	return &authService{
		userRepo:    userRepo,
		jwtManager:  jwtManager,
		redisClient: redisClient,
		config:      config,
		otpService:  otpService,
	}
}

func (s *authService) Register(ctx context.Context, req *models.CreateUserRequest) (*models.UserResponse, error) {
	existing, _ := s.userRepo.GetByEmail(ctx, req.Email)
	if existing != nil {
		return nil, fmt.Errorf("user with email already exists")
	}

	hashedPassword, err := utils.HashPassword(req.Password, s.config.Security.BCryptCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &models.User{
		Email:     req.Email,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	if err := s.otpService.GenerateAndSendOTP(ctx, user.Email, models.OTPTypeEmailVerification, &user.ID); err != nil {
		utils.Warn("Failed to send verification OTP", zap.Error(err), zap.String("email", user.Email))
	}

	return user.ToResponse(), nil
}

func (s *authService) Login(ctx context.Context, req *models.LoginRequest) (*models.LoginResponse, error) {
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is deactivated")
	}

	if err := utils.VerifyPassword(user.Password, req.Password); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if user.MFAEnabled {
		mfaToken, err := s.jwtManager.GenerateAccessToken(user.ID, user.Email, "mfa_required")
		if err != nil {
			return nil, fmt.Errorf("failed to generate MFA token: %w", err)
		}

		return &models.LoginResponse{
			User: user.ToResponse(),
			AccessToken: mfaToken,
			RefreshToken: "",
		}, nil
	}

	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := s.jwtManager.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	if err := s.storeRefreshToken(ctx, refreshToken, user.ID); err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	if err := s.userRepo.UpdateLastLogin(ctx, user.ID); err != nil {
		utils.Warn("Failed to update last login", zap.Error(err))
	}

	return &models.LoginResponse{
		User:         user.ToResponse(),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*models.RefreshTokenResponse, error) {
	claims, err := s.jwtManager.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	if !s.isRefreshTokenStored(ctx, refreshToken) {
		return nil, fmt.Errorf("refresh token not found or revoked")
	}

	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is deactivated")
	}

	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	return &models.RefreshTokenResponse{
		AccessToken: accessToken,
	}, nil
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	if err := s.jwtManager.RevokeRefreshToken(refreshToken); err != nil {
		return fmt.Errorf("failed to revoke refresh token: %w", err)
	}

	if err := s.removeRefreshToken(ctx, refreshToken); err != nil {
		return fmt.Errorf("failed to remove refresh token: %w", err)
	}

	return nil
}

func (s *authService) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil
	}

	resetToken := primitive.NewObjectID().Hex()
	expiresAt := time.Now().Add(1 * time.Hour)

	key := fmt.Sprintf("reset_token:%s", resetToken)
	if err := s.redisClient.Set(ctx, key, user.ID.Hex(), 1*time.Hour); err != nil {
		return fmt.Errorf("failed to store reset token: %w", err)
	}

	utils.Info(fmt.Sprintf("Password reset token generated for user %s: %s (expires at %s)", 
		email, resetToken, expiresAt.Format(time.RFC3339)))

	return nil
}

func (s *authService) ResetPassword(ctx context.Context, token, newPassword string) error {
	key := fmt.Sprintf("reset_token:%s", token)
	userIDStr, err := s.redisClient.Get(ctx, key)
	if err != nil {
		return fmt.Errorf("invalid or expired reset token")
	}

	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		return fmt.Errorf("invalid user ID in token")
	}

	hashedPassword, err := utils.HashPassword(newPassword, s.config.Security.BCryptCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	if err := s.userRepo.Update(ctx, userID, map[string]interface{}{
		"password": hashedPassword,
	}); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	if err := s.redisClient.Del(ctx, key); err != nil {
		utils.Warn("Failed to delete reset token", zap.Error(err))
	}

	return nil
}

func (s *authService) storeRefreshToken(ctx context.Context, token string, userID primitive.ObjectID) error {
	key := fmt.Sprintf("refresh_token:%s", token)
	return s.redisClient.Set(ctx, key, userID.Hex(), s.config.JWT.RefreshExpiry)
}

func (s *authService) isRefreshTokenStored(ctx context.Context, token string) bool {
	key := fmt.Sprintf("refresh_token:%s", token)
	exists, err := s.redisClient.Exists(ctx, key)
	if err != nil {
		return false
	}
	return exists > 0
}

func (s *authService) removeRefreshToken(ctx context.Context, token string) error {
	key := fmt.Sprintf("refresh_token:%s", token)
	return s.redisClient.Del(ctx, key)
}

func (s *authService) VerifyEmail(ctx context.Context, email, code string) error {
	otp, err := s.otpService.VerifyOTP(ctx, email, code, models.OTPTypeEmailVerification)
	if err != nil {
		return err
	}

	if otp.UserID == nil {
		return fmt.Errorf("invalid OTP: no user ID associated")
	}

	if err := s.userRepo.Update(ctx, *otp.UserID, map[string]interface{}{
		"is_email_verified": true,
	}); err != nil {
		return fmt.Errorf("failed to update user email verification status: %w", err)
	}

	return nil
}