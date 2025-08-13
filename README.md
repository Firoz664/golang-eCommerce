# Go E-commerce Backend API

A production-ready, scalable e-commerce backend API built with Go, using the Fiber web framework, MongoDB, and Redis. Features JWT authentication, comprehensive security, observability, and full containerization support.

## 🚀 Features

- **Authentication & Authorization**: JWT-based access/refresh tokens with role-based access control
- **Multi-Factor Authentication**: TOTP-based 2FA with authenticator app support and backup codes
- **Email Verification**: OTP-based email verification system with resend functionality
- **Database**: MongoDB with optimized indexes and schema validation
- **Caching**: Redis for sessions, rate limiting, and token blacklisting
- **Security**: Rate limiting, input validation, CORS, password hashing with bcrypt
- **Observability**: Structured logging (Zap), OpenTelemetry tracing, Prometheus metrics
- **API Design**: RESTful API with pagination, filtering, sorting, and search
- **Testing**: Unit tests with mocks, integration tests
- **Deployment**: Docker, Docker Compose, Kubernetes manifests
- **CI/CD**: GitHub Actions with security scanning and multi-stage deployment

## 📋 API Endpoints

### Authentication
- `POST /api/v1/auth/register` - User registration with automatic email verification OTP
- `POST /api/v1/auth/login` - User login (returns MFA token if 2FA enabled)
- `POST /api/v1/auth/mfa-login` - Complete login with MFA verification
- `POST /api/v1/auth/refresh` - Refresh access token
- `POST /api/v1/auth/logout` - Logout and revoke tokens
- `POST /api/v1/auth/forgot-password` - Request password reset
- `POST /api/v1/auth/reset-password` - Reset password with token
- `POST /api/v1/auth/verify-email` - Verify email with OTP code

### Users
- `GET /api/v1/users/me` - Get current user profile (protected)

### Multi-Factor Authentication (MFA)
- `POST /api/v1/mfa/setup` - Initialize TOTP setup and get QR code
- `POST /api/v1/mfa/verify-setup` - Complete MFA activation with TOTP code
- `GET /api/v1/mfa/status` - Get current MFA status
- `DELETE /api/v1/mfa/disable` - Disable MFA with TOTP verification
- `POST /api/v1/mfa/backup-codes` - Generate new backup recovery codes
- `POST /api/v1/mfa/verify-backup` - Verify login using backup code

### OTP (One-Time Password)
- `POST /api/v1/otp/send` - Send OTP for email verification or password reset
- `POST /api/v1/otp/verify` - Verify OTP code
- `POST /api/v1/otp/resend` - Resend OTP (with rate limiting)

### Products
- `GET /api/v1/products` - List products (pagination, filtering, search)
- `GET /api/v1/products/:id` - Get single product
- `POST /api/v1/products` - Create product (admin only)
- `PUT /api/v1/products/:id` - Update product (admin only)
- `DELETE /api/v1/products/:id` - Delete product (admin only)

### System
- `GET /health` - Health check
- `GET /metrics` - Prometheus metrics

## 🛠 Tech Stack

- **Language**: Go 1.23+
- **Framework**: Fiber v2
- **Database**: MongoDB with official Go driver
- **Cache**: Redis
- **Authentication**: JWT with RS256/HS256
- **MFA/2FA**: TOTP (RFC 6238) with QR codes
- **OTP**: Time-based OTP for email verification
- **Email**: SMTP support for notifications
- **Logging**: Uber Zap
- **Validation**: go-playground/validator
- **Observability**: OpenTelemetry + Prometheus
- **Testing**: Testify + Mockery
- **Containerization**: Docker & Docker Compose
- **Orchestration**: Kubernetes

## 🔧 Quick Start

### Prerequisites

- Go 1.23+
- Docker & Docker Compose
- MongoDB (if running locally)
- Redis (if running locally)

### 1. Clone the repository

```bash
git clone <repository-url>
cd golang-ecomm
```

### 2. Set up environment variables

```bash
cp .env.example .env
# Edit .env with your configuration
```

### 3. Deploy with Automated Script (Recommended)

```bash
# Full deployment with health checks and monitoring
./deploy.sh deploy

# Or use individual commands
./deploy.sh start    # Start all services
./deploy.sh status   # Check service status
./deploy.sh logs     # View logs for all services
./deploy.sh logs app # View logs for specific service
./deploy.sh health   # Run health checks
./deploy.sh stop     # Stop all services
./deploy.sh clean    # Clean up Docker resources
```

### 4. Manual Docker Compose (Alternative)

