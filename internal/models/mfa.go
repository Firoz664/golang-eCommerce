package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MFAMethod string

const (
	MFAMethodTOTP MFAMethod = "totp"
)

type MFA struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID       primitive.ObjectID `bson:"user_id" json:"userId"`
	Method       MFAMethod          `bson:"method" json:"method"`
	Secret       string             `bson:"secret" json:"-"`
	IsEnabled    bool               `bson:"is_enabled" json:"isEnabled"`
	IsVerified   bool               `bson:"is_verified" json:"isVerified"`
	BackupCodes  []string           `bson:"backup_codes" json:"-"`
	DeviceName   string             `bson:"device_name,omitempty" json:"deviceName,omitempty"`
	LastUsedAt   *time.Time         `bson:"last_used_at,omitempty" json:"lastUsedAt,omitempty"`
	CreatedAt    time.Time          `bson:"created_at" json:"createdAt"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updatedAt"`
}

type MFASetupRequest struct {
	DeviceName string `json:"deviceName,omitempty"`
}

type MFASetupResponse struct {
	Secret    string `json:"secret"`
	QRCodeURL string `json:"qrCodeUrl"`
	BackupCodes []string `json:"backupCodes"`
}

type MFAVerifyRequest struct {
	Code string `json:"code" validate:"required,len=6"`
}

type MFAVerifySetupRequest struct {
	Code string `json:"code" validate:"required,len=6"`
}

type MFADisableRequest struct {
	Code string `json:"code" validate:"required,len=6"`
}

type MFABackupCodeRequest struct {
	Code string `json:"code" validate:"required,len=8"`
}

type MFAStatusResponse struct {
	IsEnabled   bool       `json:"isEnabled"`
	Method      MFAMethod  `json:"method,omitempty"`
	DeviceName  string     `json:"deviceName,omitempty"`
	LastUsedAt  *time.Time `json:"lastUsedAt,omitempty"`
	CreatedAt   *time.Time `json:"createdAt,omitempty"`
}

type LoginMFARequiredResponse struct {
	RequiresMFA bool   `json:"requiresMFA"`
	MFAToken    string `json:"mfaToken"`
	Message     string `json:"message"`
}

type LoginMFAVerifyRequest struct {
	MFAToken string `json:"mfaToken" validate:"required"`
	Code     string `json:"code" validate:"required,len=6"`
}

type BackupCode struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID `bson:"user_id" json:"userId"`
	Code      string             `bson:"code" json:"-"`
	IsUsed    bool               `bson:"is_used" json:"isUsed"`
	UsedAt    *time.Time         `bson:"used_at,omitempty" json:"usedAt,omitempty"`
	CreatedAt time.Time          `bson:"created_at" json:"createdAt"`
}