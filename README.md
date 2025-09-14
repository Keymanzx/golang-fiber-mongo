# Go Fiber MongoDB CRUD API with JWT Authentication

A RESTful API built with Go Fiber, MongoDB, and JWT authentication featuring complete user CRUD operations with password hashing.

## Features

- ✅ User CRUD operations
- ✅ JWT Authentication & Authorization
- ✅ Password hashing with bcrypt
- ✅ MongoDB integration
- ✅ Input validation
- ✅ Error handling
- ✅ CORS support
- ✅ Structured logging with Fiber middleware
- ✅ Custom application logger with log levels
- ✅ Environment-based log level configuration

## Setup

1. **Clone and install dependencies:**
```bash
go mod tidy
```

2. **Set up environment variables:**
```bash
cp .env.example .env
# Edit .env with your MongoDB connection details
```

3. **Run the application:**
```bash
go run main.go
```

## API Endpoints

### Public Endpoints

#### Health Check
```http
GET /api/v1/health
```

#### Register User
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com", 
  "password": "password123"
}
```

#### Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "password123"
}
```

### Protected Endpoints (Require JWT Token)

Add `Authorization: Bearer <token>` header to all protected requests.

#### Get Profile
```http
GET /api/v1/auth/profile
Authorization: Bearer <jwt_token>
```

#### Get All Users
```http
GET /api/v1/users
Authorization: Bearer <jwt_token>
```

#### Get User by ID
```http
GET /api/v1/users/{id}
Authorization: Bearer <jwt_token>
```

#### Update User
```http
PUT /api/v1/users/{id}
Authorization: Bearer <jwt_token>
Content-Type: application/json

{
  "name": "Jane Doe"
}
```

#### Delete User
```http
DELETE /api/v1/users/{id}
Authorization: Bearer <jwt_token>
```

## Example Usage

1. **Register a new user:**
```bash
curl -X POST http://localhost:3000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

2. **Login to get JWT token:**
```bash
curl -X POST http://localhost:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

3. **Use token to access protected routes:**
```bash
curl -X GET http://localhost:3000/api/v1/auth/profile \
  -H "Authorization: Bearer <your_jwt_token>"
```

## Project Structure

```
├── main.go
├── src/
│   ├── config/
│   │   └── mongo.go          # MongoDB connection
│   ├── middleware/
│   │   └── auth.go           # JWT middleware
│   ├── model/
│   │   └── user.go           # User model
│   ├── module/
│   │   ├── auth/
│   │   │   ├── auth_ctl.go   # Auth controller
│   │   │   └── auth_srv.go   # Auth service
│   │   ├── health/
│   │   │   └── health_ctl.go # Health controller
│   │   └── user/
│   │       ├── user_ctl.go   # User controller
│   │       ├── user_dto.go   # User DTOs
│   │       ├── user_rep.go   # User repository
│   │       └── user_srv.go   # User service
│   ├── routes/
│   │   └── routes.go         # Route definitions
│   └── utils/
│       ├── jwt.go            # JWT utilities
│       └── password.go       # Password hashing
└── .env.example              # Environment variables template
```

## Environment Variables

- `MONGO_URI`: MongoDB connection string (default: mongodb://localhost:27017)
- `MONGO_DB`: Database name (default: gofiber_app)
- `JWT_SECRET`: Secret key for JWT signing (required for production)
- `PORT`: Server port (default: 3000)
- `LOG_LEVEL`: Logging level (DEBUG, INFO, WARN, ERROR - default: INFO)

## Security Features

- Passwords are hashed using bcrypt before storage
- JWT tokens expire after 24 hours
- Password fields are excluded from JSON responses
- Input validation on all endpoints
- Protected routes require valid JWT tokens

## Logging Features

The application includes comprehensive logging with:

### Fiber HTTP Middleware Logger
- Logs all HTTP requests with timestamp, status, method, path, IP, and latency
- Custom format: `[timestamp] status - method path - ip - latency`

### Custom Application Logger
- Structured logging with different levels: DEBUG, INFO, WARN, ERROR
- Environment-based log level configuration
- Used throughout the application for:
  - Database connection status
  - User registration and login events
  - Authentication failures
  - Error tracking
  - Debug information

### Log Level Configuration
Set the `LOG_LEVEL` environment variable to control logging verbosity:
- `DEBUG`: All logs including debug information
- `INFO`: General information, warnings, and errors (default)
- `WARN`: Warnings and errors only
- `ERROR`: Errors only

Example logs:
```
[2024-01-15 10:30:45] INFO - 🚀 Server starting on port 3000
[2024-01-15 10:30:45] INFO - ✅ Connected to MongoDB: mongodb://localhost:27017, Database: gofiber_app
[2024-01-15 10:31:02] 201 - POST /api/v1/auth/register - 127.0.0.1 - 45ms
[2024-01-15 10:31:02] INFO - User registration attempt for email: john@example.com
[2024-01-15 10:31:02] INFO - User registered successfully: john@example.com
```