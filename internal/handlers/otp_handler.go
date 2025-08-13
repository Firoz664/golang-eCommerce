package handlers

import (
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/services"
	"golang-ecomm/pkg/validation"

	"github.com/gofiber/fiber/v2"
)

type OTPHandler struct {
	otpService services.OTPService
}

func NewOTPHandler(otpService services.OTPService) *OTPHandler {
	return &OTPHandler{
		otpService: otpService,
	}
}

func (h *OTPHandler) SendOTP(c *fiber.Ctx) error {
	var req models.SendOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.ValidateStruct(&req); err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}

	if err := h.otpService.GenerateAndSendOTP(c.Context(), req.Email, req.Type, nil); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(&models.SuccessResponse{
		Message: "OTP sent successfully",
	})
}

func (h *OTPHandler) VerifyOTP(c *fiber.Ctx) error {
	var req models.VerifyOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.ValidateStruct(&req); err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}

	otp, err := h.otpService.VerifyOTP(c.Context(), req.Email, req.Code, req.Type)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(&models.SuccessResponse{
		Message: "OTP verified successfully",
		Data: fiber.Map{
			"email":      otp.Email,
			"type":       otp.Type,
			"verifiedAt": otp.UsedAt,
		},
	})
}

func (h *OTPHandler) ResendOTP(c *fiber.Ctx) error {
	var req models.ResendOTPRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if err := validation.ValidateStruct(&req); err != nil {
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}

	if err := h.otpService.ResendOTP(c.Context(), req.Email, req.Type); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.JSON(&models.SuccessResponse{
		Message: "OTP resent successfully",
	})
}