```bash
# Start all services (app, MongoDB, Redis, monitoring)
docker-compose up -d

# View logs
docker-compose logs -f app

# Stop services
docker-compose down
```

### 5. Run locally for development

```bash
# Install dependencies
go mod download

# Start MongoDB and Redis
docker-compose up -d mongo redis

# Run the application
go run cmd/server/main.go
```

### 6. Verify the installation

```bash
# Check health endpoint
curl http://localhost:8080/health

# Register a new user
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "firstName": "John",
    "lastName": "Doe"
  }'
```

## 🧪 Testing

```bash
# Run unit tests
go test ./...

# Run tests with coverage
go test -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run integration tests (requires running services)
go test ./tests/integration/...
```

## 📦 Docker Deployment

### Automated Deployment (Recommended)

Use the included `deploy.sh` script for streamlined deployment:

```bash
# Complete deployment with all services
./deploy.sh deploy

# Available commands:
./deploy.sh start     # Start all services
./deploy.sh stop      # Stop all services  
./deploy.sh restart   # Restart all services
./deploy.sh status    # Show service status
./deploy.sh logs      # Show logs for all services
./deploy.sh logs app  # Show logs for specific service
./deploy.sh health    # Run health checks on all services
./deploy.sh clean     # Clean up Docker resources
./deploy.sh help      # Show usage information
```

The deployment script automatically:
- ✅ Checks Docker and Docker Compose dependencies
- ✅ Manages environment configuration (.env file)
- ✅ Builds Docker images with no-cache
- ✅ Starts all services (app, MongoDB, Redis, Jaeger, Prometheus, Grafana)
- ✅ Performs health checks on all services
- ✅ Provides colored output and clear status information

**Services Available After Deployment:**
- **API Server**: http://localhost:8080
- **Grafana Dashboard**: http://localhost:3000 (admin/admin)
- **Prometheus**: http://localhost:9090
- **Jaeger Tracing**: http://localhost:16686

### Manual Docker Commands

```bash
# Build Docker image
docker build -t golang-ecomm:latest .

# Using docker-compose (includes all dependencies)
docker-compose up -d

# Or run individual container (requires external MongoDB/Redis)
docker run -p 8080:8080 \
  -e MONGO_URI=mongodb://your-mongo:27017/ecomm \
  -e REDIS_URL=redis://your-redis:6379 \
  -e JWT_SECRET=your-secret-key \
  golang-ecomm:latest
```

## ☸️ Kubernetes Deployment

```bash
# Apply all Kubernetes manifests
kubectl apply -f deployments/k8s/

# Or apply individually
kubectl apply -f deployments/k8s/namespace.yaml
kubectl apply -f deployments/k8s/configmap.yaml
kubectl apply -f deployments/k8s/secret.yaml
kubectl apply -f deployments/k8s/deployment.yaml
kubectl apply -f deployments/k8s/service.yaml
kubectl apply -f deployments/k8s/hpa.yaml

# Check deployment status
kubectl get pods -n ecomm
kubectl get services -n ecomm
```

## 🔐 Security Features

### Password Security
- Bcrypt hashing with configurable cost
- Minimum password requirements
- Secure password reset flow

### Multi-Factor Authentication (MFA)
- **TOTP Support**: Compatible with Google Authenticator, Authy, Microsoft Authenticator
- **QR Code Setup**: Easy mobile app integration with automatic QR generation
- **Backup Codes**: 8 unique recovery codes for account access without phone
- **Security Standards**: RFC 6238 (TOTP) and RFC 4648 (Base32) compliant
- **Rate Limiting**: 2-minute cooldown between OTP requests

### Email Verification
- **OTP-based**: 6-digit codes with 10-minute expiration
- **Automatic Sending**: OTP sent on user registration
- **Resend Protection**: Rate-limited resend functionality
- **SMTP Integration**: Configurable email service support

### JWT Security
- Access tokens (short-lived) + Refresh tokens (long-lived)
- Token blacklisting for logout
- Support for token rotation
- MFA tokens for two-stage authentication

### API Security
- Rate limiting per IP
- CORS configuration
- Input validation and sanitization
- Security headers (Helmet middleware)
- Request size limits

## 📊 Monitoring & Observability

### Health Checks
- `/health` endpoint with MongoDB/Redis status
- Kubernetes liveness/readiness probes
- Docker health checks

### Metrics
- Prometheus metrics at `/metrics`
- HTTP request metrics (duration, status codes, etc.)
- Database connection metrics
- Custom business metrics

