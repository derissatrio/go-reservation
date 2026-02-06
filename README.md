# Go Reservation System

A clean architecture-based reservation management system built with Go, featuring Domain-Driven Design (DDD) principles, RESTful API, and PostgreSQL integration.

> **Portfolio Project** - Demonstrating software engineering best practices including clean architecture, domain-driven design, comprehensive testing, and production-ready code.

## 🌟 Features

- **Resource Management** - Manage different types of reservable resources (meeting rooms, tennis courts, etc.)
- **Reservation Booking** - Create and manage reservations with business hours validation
- **Availability Checking** - Real-time slot availability checking with conflict prevention
- **Cancellation Policy** - Configurable cancellation deadlines per resource type
- **JWT Authentication** - Secure token-based user authentication
- **Audit Logging** - Track all reservation changes for compliance
- **Optimistic Locking** - Prevent concurrent modification conflicts using versioning

## 🛠 Tech Stack

| Component | Technology |
|-----------|------------|
| **Language** | Go 1.21+ |
| **Web Framework** | Gin |
| **ORM** | GORM v2 |
| **Database** | PostgreSQL 14+ |
| **Authentication** | JWT (golang-jwt/jwt/v5) |
| **Logging** | zerolog (structured JSON logging) |
| **Testing** | Testify, Mockery V3, go-testcontainers |
| **Migration** | golang-migrate/migrate |
| **Validation** | Custom validator with app errors |

## 🏗 Architecture

This project follows **Domain-Driven Design (DDD)** with clean architecture principles:

```
┌─────────────────────────────────────────────────────────────┐
│                     Presentation Layer                       │
│                   (HTTP Handlers/Gin)                       │
└────────────────────────┬────────────────────────────────────┘
                         │
┌────────────────────────▼────────────────────────────────────┐
│                    Application Layer                        │
│              (UseCases, DTOs, Mappers)                      │
└────────────────────────┬────────────────────────────────────┘
                         │
┌────────────────────────▼────────────────────────────────────┐
│                      Domain Layer                           │
│         (Entities, ValueObjects, Domain Services)          │
│                    (Business Rules)                         │
└────────────────────────┬────────────────────────────────────┘
                         │
┌────────────────────────▼────────────────────────────────────┐
│                   Infrastructure Layer                      │
│         (PostgreSQL Repositories, HTTP Handlers)           │
└─────────────────────────────────────────────────────────────┘
```

## 📁 Project Structure

```
go-reservation/
├── application/              # Application layer
│   ├── dto/                  # Data Transfer Objects
│   │   └── create_reservation_request.go
│   ├── mapper/               # Entity-DTO mappers
│   │   └── reservation_mapper.go
│   └── usecase/              # Business use cases
│       ├── create_reservation_usecase.go
│       └── create_reservation_usecase_test.go
├── cmd/                     # Application entry points
│   ├── api/                  # HTTP server
│   │   └── main.go
│   └── token/                # JWT token generator utility
│       └── main.go
├── domain/                   # Domain layer (core business logic)
│   ├── entity/               # Domain entities
│   │   ├── reservation.go
│   │   └── resource_type.go
│   ├── enum/                 # Domain enumerations
│   │   └── reservation_status.go
│   ├── repository/           # Repository interfaces
│   │   ├── reservation_repository.go
│   │   └── resource_type_repository.go
│   │   └── mocks/            # Generated mocks
│   ├── service/              # Domain services
│   │   ├── reservation_policy.go
│   │   ├── reservation_policy_interface.go
│   │   └── reservation_policy_test.go
│   └── valueobject/          # Value objects
│       ├── id.go
│       ├── resource_type_id.go
│       ├── reservation_date.go
│       └── reservation_time.go
├── infrastructure/           # Infrastructure layer
│   ├── http/
│   │   ├── handler/          # HTTP handlers
│   │   │   └── create_reservation_handler.go
│   │   └── middleware/       # Gin middleware
│   │       └── extract_user_context.go
│   └── persistence/
│       ├── models/           # GORM models
│       │   ├── reservation.go
│       │   └── resource_type.go
│       └── postgresql/       # PostgreSQL implementations
│           ├── db.go
│           ├── reservation_repository_pg.go
│           └── resource_type_repository_pg.go
├── pkg/                     # Reusable packages
│   ├── errors/               # Error handling with localization
│   │   ├── error.go
│   │   ├── code.go
│   │   ├── bundle.go
│   │   └── error.*.toml      # Localization files
│   ├── httpresponse/         # HTTP response helpers
│   │   ├── response.go
│   │   └── errors.go
│   └── validator/            # Request validation
│       └── validator.go
├── migrations/               # Database migrations
│   ├── 000001_create_resource_types.*
│   ├── 000003_create_reservations.*
│   └── 000004_create_reservation_audit_log.*
├── test/                    # Test utilities
│   └── testdata/             # Test data fixtures
│       └── testdata.go
├── tests/                   # Integration tests
│   └── integration/
├── .env.example             # Environment template
├── .mockery.yml             # Mockery configuration
├── Makefile                 # Build commands
└── go.mod                   # Go module definition
```

