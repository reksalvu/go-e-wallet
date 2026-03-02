# Go E-Wallet

A modern, production-ready digital wallet API built with Go, featuring user authentication, balance management, transaction processing, and concurrent webhook handling.

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Architecture](#architecture)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Installation](#installation)
- [Configuration](#configuration)
- [Running the Application](#running-the-application)
- [Docker Deployment](#docker-deployment)
- [Testing](#testing)
- [API Documentation](#api-documentation)
- [Usage Examples](#usage-examples)
- [Key Design Patterns](#key-design-patterns)
- [Performance](#performance)

## Overview

Go E-Wallet is a comprehensive digital wallet backend system that allows users to:
- Create accounts and manage authentication
- Check wallet balance and transaction history
- Perform internal and external transfers
- Process top-up transactions
- Handle payment provider callback webhooks with concurrent processing (simulated)

This project demonstrates clean architecture principles, dependency injection, database transactions, middleware patterns, and concurrent processing in Go.

## Features

### Authentication & Authorization
- **User Registration** - Create new user accounts with email and password
- **User Login** - Authenticate users and receive JWT tokens
- **JWT Authentication** - Secure endpoints with bearer token authentication
- **Profile Management** - Retrieve authenticated user profile information

### Wallet Management
- **Balance Inquiry** - Check current wallet balance
- **Transaction History** - View paginated transaction history
- **Dashboard** - Get wallet summary with transaction statistics

### Transactions
- **Top-up** - Add funds to wallet via various payment methods
- **Internal Transfer** - Transfer funds between internal user wallets
- **External Transfer** - Process withdrawals to external bank accounts
- **Webhook Processing** - Asynchronous webhook handling with concurrent workers

### Advanced Features
- **Database Transactions** - ACID compliance with transaction management
- **Concurrent Processing** - Multi-worker webhook processor for scalability
- **Error Handling** - Comprehensive error messages and validation
- **Request Validation** - Input validation using struct tags
- **Pagination** - Efficient transaction history pagination

## Architecture

The application follows **Clean Architecture** principles with clear separation of concerns:

```
┌─────────────────────────────────────────────────────────────┐
│                       Presentation Layer                    │
│                    (Handlers & HTTP Routes)                 │
└───────────────────────────────┬─────────────────────────────┘
                                │
┌───────────────────────────────▼─────────────────────────────┐
│                      Business Logic Layer                   │
│                     (Services & Use Cases)                  │
└───────────────────────────────┬─────────────────────────────┘
                                │
┌───────────────────────────────▼─────────────────────────────┐
│                          Domain Layer                       │
│                           (Entities)                        │
└───────────────────────────────┬─────────────────────────────┘
                                │
┌───────────────────────────────▼─────────────────────────────┐
│                       Infrastructure Layer                  │
│                    (Database & Repositories)                │
└─────────────────────────────────────────────────────────────┘
```

### Layer Responsibilities

**Presentation Layer** (`handler/`)
- Handles HTTP requests and responses
- Request validation and parameter extraction
- Response formatting

**Business Logic Layer** (`service/`)
- Implements core business rules
- Orchestrates multiple repositories
- Implements workflow logic
- Handles concurrent processing

**Domain Layer** (`domain/`)
- Defines core entities (User, Wallet, Transaction)
- Business rule constants
- Error types specific to domain

**Infrastructure Layer** (`infrastructure/`)
- Database abstractions (PostgreSQL)
- Repository implementations (Data access)
- Connection pooling and transaction management

## Tech Stack

| Component | Technology | Version |
|-----------|-----------|---------|
| **Language** | Go | 1.24.0 |
| **Web Framework** | Gin | 1.11.0 |
| **Database** | PostgreSQL | 12+ |
| **Authentication** | JWT (golang-jwt) | 5.3.1 |
| **Validation** | Validator | 10.27.0 |
| **UUID** | google/uuid | 1.6.0 |
| **Cryptography** | golang.org/x/crypto | 0.48.0 |
| **Testing** | Testify | 1.11.1 |
| **Container** | Docker & Docker Compose | Latest |

## Project Structure

```
go-e-wallet/
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
├── config/                         # Configuration management
├── internal/
│   ├── db/                         # Transaction manager
│   ├── domain/                     # Entities
│   ├── handler/                    # Handlers endpoints
│   ├── infrastructure/
│   │   ├── database/               # Database connection
│   │   └── repository/             # Repository implementations
│   ├── middleware/                 # JWT authentication middleware
│   ├── repository/                 # Repository contracts
│   └── service/                    # Business logic
├── pkg/
│   ├── concurrent/
│   ├── jwt/
└── test/
```

## Installation

### Prerequisites

- **Go** 1.24.0 or higher
- **PostgreSQL** 12 or higher
- **Git**
- **Docker & Docker Compose** (optional, for containerized setup)

### Clone Repository

```bash
git clone https://github.com/reksalvu/go-e-wallet.git
cd go-e-wallet
```

### Install Dependencies

```bash
go mod download
```

Verify installation:
```bash
go mod tidy
```

## Configuration

### Environment Variables

Create a `.env` file in the project root:

```env
# JWT Configuration
JWT_SECRET=very-long-random-secret-key-min-32-chars-2025!!

# Database Configuration
DATABASE_USER=postgres
DATABASE_PASSWORD=your_secure_password
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_NAME=go_e_wallet
```

### Database Setup

1. **Create PostgreSQL Database**

```bash
createdb go_e_wallet
```

2. **Create Tables**

```sql
-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(150) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP NULL
);

-- Wallets table
CREATE TABLE wallets (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL UNIQUE,
    balance NUMERIC(20,2) NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP NULL,
    CONSTRAINT fk_wallet_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);

-- Transactions table
CREATE TABLE transactions (
    id UUID PRIMARY KEY,
    wallet_id UUID NOT NULL,
    transaction_group_id UUID NOT NULL,
    type VARCHAR(50) NOT NULL,
    direction VARCHAR(20) NOT NULL,
    amount NUMERIC(20,2) NOT NULL,
    status VARCHAR(20) NOT NULL,
    reference_id VARCHAR(150) NULL,
    external_bank_name VARCHAR(100) NULL,
    external_account_number VARCHAR(100) NULL,
    description TEXT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP NULL,
    CONSTRAINT fk_transaction_wallet
        FOREIGN KEY (wallet_id)
        REFERENCES wallets(id)
        ON DELETE CASCADE
);

-- Create indexes for better query performance
CREATE INDEX idx_users_deleted_at ON users(deleted_at);
CREATE INDEX idx_wallets_user_id ON wallets(user_id);
CREATE INDEX idx_wallets_deleted_at ON wallets(deleted_at);
CREATE INDEX idx_transactions_wallet_id ON transactions(wallet_id);
CREATE INDEX idx_transactions_group_id ON transactions(transaction_group_id);
CREATE INDEX idx_transactions_status ON transactions(status);
CREATE INDEX idx_transactions_created_at ON transactions(created_at);
CREATE INDEX idx_transactions_deleted_at ON transactions(deleted_at);
```

## Running the Application

### Local Development

```bash
# Start the application
go run cmd/api/main.go
```

The API will be available at `http://localhost:3000`

### Build Executable

```bash
# Build binary for current OS
go build -o bin/go-e-wallet cmd/api/main.go

# Run the built binary
./bin/go-e-wallet
```

## Docker Deployment

### Build Docker Image

```bash
docker build -t go-e-wallet:1.0.0 .
```

### Run with Docker Compose

```bash
# Start the application
docker compose up -d

# View logs
docker compose logs -f go_e_wallet

# Stop services
docker compose stop
```

### Environment Variables in Docker

Edit `docker-compose.yml` to configure:

```yaml
environment:
  DATABASE_USER: postgres
  DATABASE_PASSWORD: your_password
  DATABASE_HOST: host.docker.internal  # For local PostgreSQL
  DATABASE_PORT: 5432
  DATABASE_NAME: go_e_wallet
  JWT_SECRET: your-secret-key
```

## Testing

### Run All Tests

```bash
go test ./test -v
```

### Test Files

- [auth_service_test.go](test/auth_service_test.go) - Authentication service tests
- [wallet_service_test.go](test/wallet_service_test.go) - Wallet service tests
- [mocks.go](test/mocks.go) - Mock implementations for testing

## API Documentation

Full API documentation is available in OpenAPI 3.0 format in [openapi.yaml](openapi.yaml).

### Key Endpoints

#### Authentication

**Register User**
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "SecurePassword123!"
}
```

**Login**
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "SecurePassword123!"
}
```

**Get Profile**
```http
GET /api/v1/me
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```

#### Wallet Operations

**Get Balance**
```http
GET /api/v1/wallet
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```

**Get Transactions**
```http
GET /api/v1/wallet/transactions?page=1&limit=10
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
```

**Create Top-up**
```http
POST /api/v1/wallet/topup
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
Content-Type: application/json

{
  "amount": 100000
}
```

**Webhook Payment Provider Callbacks Simulated (Async)**
```http
POST /api/v1/webhook/payment
Content-Type: application/json

{
  "transaction_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "success"
}
```

**Internal Transfer**
```http
POST /api/v1/wallet/transfer/internal
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
Content-Type: application/json

{
  "receiver_email": "jane@example.com",
  "amount": 50000,
  "description": "Payment for services"
}
```

**External Transfer**
```http
POST /api/v1/wallet/transfer/external
Authorization: Bearer eyJhbGciOiJIUzI1NiIs...
Content-Type: application/json

{
  "bank_name": "BCA",
  "account_number": "1234567890",
  "amount": 100000,
  "description": "Bill payment"
}
```

## Usage Examples

### Using cURL

```bash
# Register a new user
curl -X POST http://localhost:3000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "SecurePassword123!"
  }'

# Login
curl -X POST http://localhost:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "SecurePassword123!"
  }'

# Get wallet balance (replace TOKEN with actual JWT)
curl -X GET http://localhost:3000/api/v1/wallet \
  -H "Authorization: Bearer TOKEN"

# Create top-up
curl -X POST http://localhost:3000/api/v1/wallet/topup \
  -H "Authorization: Bearer TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 100000
  }'
```

### Using Postman

1. Import the OpenAPI spec from `openapi.yaml`
2. Set up environment variables:
   - `baseUrl`: `http://localhost:3000`
   - `bearerToken`: Your JWT token from login response
3. Use the `{{bearerToken}}` variable in Authorization header

## Key Design Patterns

### Dependency Injection
All dependencies are injected through constructors, making the code testable and flexible:

```go
// Services receive their dependencies
authService := service.NewAuthService(txManager, userRepository, cfg.JWTSecret)
authHandler := handler.NewAuthHandler(authService)
```

### Repository Pattern
Abstracts data access logic behind interfaces:

```go
type UserRepository interface {
    Save(ctx context.Context, tx *sql.Tx, user *domain.User) error
    FindByEmail(ctx context.Context, tx *sql.Tx, email string) (*domain.User, error)
}
```

### Middleware Pattern
HTTP middleware for cross-cutting concerns:

```go
protected := r.Group("/api")
protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
```

### Concurrent Processing
Multi-worker pattern for async webhook handling:

```go
webhookProcessor := service.NewWebhookProcessor(walletService)
webhookProcessor.Start(ctx, 5) // 5 concurrent workers
```

### Transaction Management
Database transactions for data consistency:

```go
tx := txManager.BeginTx(ctx)
defer tx.Rollback(ctx)
// ... operations ...
tx.Commit(ctx)
```

### Error Handling

The application uses structured error handling with custom error types:

```go
// Domain errors
var (
    ErrWalletNotFound = &Error{
		Code:    "wallet_not_found",
		Message: "wallet not found",
	}
)

// Service errors
var (
	ErrInsufficientBalance = &Error{
		Code:    "insufficient_balance",
		Message: "insufficient balance",
	}
)
```

## Performance

1. **Database Indexes** - Optimized indexes on frequently queried columns
2. **Connection Pooling** - PostgreSQL connection pool management
3. **Concurrent Webhooks** - Multi-worker processing for scalability
4. **Pagination** - Transaction history with efficient pagination
5. **Transaction Batching** - Grouped operations for reduced database round-trips
---