### Logging
- Structured JSON logging with Zap
- Request ID tracking
- Different log levels (debug, info, warn, error)
- Log aggregation friendly format

### Tracing
- OpenTelemetry distributed tracing
- Jaeger integration
- Request tracing across services

## 🔄 Development Workflow

### Adding New Endpoints

1. Define models in `internal/models/`
2. Create repository interface and implementation in `internal/repositories/`
3. Implement business logic in `internal/services/`
4. Create handlers in `internal/handlers/`
5. Add routes in `cmd/server/main.go`
6. Write tests for each layer

### Database Migrations

Database schema changes are handled through:
1. MongoDB schema validation (see `scripts/mongo-init.js`)
2. Index creation in `internal/database/mongo.go`
3. Data migration scripts in `scripts/`

## 🔧 Configuration

### Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `PORT` | Server port | `8080` | No |
| `HOST` | Server host | `0.0.0.0` | No |
| `ENV` | Environment | `development` | No |
| `MONGO_URI` | MongoDB connection string | `mongodb://localhost:27017/ecomm` | Yes |
| `MONGO_DB_NAME` | MongoDB database name | `ecomm` | Yes |
| `REDIS_URL` | Redis connection URL | `redis://localhost:6379` | Yes |
| `JWT_SECRET` | JWT signing secret | | Yes |
| `JWT_REFRESH_SECRET` | JWT refresh token secret | | Yes |
| `JWT_ACCESS_EXPIRY` | Access token expiry | `15m` | No |
| `JWT_REFRESH_EXPIRY` | Refresh token expiry | `7d` | No |
| `BCRYPT_COST` | Bcrypt cost factor | `12` | No |
| `RATE_LIMIT_REQUESTS` | Rate limit requests per window | `100` | No |
| `RATE_LIMIT_WINDOW` | Rate limit time window | `15m` | No |
| `SMTP_HOST` | SMTP server host for email | | No |
| `SMTP_PORT` | SMTP server port | `587` | No |
| `SMTP_USERNAME` | SMTP username | | No |
| `SMTP_PASSWORD` | SMTP password | | No |
| `FROM_EMAIL` | Email sender address | | No |
| `LOG_LEVEL` | Log level | `info` | No |
| `LOG_FORMAT` | Log format (json/text) | `json` | No |

### Security Configuration

- JWT tokens use HS256 algorithm by default
- Bcrypt cost should be 10-15 for production
- Rate limiting is applied per IP address
- CORS origins should be configured for production

## 🚀 Production Deployment

### Environment Setup

1. **Database**: Use MongoDB Atlas or managed MongoDB service
2. **Cache**: Use Redis Cloud or managed Redis service
3. **Secrets**: Store JWT secrets in environment variables or secret management service
4. **Monitoring**: Set up Prometheus + Grafana for metrics
5. **Logging**: Configure log aggregation (ELK stack, etc.)

### Performance Tuning

1. **Database Indexes**: Ensure proper indexes for query patterns
2. **Connection Pooling**: Configure MongoDB and Redis connection pools
3. **Caching**: Implement application-level caching for frequent queries
4. **Horizontal Scaling**: Use Kubernetes HPA for auto-scaling

### Security Checklist

- [ ] Change default JWT secrets
- [ ] Configure CORS for production domains
- [ ] Set up HTTPS/TLS certificates
- [ ] Enable rate limiting
- [ ] Configure firewall rules
- [ ] Set up monitoring and alerting
- [ ] Regular security updates

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Guidelines

- Follow Go best practices and idioms
- Write tests for new functionality
- Update documentation for API changes
- Ensure CI pipeline passes
- Use conventional commit messages

## 📝 API Documentation

API documentation is available via:
- OpenAPI/Swagger specification (TODO: implement)
- Postman collection (TODO: create)
- HTTP examples in this README

### Example API Usage

#### Basic Authentication Flow

```bash
# Register a new user (automatically sends email verification OTP)
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "firstName": "John",
    "lastName": "Doe"
  }'
  

# Verify email with OTP (check email for 6-digit code)
curl -X POST http://localhost:8080/api/v1/auth/verify-email \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "code": "123456",
    "type": "email_verification"
  }'

# Login (returns normal tokens if MFA disabled)
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

#### Multi-Factor Authentication Setup

```bash
# Setup MFA (requires valid access token)
curl -X POST http://localhost:8080/api/v1/mfa/setup \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access-token>" \
  -d '{
    "deviceName": "iPhone 15"
  }'

# Response includes:
# - secret: Manual entry key
# - qrCodeUrl: Scan with authenticator app
# - backupCodes: 8 recovery codes (save securely!)

