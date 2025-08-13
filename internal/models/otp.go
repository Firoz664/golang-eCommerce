package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OTPType string

const (
	OTPTypeEmailVerification OTPType = "email_verification"
	OTPTypePasswordReset     OTPType = "password_reset"
	OTPTypeTwoFactor        OTPType = "two_factor"
)

type OTP struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Code      string             `bson:"code" json:"-"`
	Email     string             `bson:"email" json:"email"`
	UserID    *primitive.ObjectID `bson:"user_id,omitempty" json:"userId,omitempty"`
	Type      OTPType            `bson:"type" json:"type"`
	IsUsed    bool               `bson:"is_used" json:"isUsed"`
	ExpiresAt time.Time          `bson:"expires_at" json:"expiresAt"`
	CreatedAt time.Time          `bson:"created_at" json:"createdAt"`
	UsedAt    *time.Time         `bson:"used_at,omitempty" json:"usedAt,omitempty"`
}

type SendOTPRequest struct {
	Email string  `json:"email" validate:"required,email"`
	Type  OTPType `json:"type" validate:"required,oneof=email_verification password_reset two_factor"`
}

type VerifyOTPRequest struct {
	Email string  `json:"email" validate:"required,email"`
	Code  string  `json:"code" validate:"required,len=6"`
	Type  OTPType `json:"type" validate:"required,oneof=email_verification password_reset two_factor"`
}

type ResendOTPRequest struct {
	Email string  `json:"email" validate:"required,email"`
	Type  OTPType `json:"type" validate:"required,oneof=email_verification password_reset two_factor"`
}