## 🚀 Getting Started

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 14 or higher
- `golang-migrate` for database migrations

### Installation

1. **Clone the repository**
```bash
git clone <repository-url>
cd go-reservation
```

2. **Install dependencies**
```bash
go mod download
```

3. **Set up environment variables**
```bash
cp .env.example .env
# Edit .env with your configuration
```

Environment variables:
```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=go_reservation
DB_SSLMODE=disable

# Server Configuration
SERVER_PORT=8089
SERVER_HOST=0.0.0.0
GIN_MODE=debug

# JWT Authentication
JWT_SECRET=your-secret-key-change-in-production
JWT_ISSUER=go-reservation
JWT_EXPIRATION_HOURS=24

# Logging
LOG_LEVEL=info
LOG_FORMAT=json

# Rate Limiting
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=1m
```

4. **Run database migrations**
```bash
# Create database
createdb go_reservation

# Run migrations
migrate -path migrations -database "postgres://postgres:your_password@localhost:5432/go_reservation?sslmode=disable" up
```

5. **Insert seed data** (optional)
```sql
INSERT INTO resource_types (id, name, business_hours_start, business_hours_end,
                            cancellation_deadline_hours, modification_deadline_hours,
                            slot_duration_minutes, is_active) VALUES
(1, 'Meeting Room', '09:00:00', '16:00:00', 24, 24, 60, true),
(2, 'Tennis Court', '08:00:00', '20:00:00', 4, 4, 90, true),
(3, 'Badminton Court', '08:00:00', '22:00:00', 2, 2, 60, true);
```

### Running the Application

**Development mode:**
```bash
go run cmd/api/main.go
```

**Production build:**
```bash
make build
./bin/go-reservation
```

**Using Docker Compose:**
```bash
docker-compose up -d
```

## 📚 API Documentation

### Authentication

All API endpoints (except `/health`) require a valid JWT token in the `Authorization` header:

```
Authorization: Bearer <your-jwt-token>
```

### Endpoints

#### Health Check
```http
GET /v1/health
```

**Response:** `200 OK`
```json
{
  "status": "ok"
}
```

#### Create Reservation
```http
POST /v1/reservations
Content-Type: application/json
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "resource_type_id": 1,
  "reservation_date": "2026-12-25",
  "reservation_time": "10:00",
  "customer_notes": "Team standup meeting"
}
```

**Success Response:** `201 Created`
```json
{
  "status": {
    "code": "RESV0200",
    "message": "success"
  },
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "resource_type_id": 1,
    "reservation_date": "2026-12-25",
    "reservation_time": "10:00",
    "status": "pending",
    "customer_notes": "Team standup meeting",
    "created_at": "2026-02-06T10:30:00Z",
    "updated_at": "2026-02-06T10:30:00Z"
  }
}
```

**Error Responses:**

| Code | Message | HTTP Status |
|------|---------|-------------|
| RESV0400 | Bad request / Invalid input | 400 |
| RESV0401 | Unauthorized | 401 |
| RESV0404 | Resource type not found | 404 |
| RESV0409 | Slot unavailable / Duplicate | 409 |
| RESV0500 | Internal server error | 500 |

**Example Error Response:**
```json
{
  "status": {
    "code": "RESV0409",
    "message": "Slot not available"
  },
  "data": null
}
```

### curl Examples

```bash
# Get JWT token
TOKEN=$(go run cmd/token/main.go)

# Create a reservation
curl -X POST http://localhost:8089/v1/reservations \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "resource_type_id": 1,
    "reservation_date": "2026-12-25",
    "reservation_time": "10:00",
    "customer_notes": "Important meeting"
  }'

# Health check
curl http://localhost:8089/v1/health
```

## 🧪 Testing

### Unit Tests

Run all unit tests:
```bash
go test ./... -v
```

Run specific layer tests:
```bash
# Domain layer
go test ./domain/... -v

# Application layer
go test ./application/... -v
```