# Complete MFA setup (enter code from authenticator app)
curl -X POST http://localhost:8080/api/v1/mfa/verify-setup \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access-token>" \
  -d '{
    "code": "123456"
  }'

# Check MFA status
curl -X GET http://localhost:8080/api/v1/mfa/status \
  -H "Authorization: Bearer <access-token>"
```

#### Login with MFA Enabled

```bash
# Login returns MFA token instead of access token
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
# Response: {"accessToken": "<mfa-token>", "refreshToken": ""}

# Complete MFA login with TOTP code
curl -X POST http://localhost:8080/api/v1/auth/mfa-login \
  -H "Content-Type: application/json" \
  -d '{
    "mfaToken": "<mfa-token>",
    "code": "123456"
  }'
# Response: Full login response with real access/refresh tokens

# Alternative: Use backup code if phone unavailable
curl -X POST http://localhost:8080/api/v1/mfa/verify-backup \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <mfa-token>" \
  -d '{
    "code": "ABC123XY"
  }'
```

#### OTP Operations

```bash
# Send OTP manually (for password reset, etc.)
curl -X POST http://localhost:8080/api/v1/otp/send \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "type": "password_reset"
  }'

# Resend OTP (rate limited - 2 minute cooldown)
curl -X POST http://localhost:8080/api/v1/otp/resend \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "type": "email_verification"
  }'
```

#### Product Management

```bash
# Get products (with pagination and filtering)
curl "http://localhost:8080/api/v1/products?page=1&limit=10&category=Electronics&sortBy=price&sortOrder=asc"

# Create product (admin only)
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access-token>" \
  -d '{
    "name": "New Product",
    "description": "Product description",
    "price": 99.99,
    "category": "Electronics",
    "brand": "TechCorp",
    "sku": "PROD-001",
    "stock": 100
  }'
```

#### MFA Management

```bash
# Generate new backup codes (invalidates old ones)
curl -X POST http://localhost:8080/api/v1/mfa/backup-codes \
  -H "Authorization: Bearer <access-token>"

# Disable MFA (requires TOTP code)
curl -X DELETE http://localhost:8080/api/v1/mfa/disable \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <access-token>" \
  -d '{
    "code": "123456"
  }'
```

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🔧 Troubleshooting

### Common Issues

1. **Connection Errors**
   ```bash
   # Check if services are running
   ./deploy.sh status
   
   # Check logs
   ./deploy.sh logs app
   
   # Or manually with docker-compose
   docker-compose ps
   docker-compose logs app
   ```

2. **JWT Token Issues**
   - Ensure JWT secrets are properly set
   - Check token expiry times
   - Verify Authorization header format: `Bearer <token>`

3. **Database Issues**
   ```bash
   # Connect to MongoDB
   docker exec -it golang-ecomm-mongo-1 mongosh ecomm
   
   # Check database status
   curl http://localhost:8080/health
   ```

4. **Permission Issues**
   - Ensure admin user exists for admin endpoints
   - Check user roles and permissions

### Performance Issues

- Monitor metrics at `http://localhost:9090` (Prometheus)
- Check logs for slow queries
- Monitor connection pool usage
- Scale horizontally using Kubernetes HPA

## 🎯 Roadmap

### ✅ Completed Features
- [x] **Multi-Factor Authentication (MFA)** - TOTP with authenticator apps
- [x] **Email Verification System** - OTP-based with rate limiting
- [x] **Backup Recovery Codes** - 8-code recovery system
- [x] **QR Code Integration** - Easy mobile authenticator setup
- [x] **Advanced Security** - JWT + MFA token architecture

### 🚧 In Progress
- [ ] OpenAPI/Swagger documentation
- [ ] Comprehensive test coverage for MFA flows

### 📋 Planned Features
- [ ] **Order Management System** - Cart, checkout, order tracking
- [ ] **Payment Integration** - Stripe, PayPal, cryptocurrency
- [ ] **Email Notifications** - Order confirmations, shipping updates
- [ ] **File Upload System** - Product images with CDN support
- [ ] **Admin Dashboard** - Web UI for system management
- [ ] **Analytics & Reporting** - Sales metrics, user behavior
- [ ] **Multi-tenant Support** - SaaS-ready architecture
- [ ] **Push Notifications** - Mobile and web push support
- [ ] **Advanced Search** - Elasticsearch integration
- [ ] **Inventory Management** - Stock tracking, low-stock alerts

---

**Built with ❤️ using Go and modern DevOps practices**