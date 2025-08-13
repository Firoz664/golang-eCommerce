package auth

import (
	"fmt"
	"golang-ecomm/internal/config"
	"golang-ecomm/pkg/cache"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type JWTManager struct {
	config      *config.Config
	redisClient *cache.RedisClient
}

type Claims struct {
	UserID primitive.ObjectID `json:"userId"`
	Email  string             `json:"email"`
	Role   string             `json:"role"`
	jwt.RegisteredClaims
}

type RefreshClaims struct {
	UserID primitive.ObjectID `json:"userId"`
	jwt.RegisteredClaims
}

func NewJWTManager(cfg *config.Config, redisClient *cache.RedisClient) *JWTManager {
	return &JWTManager{
		config:      cfg,
		redisClient: redisClient,
	}
}

func (j *JWTManager) GenerateAccessToken(userID primitive.ObjectID, email, role string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(j.config.JWT.AccessExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "golang-ecomm",
			Subject:   userID.Hex(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(j.config.JWT.Secret))
}

func (j *JWTManager) GenerateRefreshToken(userID primitive.ObjectID) (string, error) {
	now := time.Now()
	tokenID := uuid.New().String()
	
	claims := RefreshClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        tokenID,
			ExpiresAt: jwt.NewNumericDate(now.Add(j.config.JWT.RefreshExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "golang-ecomm",
			Subject:   userID.Hex(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(j.config.JWT.RefreshSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (j *JWTManager) ValidateAccessToken(tokenString string) (*Claims, error) {
	if j.IsTokenBlacklisted(tokenString) {
		return nil, fmt.Errorf("token is blacklisted")
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(j.config.JWT.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

func (j *JWTManager) ValidateRefreshToken(tokenString string) (*RefreshClaims, error) {
	if j.IsTokenBlacklisted(tokenString) {
		return nil, fmt.Errorf("token is blacklisted")
	}

	token, err := jwt.ParseWithClaims(tokenString, &RefreshClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(j.config.JWT.RefreshSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*RefreshClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid refresh token")
}

func (j *JWTManager) BlacklistToken(tokenString string) error {
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, &Claims{})
	if err != nil {
		return err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return fmt.Errorf("invalid token claims")
	}

	key := fmt.Sprintf("blacklist:%s", tokenString)
	expiration := time.Until(claims.ExpiresAt.Time)
	
	return j.redisClient.Set(nil, key, "1", expiration)
}

func (j *JWTManager) IsTokenBlacklisted(tokenString string) bool {
	key := fmt.Sprintf("blacklist:%s", tokenString)
	exists, err := j.redisClient.Exists(nil, key)
	if err != nil {
		return false
	}
	return exists > 0
}

func (j *JWTManager) RevokeRefreshToken(tokenString string) error {
	token, _, err := new(jwt.Parser).ParseUnverified(tokenString, &RefreshClaims{})
	if err != nil {
		return err
	}

	claims, ok := token.Claims.(*RefreshClaims)
	if !ok {
		return fmt.Errorf("invalid refresh token claims")
	}

	key := fmt.Sprintf("blacklist:%s", tokenString)
	expiration := time.Until(claims.ExpiresAt.Time)
	
	return j.redisClient.Set(nil, key, "1", expiration)
}

func (j *JWTManager) ExtractTokenFromHeader(authHeader string) (string, error) {
	if len(authHeader) < 7 || authHeader[:7] != "Bearer " {
		return "", fmt.Errorf("invalid authorization header format")
	}
	return authHeader[7:], nil
}