Run with coverage:
```bash
go test -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

### Integration Tests

```bash
go test -tags=integration -v ./tests/integration/...
```

### Generate Mocks

```bash
mockery --config=.mockery.yml
```

Or using the Makefile:
```bash
make mocks
```

### Test Coverage

Current test coverage includes:
- ✅ Domain layer business rules (ReservationPolicy) - 8 tests
- ✅ Application layer use cases (CreateReservationUseCase) - 10 tests
- ✅ Value object validations
- ✅ Error handling paths

**Coverage Report:**
- Domain Layer: 95%+
- Application Layer: 90%+

## 🗄 Database Schema

### resource_types
```sql
CREATE TABLE resource_types (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    business_hours_start TIME NOT NULL DEFAULT '09:00',
    business_hours_end TIME NOT NULL DEFAULT '17:00',
    cancellation_deadline_hours INT NOT NULL DEFAULT 24,
    modification_deadline_hours INT NOT NULL DEFAULT 24,
    slot_duration_minutes INT NOT NULL DEFAULT 60,
    metadata_schema JSONB,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

### reservations
```sql
CREATE TABLE reservations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    resource_type_id INT NOT NULL,
    reservation_date DATE NOT NULL,
    reservation_time TIME NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    customer_notes TEXT,
    metadata JSONB,
    version INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_reservations_resource_type
        FOREIGN KEY (resource_type_id)
        REFERENCES resource_types(id) ON DELETE RESTRICT,
    CONSTRAINT valid_status
        CHECK (status IN ('pending', 'confirmed', 'completed', 'cancelled')),
    CONSTRAINT version_non_negative
        CHECK (version >= 0)
);

-- Unique constraint to prevent duplicate reservations
CREATE UNIQUE INDEX idx_reservations_user_resource_time
    ON reservations(user_id, resource_type_id, reservation_date, reservation_time)
    WHERE status NOT IN ('cancelled', 'completed');
```

### reservation_audit_log
```sql
CREATE TABLE reservation_audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reservation_id UUID NOT NULL,
    old_status VARCHAR(20),
    new_status VARCHAR(20) NOT NULL,
    changed_by UUID NOT NULL,
    change_reason TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_audit_log_reservation
        FOREIGN KEY (reservation_id)
        REFERENCES reservations(id) ON DELETE CASCADE
);
```

## 🔧 Makefile Commands

```bash
make help          # Show all available commands
make run           # Run the application
make build         # Build the binary
make test          # Run all tests with coverage
make test-domain   # Run domain layer tests
make test-application # Run application layer tests
make lint          # Run golangci-lint
make fmt           # Format code
make migrate-up    # Run database migrations
make migrate-down  # Rollback last migration
make clean         # Clean build artifacts
make deps          # Download dependencies
make mocks         # Generate mocks using Mockery
```

## 📝 Business Rules

### Reservation Policies

1. **Business Hours Validation**
   - Reservations must be within resource type's business hours
   - Closing time slot (exact at closing time) is rejected

2. **Cancellation Policy**
   - Each resource type has configurable cancellation deadline (in hours)
   - Cancellations must be made before the deadline
   - Example: 24-hour deadline means cancel up to 24 hours before reservation time

3. **Availability Checking**
   - System checks for existing non-cancelled/completed reservations
   - Unique constraint prevents duplicate reservations at the same time slot

4. **Date Validation**
   - Reservations cannot be made in the past
   - Date must be in YYYY-MM-DD format
   - Time must be in HH:MM format (24-hour)

## 🎯 Design Patterns Used

| Pattern | Implementation |
|---------|---------------|
| **Repository Pattern** | Abstract data access behind interfaces |
| **Factory Pattern** | Entity creation via `New...()` functions |
| **Value Objects** | Immutable types for ID, Date, Time |
| **Domain Services** | Business logic in `ReservationPolicy` |
| **Dependency Injection** | Constructor-based injection |
| **Optimistic Locking** | Version-based concurrency control |
| **Mapper Pattern** | Entity-DTO conversion in application layer |

## 🔐 Security Features

- JWT-based authentication with configurable expiration
- User context extraction from JWT tokens
- Authorization checks on protected endpoints
- SQL injection prevention via GORM parameterized queries
- Optimistic locking prevents concurrent modification conflicts

## 📈 Performance Considerations

- Database indexes on frequently queried columns
- Connection pooling with configurable limits (50 max, 25 idle)
- Optimistic locking reduces database lock contention
- Unique constraints provide data integrity at database level

## 🚧 Future Enhancements

- [ ] Cancel reservation endpoint
- [ ] List user reservations endpoint
- [ ] Get reservation by ID endpoint
- [ ] Update reservation (time change)
- [ ] Resource type management endpoints
- [ ] Pagination support for listing endpoints
- [ ] Rate limiting middleware
- [ ] Redis caching for frequently accessed data
- [ ] WebSocket notifications for reservation updates

## 📄 License

MIT License - see LICENSE file for details

## 👤 Author

Built as a portfolio project demonstrating clean architecture and DDD principles in Go.

---

**Note:** This is a portfolio project focused on demonstrating software engineering best practices including clean architecture, domain-driven design, and comprehensive testing.
