package services

import (
	"fmt"
	"golang-ecomm/internal/config"
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/utils"
	"net/smtp"

	"go.uber.org/zap"
)

type EmailService interface {
	SendOTPEmail(email, code string, otpType models.OTPType) error
	SendWelcomeEmail(email, firstName string) error
	SendPasswordResetEmail(email, resetLink string) error
}

type emailService struct {
	config *config.Config
}

func NewEmailService(config *config.Config) EmailService {
	return &emailService{
		config: config,
	}
}

func (s *emailService) SendOTPEmail(email, code string, otpType models.OTPType) error {
	subject := s.getOTPSubject(otpType)
	body := s.getOTPBody(code, otpType)
	
	return s.sendEmail(email, subject, body)
}

func (s *emailService) SendWelcomeEmail(email, firstName string) error {
	subject := "Welcome to Our E-Commerce Platform!"
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>Welcome, %s!</h2>
			<p>Thank you for registering with our e-commerce platform.</p>
			<p>We're excited to have you on board!</p>
			<br>
			<p>Best regards,<br>The E-Commerce Team</p>
		</body>
		</html>
	`, firstName)
	
	return s.sendEmail(email, subject, body)
}

func (s *emailService) SendPasswordResetEmail(email, resetLink string) error {
	subject := "Password Reset Request"
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>Password Reset Request</h2>
			<p>You requested to reset your password.</p>
			<p>Click the link below to reset your password:</p>
			<p><a href="%s">Reset Password</a></p>
			<p>If you didn't request this, please ignore this email.</p>
			<p>This link will expire in 1 hour.</p>
			<br>
			<p>Best regards,<br>The E-Commerce Team</p>
		</body>
		</html>
	`, resetLink)
	
	return s.sendEmail(email, subject, body)
}

func (s *emailService) getOTPSubject(otpType models.OTPType) string {
	switch otpType {
	case models.OTPTypeEmailVerification:
		return "Verify Your Email Address"
	case models.OTPTypePasswordReset:
		return "Password Reset OTP"
	case models.OTPTypeTwoFactor:
		return "Two-Factor Authentication Code"
	default:
		return "Your OTP Code"
	}
}

func (s *emailService) getOTPBody(code string, otpType models.OTPType) string {
	var purpose string
	var instructions string
	
	switch otpType {
	case models.OTPTypeEmailVerification:
		purpose = "verify your email address"
		instructions = "Enter this code to verify your email and activate your account."
	case models.OTPTypePasswordReset:
		purpose = "reset your password"
		instructions = "Enter this code to reset your password."
	case models.OTPTypeTwoFactor:
		purpose = "complete your login"
		instructions = "Enter this code to complete your two-factor authentication."
	default:
		purpose = "complete your request"
		instructions = "Enter this code to proceed."
	}
	
	return fmt.Sprintf(`
		<html>
		<body>
			<h2>Your OTP Code</h2>
			<p>Use this code to %s:</p>
			<div style="background-color: #f5f5f5; padding: 20px; text-align: center; font-size: 24px; font-weight: bold; letter-spacing: 5px; margin: 20px 0;">
				%s
			</div>
			<p>%s</p>
			<p><strong>This code will expire in 10 minutes.</strong></p>
			<p>If you didn't request this code, please ignore this email.</p>
			<br>
			<p>Best regards,<br>The E-Commerce Team</p>
		</body>
		</html>
	`, purpose, code, instructions)
}

func (s *emailService) sendEmail(to, subject, body string) error {
	if s.config.Email.SMTPHost == "" {
		utils.Warn("SMTP not configured, email not sent", 
			zap.String("to", to), 
			zap.String("subject", subject))
		return nil
	}
	
	from := s.config.Email.FromEmail
	if from == "" {
		from = s.config.Email.SMTPUsername
	}
	
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n\r\n%s",
		from, to, subject, body)
	
	auth := smtp.PlainAuth("", s.config.Email.SMTPUsername, s.config.Email.SMTPPassword, s.config.Email.SMTPHost)
	
	addr := fmt.Sprintf("%s:%d", s.config.Email.SMTPHost, s.config.Email.SMTPPort)
	err := smtp.SendMail(addr, auth, from, []string{to}, []byte(msg))
	if err != nil {
		utils.Error("Failed to send email", 
			zap.Error(err),
			zap.String("to", to),
			zap.String("subject", subject))
		return fmt.Errorf("failed to send email: %w", err)
	}
	
	utils.Info("Email sent successfully", 
		zap.String("to", to),
		zap.String("subject", subject))
	
	return nil
}