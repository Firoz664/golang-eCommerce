package services

import (
	"context"
	"golang-ecomm/internal/config"
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/utils"
	"golang-ecomm/pkg/auth"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *models.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	args := m.Called(ctx, email)
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.User, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, id primitive.ObjectID, update map[string]interface{}) error {
	args := m.Called(ctx, id, update)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) UpdateLastLogin(ctx context.Context, id primitive.ObjectID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

type MockRedisClient struct {
	mock.Mock
}

func (m *MockRedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	args := m.Called(ctx, key, value, expiration)
	return args.Error(0)
}

func (m *MockRedisClient) Get(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

func (m *MockRedisClient) Del(ctx context.Context, keys ...string) error {
	args := m.Called(ctx, keys)
	return args.Error(0)
}

func (m *MockRedisClient) Exists(ctx context.Context, keys ...string) (int64, error) {
	args := m.Called(ctx, keys)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockRedisClient) Ping() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockRedisClient) Close() error {
	args := m.Called()
	return args.Error(0)
}

func TestAuthService_Register(t *testing.T) {
	mockUserRepo := &MockUserRepository{}
	mockRedisClient := &MockRedisClient{}
	
	cfg := &config.Config{
		Security: config.SecurityConfig{
			BCryptCost: 10,
		},
	}
	
	jwtManager := &auth.JWTManager{}
	authService := NewAuthService(mockUserRepo, jwtManager, mockRedisClient, cfg)

	req := &models.CreateUserRequest{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
		Phone:     "1234567890",
	}

	mockUserRepo.On("GetByEmail", mock.Anything, req.Email).Return((*models.User)(nil), assert.AnError)
	mockUserRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.User")).Return(nil)

	user, err := authService.Register(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, req.Email, user.Email)
	assert.Equal(t, req.FirstName, user.FirstName)
	assert.Equal(t, req.LastName, user.LastName)

	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_Register_UserAlreadyExists(t *testing.T) {
	mockUserRepo := &MockUserRepository{}
	mockRedisClient := &MockRedisClient{}
	
	cfg := &config.Config{
		Security: config.SecurityConfig{
			BCryptCost: 10,
		},
	}
	
	jwtManager := &auth.JWTManager{}
	authService := NewAuthService(mockUserRepo, jwtManager, mockRedisClient, cfg)

	req := &models.CreateUserRequest{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
		Phone:     "1234567890",
	}

	existingUser := &models.User{
		ID:    primitive.NewObjectID(),
		Email: req.Email,
	}

	mockUserRepo.On("GetByEmail", mock.Anything, req.Email).Return(existingUser, nil)

	user, err := authService.Register(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Contains(t, err.Error(), "already exists")

	mockUserRepo.AssertExpectations(t)
}

func TestAuthService_Login_Success(t *testing.T) {
	mockUserRepo := &MockUserRepository{}
	mockRedisClient := &MockRedisClient{}
	
	cfg := &config.Config{
		JWT: config.JWTConfig{
			Secret:        "test-secret",
			RefreshSecret: "test-refresh-secret",
			AccessExpiry:  15 * time.Minute,
			RefreshExpiry: 7 * 24 * time.Hour,
		},
	}
	
	jwtManager := auth.NewJWTManager(cfg, mockRedisClient)
	authService := NewAuthService(mockUserRepo, jwtManager, mockRedisClient, cfg)

	hashedPassword, _ := utils.HashPassword("password123", 10)
	
	user := &models.User{
		ID:       primitive.NewObjectID(),
		Email:    "test@example.com",
		Password: hashedPassword,
		IsActive: true,
		Role:     "user",
	}

	req := &models.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	mockUserRepo.On("GetByEmail", mock.Anything, req.Email).Return(user, nil)
	mockUserRepo.On("UpdateLastLogin", mock.Anything, user.ID).Return(nil)
	mockRedisClient.On("Set", mock.Anything, mock.AnythingOfType("string"), mock.AnythingOfType("string"), mock.AnythingOfType("time.Duration")).Return(nil)

	response, err := authService.Login(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.NotEmpty(t, response.AccessToken)
	assert.NotEmpty(t, response.RefreshToken)
	assert.Equal(t, user.Email, response.User.Email)

	mockUserRepo.AssertExpectations(t)
	mockRedisClient.AssertExpectations(t)
}

func TestAuthService_Login_InvalidCredentials(t *testing.T) {
	mockUserRepo := &MockUserRepository{}
	mockRedisClient := &MockRedisClient{}
	
	cfg := &config.Config{}
	jwtManager := &auth.JWTManager{}
	authService := NewAuthService(mockUserRepo, jwtManager, mockRedisClient, cfg)

	req := &models.LoginRequest{
		Email:    "test@example.com",
		Password: "wrongpassword",
	}

	mockUserRepo.On("GetByEmail", mock.Anything, req.Email).Return((*models.User)(nil), assert.AnError)

	response, err := authService.Login(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Contains(t, err.Error(), "invalid credentials")

	mockUserRepo.AssertExpectations(t)
}