# Go Mobile Recharge API - By Rodrigo Manrique Morante

A professional RESTful API built with Go 1.23 for managing mobile recharge transactions, wallet operations, and user authentication.

## Features

- JWT-based authentication
- User registration and login
- Wallet management (recharge, consume, balance)
- Transaction history
- PostgreSQL database
- Docker support
- Unit tests with testify

## Tech Stack

- **Go** 1.23
- **Gin** - HTTP web framework
- **GORM** - ORM library
- **PostgreSQL** 15 - Database
- **JWT** - Authentication
- **Docker** & **Docker Compose** - Containerization
- **Testify** - Testing framework

## Project Structure

```
go-mobile-recharge-api/
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
├── internal/
│   ├── domain/                     # Domain models
│   │   ├── user.go
│   │   ├── wallet.go
│   │   └── transaction.go
│   ├── repository/                 # Data access layer
│   │   ├── user_repository.go
│   │   ├── wallet_repository.go
│   │   └── transaction_repository.go
│   ├── service/                    # Business logic
│   │   ├── auth_service.go
│   │   ├── wallet_service.go
│   │   ├── transaction_service.go
│   │   ├── wallet_service_test.go
│   │   └── transaction_service_test.go
│   ├── http/                       # HTTP layer
│   │   ├── router.go
│   │   └── handlers/
│   │       ├── auth_handler.go
│   │       ├── wallet_handler.go
│   │       └── transaction_handler.go
│   ├── db/                         # Database configuration
│   │   ├── db.go
│   │   └── migrations/
│   │       └── 001_init.sql
│   └── auth/                       # Authentication
│       └── jwt.go
├── pkg/
│   └── logger/                     # Logging utility
│       └── logger.go
├── deployments/
│   ├── Dockerfile
│   └── docker-compose.yml
├── go.mod
└── README.md
```

## Prerequisites

- **Go** 1.23 or higher
- **Docker** and **Docker Compose**
- **PostgreSQL** 15 (if running without Docker)

## Installation & Setup

### Option 1: Run with Docker (Recommended for Windows)

1. Clone the repository:
```bash
cd go-mobile-recharge-api
```

2. Start the application with Docker Compose:
```bash
docker-compose -f deployments/docker-compose.yml up --build
```

The API will be available at `http://localhost:8080`

### Option 2: Run Locally

1. Install dependencies:
```bash
go mod download
```

2. Set up PostgreSQL database:
```sql
CREATE DATABASE mobile_recharge;
```

3. Set environment variables (optional):
```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=mobile_recharge
export PORT=8080
export JWT_SECRET=your-secret-key
```

4. Run the application:
```bash
go run cmd/api/main.go
```

## API Endpoints

### Health Check
```
GET /health
```

### Authentication

#### Register
```
POST /auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123",
  "name": "John Doe"
}
```

#### Login
```
POST /auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

Response:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "email": "user@example.com",
    "name": "John Doe"
  }
}
```

### Wallet Operations (Protected - Requires JWT)

All wallet endpoints require `Authorization: Bearer <token>` header.

#### Recharge Wallet
```
POST /wallet/recharge
Authorization: Bearer <token>
Content-Type: application/json

{
  "amount": 100.00
}
```

#### Consume from Wallet
```
POST /wallet/consume
Authorization: Bearer <token>
Content-Type: application/json

{
  "amount": 50.00
}
```

#### Get Balance
```
GET /wallet/balance
Authorization: Bearer <token>
```

Response:
```json
{
  "balance": 150.00
}
```

### Transactions (Protected - Requires JWT)

#### Get Transaction History
```
GET /transactions
Authorization: Bearer <token>
```

Response:
```json
[
  {
    "id": 1,
    "user_id": 1,
    "wallet_id": 1,
    "type": "recharge",
    "amount": 100.00,
    "created_at": "2025-11-18T10:00:00Z"
  },
  {
    "id": 2,
    "user_id": 1,
    "wallet_id": 1,
    "type": "consume",
    "amount": 50.00,
    "created_at": "2025-11-18T11:00:00Z"
  }
]
```

## Running Tests

Run all tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test -cover ./...
```

Run specific test:
```bash
go test -v ./internal/service -run TestWalletService_GetBalance
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | Database host | `localhost` |
| `DB_PORT` | Database port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | `postgres` |
| `DB_NAME` | Database name | `mobile_recharge` |
| `PORT` | API server port | `8080` |
| `JWT_SECRET` | JWT secret key | `your-secret-key-change-this-in-production` |

## Docker Commands

### Start services:
```bash
docker-compose -f deployments/docker-compose.yml up -d
```

### Stop services:
```bash
docker-compose -f deployments/docker-compose.yml down
```

### View logs:
```bash
docker-compose -f deployments/docker-compose.yml logs -f
```

### Rebuild and restart:
```bash
docker-compose -f deployments/docker-compose.yml up --build
```

## Database Migrations

Migrations are handled automatically by GORM's AutoMigrate feature when the application starts. The schema is defined in the domain models.

## Testing with cURL

### Register a user:
```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"test@example.com\",\"password\":\"password123\",\"name\":\"Test User\"}"
```

### Login:
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"test@example.com\",\"password\":\"password123\"}"
```

### Recharge (replace TOKEN with your JWT):
```bash
curl -X POST http://localhost:8080/wallet/recharge \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer TOKEN" \
  -d "{\"amount\":100}"
```

### Get balance:
```bash
curl -X GET http://localhost:8080/wallet/balance \
  -H "Authorization: Bearer TOKEN"
```

## Security Considerations

- Passwords are hashed using bcrypt
- JWT tokens expire after 24 hours
- Database credentials should be stored in environment variables
- Change `JWT_SECRET` in production
- Use HTTPS in production
- Implement rate limiting for production use

## Development

### Adding new features:
1. Define domain models in `internal/domain/`
2. Create repository interfaces and implementations in `internal/repository/`
3. Implement business logic in `internal/service/`
4. Add HTTP handlers in `internal/http/handlers/`
5. Register routes in `internal/http/router.go`
6. Write tests in corresponding `_test.go` files

## Troubleshooting

### Database connection issues:
- Ensure PostgreSQL is running
- Check database credentials in environment variables
- Verify database exists: `CREATE DATABASE mobile_recharge;`

### Port already in use:
- Change the `PORT` environment variable
- Or stop the process using port 8080

### Docker issues on Windows:
- Ensure Docker Desktop is running
- Enable WSL 2 integration in Docker Desktop settings
- Restart Docker if containers fail to start

## License

MIT

## Author

Rodrigo Manrique Morante
