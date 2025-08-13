package handlers

import (
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/repositories"
	"golang-ecomm/internal/services"
	"golang-ecomm/internal/utils"
	"golang-ecomm/pkg/auth"
	"golang-ecomm/pkg/cache"
	"golang-ecomm/pkg/validation"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/zap"
)

type MFAHandler struct {
	mfaService  services.MFAService
	userRepo    repositories.UserRepository
	jwtManager  *auth.JWTManager
	redisClient *cache.RedisClient
}

func NewMFAHandler(mfaService services.MFAService, userRepo repositories.UserRepository, jwtManager *auth.JWTManager, redisClient *cache.RedisClient) *MFAHandler {
	return &MFAHandler{
		mfaService:  mfaService,
		userRepo:    userRepo,
		jwtManager:  jwtManager,
		redisClient: redisClient,
	}
}

func (h *MFAHandler) SetupTOTP(c *fiber.Ctx) error {
	userID := c.Locals("userID").(primitive.ObjectID)
	
	var req models.MFASetupRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	response, err := h.mfaService.SetupTOTP(c.Context(), userID, req.DeviceName)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(&models.SuccessResponse{
		Message: "MFA setup initiated. Please scan the QR code with your authenticator app",
		Data:    response,
	})
}

func (h *MFAHandler) VerifySetup(c *fiber.Ctx) error {
	userID := c.Locals("userID").(primitive.ObjectID)
	
	var req models.MFAVerifySetupRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.ValidateStruct(&req); err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}

	if err := h.mfaService.VerifySetup(c.Context(), userID, req.Code); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(&models.SuccessResponse{
		Message: "MFA enabled successfully",
	})
}

func (h *MFAHandler) GetStatus(c *fiber.Ctx) error {
	userID := c.Locals("userID").(primitive.ObjectID)
	
	status, err := h.mfaService.GetMFAStatus(c.Context(), userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(&models.SuccessResponse{
		Message: "MFA status retrieved successfully",
		Data:    status,
	})
}

func (h *MFAHandler) Disable(c *fiber.Ctx) error {
	userID := c.Locals("userID").(primitive.ObjectID)
	
	var req models.MFADisableRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.ValidateStruct(&req); err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}

	if err := h.mfaService.DisableMFA(c.Context(), userID, req.Code); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(&models.SuccessResponse{
		Message: "MFA disabled successfully",
	})
}

func (h *MFAHandler) GenerateBackupCodes(c *fiber.Ctx) error {
	userID := c.Locals("userID").(primitive.ObjectID)
	
	codes, err := h.mfaService.GenerateNewBackupCodes(c.Context(), userID)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(&models.SuccessResponse{
		Message: "New backup codes generated successfully",
		Data:    fiber.Map{"backupCodes": codes},
	})
}

func (h *MFAHandler) VerifyMFA(c *fiber.Ctx) error {
	var req models.LoginMFAVerifyRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.ValidateStruct(&req); err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}

	userID, _, err := h.mfaService.ValidateMFAToken(req.MFAToken)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Invalid MFA token")
	}

	if err := h.mfaService.VerifyTOTP(c.Context(), userID, req.Code); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	user, err := h.userRepo.GetByID(c.Context(), userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "User not found")
	}

	accessToken, err := h.jwtManager.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to generate access token")
	}

	refreshToken, err := h.jwtManager.GenerateRefreshToken(user.ID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to generate refresh token")
	}

	key := "refresh_token:" + refreshToken
	if err := h.redisClient.Set(c.Context(), key, user.ID.Hex(), 7*24*time.Hour); err != nil {
		utils.Warn("Failed to store refresh token", zap.Error(err))
	}

	if err := h.userRepo.UpdateLastLogin(c.Context(), user.ID); err != nil {
		utils.Warn("Failed to update last login", zap.Error(err))
	}

	loginResponse := &models.LoginResponse{
		User:         user.ToResponse(),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	return c.JSON(&models.SuccessResponse{
		Message: "MFA login successful",
		Data:    loginResponse,
	})
}

func (h *MFAHandler) VerifyBackupCode(c *fiber.Ctx) error {
	var req models.MFABackupCodeRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.ValidateStruct(&req); err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}

	mfaToken := c.Get("Authorization")
	if mfaToken == "" {
		return fiber.NewError(fiber.StatusUnauthorized, "MFA token required")
	}

	if len(mfaToken) > 7 && mfaToken[:7] == "Bearer " {
		mfaToken = mfaToken[7:]
	}

	userID, email, err := h.mfaService.ValidateMFAToken(mfaToken)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Invalid MFA token")
	}

	if err := h.mfaService.VerifyBackupCode(c.Context(), userID, req.Code); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(&models.SuccessResponse{
		Message: "Backup code verification successful",
		Data: fiber.Map{
			"userID": userID.Hex(),
			"email":  email,
		},
	})
}