package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID                primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email             string             `bson:"email" json:"email" validate:"required,email"`
	Password          string             `bson:"password" json:"-" validate:"required,min=8"`
	FirstName         string             `bson:"first_name" json:"firstName" validate:"required"`
	LastName          string             `bson:"last_name" json:"lastName" validate:"required"`
	Phone             string             `bson:"phone,omitempty" json:"phone,omitempty"`
	Role              string             `bson:"role" json:"role" validate:"required,oneof=user admin"`
	IsActive          bool               `bson:"is_active" json:"isActive"`
	IsEmailVerified   bool               `bson:"is_email_verified" json:"isEmailVerified"`
	MFAEnabled        bool               `bson:"mfa_enabled" json:"mfaEnabled"`
	EmailVerifyToken  string             `bson:"email_verify_token,omitempty" json:"-"`
	PasswordResetToken string            `bson:"password_reset_token,omitempty" json:"-"`
	PasswordResetExpires time.Time       `bson:"password_reset_expires,omitempty" json:"-"`
	LastLogin         *time.Time         `bson:"last_login,omitempty" json:"lastLogin,omitempty"`
	CreatedAt         time.Time          `bson:"created_at" json:"createdAt"`
	UpdatedAt         time.Time          `bson:"updated_at" json:"updatedAt"`
}

type CreateUserRequest struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
	FirstName string `json:"firstName" validate:"required"`
	LastName  string `json:"lastName" validate:"required"`
	Phone     string `json:"phone,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	User         *UserResponse `json:"user"`
	AccessToken  string        `json:"accessToken"`
	RefreshToken string        `json:"refreshToken"`
}

type UserResponse struct {
	ID              primitive.ObjectID `json:"id"`
	Email           string             `json:"email"`
	FirstName       string             `json:"firstName"`
	LastName        string             `json:"lastName"`
	Phone           string             `json:"phone,omitempty"`
	Role            string             `json:"role"`
	IsActive        bool               `json:"isActive"`
	IsEmailVerified bool               `json:"isEmailVerified"`
	MFAEnabled      bool               `json:"mfaEnabled"`
	LastLogin       *time.Time         `json:"lastLogin,omitempty"`
	CreatedAt       time.Time          `json:"createdAt"`
	UpdatedAt       time.Time          `json:"updatedAt"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" validate:"required"`
}

type RefreshTokenResponse struct {
	AccessToken string `json:"accessToken"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"newPassword" validate:"required,min=8"`
}

func (u *User) ToResponse() *UserResponse {
	return &UserResponse{
		ID:              u.ID,
		Email:           u.Email,
		FirstName:       u.FirstName,
		LastName:        u.LastName,
		Phone:           u.Phone,
		Role:            u.Role,
		IsActive:        u.IsActive,
		IsEmailVerified: u.IsEmailVerified,
		MFAEnabled:      u.MFAEnabled,
		LastLogin:       u.LastLogin,
		CreatedAt:       u.CreatedAt,
		UpdatedAt:       u.UpdatedAt,
	}
}