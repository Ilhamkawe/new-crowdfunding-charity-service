# Crowdfunding Backend API

A RESTful API for crowdfunding platform built with Go, Gin Gonic, GORM, and PostgreSQL using Clean Architecture principles.

## Features

- 🏗️ **Clean Architecture** - Separated layers for better maintainability
- 🔐 **JWT Authentication** - Secure authentication system
- 👤 **User Management** - User registration, login, profile management
- 🎯 **Campaign Management** - Create, read, update, delete campaigns
- 🗃️ **Database Migration** - Automatic database schema migration
- 📊 **Pagination** - Efficient data pagination
- 🔍 **Search** - Campaign search functionality
- 🛡️ **Middleware** - CORS, Auth, Logging middleware
- 📝 **Validation** - Request validation with proper error messages
- 🐳 **Docker Ready** - Containerized deployment
- 📖 **API Documentation** - Well-documented endpoints

## Project Structure

```
crowdfunding-be/
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
├── config/
│   └── config.go                   # Configuration management
├── internal/
│   ├── domain/
│   │   ├── entity/                 # Domain entities
│   │   │   ├── user.go
│   │   │   ├── campaign.go
│   │   │   ├── campaign_image.go
│   │   │   └── transaction.go
│   │   └── repository/             # Repository interfaces
│   │       ├── user_repository.go
│   │       ├── campaign_repository.go
│   │       └── transaction_repository.go
│   ├── usecase/                    # Business logic
│   │   ├── user_usecase.go
│   │   └── campaign_usecase.go
│   └── infrastructure/
│       ├── persistence/            # Database implementations
│       │   ├── user_repository.go
│       │   ├── campaign_repository.go
│       │   └── transaction_repository.go
│       └── http/
│           ├── handler/            # HTTP handlers
│           │   ├── user_handler.go
│           │   └── campaign_handler.go
│           ├── middleware/         # HTTP middlewares
│           │   ├── auth.go
│           │   ├── cors.go
│           │   └── logger.go
│           └── router/
│               └── router.go       # Route definitions
├── pkg/
│   ├── database/
│   │   └── postgres.go            # Database connection
│   ├── logger/
│   │   └── logger.go              # Logging utilities
│   └── response/
│       └── response.go            # Response formatters
├── docs/                          # Documentation
├── .env.example                   # Environment variables example
├── Dockerfile                     # Docker configuration
├── Makefile                       # Build automation
├── go.mod                         # Go modules
└── README.md                      # Project documentation
```

## Getting Started

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 13 or higher
- Make (optional, for using Makefile commands)

### Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd crowdfunding-be
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Setup environment variables**
   ```bash
   cp env.example .env
   ```
   
   Edit `.env` file with your database credentials and other configurations.

4. **Setup PostgreSQL database**
   ```sql
   CREATE DATABASE crowdfunding_db;
   ```

5. **Run the application**
   ```bash
   go run cmd/api/main.go
   ```
   
   Or using Makefile:
   ```bash
   make run
   ```

The API will start on `http://localhost:8080`

### Using Docker

1. **Build the Docker image**
   ```bash
   make docker-build
   ```

2. **Run with Docker**
   ```bash
   make docker-run
   ```

## Environment Variables

Create a `.env` file based on `env.example`:

```env
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=crowdfunding_db
DB_SSLMODE=disable

# Server Configuration
SERVER_HOST=localhost
SERVER_PORT=8080
GIN_MODE=debug
SERVER_READ_TIMEOUT=10s
SERVER_WRITE_TIMEOUT=10s

# JWT Configuration
JWT_SECRET=your-super-secret-key-change-this-in-production
JWT_EXPIRES_IN=24h
```

## API Endpoints

### Authentication

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Register new user |
| POST | `/api/v1/auth/login` | User login |

### Users

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/users/profile` | Get user profile | ✅ |
| PUT | `/api/v1/users/profile` | Update profile | ✅ |
| PUT | `/api/v1/users/password` | Change password | ✅ |
| GET | `/api/v1/users/campaigns` | Get user's campaigns | ✅ |

### Campaigns

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/campaigns` | Get all campaigns | ❌ |
| GET | `/api/v1/campaigns/:id` | Get campaign by ID/slug | ❌ |
| POST | `/api/v1/campaigns` | Create campaign | ✅ |
| PUT | `/api/v1/campaigns/:id` | Update campaign | ✅ |
| DELETE | `/api/v1/campaigns/:id` | Delete campaign | ✅ |

### Admin

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| GET | `/api/v1/admin/users` | Get all users | ✅ (Admin) |

### Health Check

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | API health status |

## Request/Response Examples

### Register User

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

**Response:**
```json
{
  "meta": {
    "message": "User registered successfully",
    "code": 201,
    "status": "success"
  },
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "name": "John Doe",
    "email": "john@example.com",
    "role": "user",
    "created_at": "2023-01-01T00:00:00Z"
  }
}
```

### Login

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

**Response:**
```json
{
  "meta": {
    "message": "Login successful",
    "code": 200,
    "status": "success"
  },
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

### Create Campaign

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/campaigns \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-jwt-token>" \
  -d '{
    "name": "Help Build a School",
    "short_description": "Building a school for underprivileged children",
    "description": "This campaign aims to raise funds to build a school...",
    "goal_amount": 50000,
    "perks": "Thank you note, Certificate of appreciation"
  }'
```

## Available Make Commands

```bash
make run           # Run the application
make build         # Build the application
make test          # Run tests
make test-coverage # Run tests with coverage
make clean         # Clean build artifacts
make fmt           # Format code
make lint          # Lint code (requires golangci-lint)
make deps          # Download dependencies
make docker-build  # Build Docker image
make docker-run    # Run Docker container
make dev-setup     # Setup development environment
make help          # Show available commands
```

## Testing

Run tests:
```bash
make test
```

Run tests with coverage:
```bash
make test-coverage
```

## Architecture

This project follows Clean Architecture principles:

- **Domain Layer**: Contains business entities and repository interfaces
- **Use Case Layer**: Contains application business logic
- **Infrastructure Layer**: Contains external concerns (database, HTTP, etc.)
- **Presentation Layer**: Contains HTTP handlers and routing

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

If you have any questions or need help with setup, please open an issue in the repository.
