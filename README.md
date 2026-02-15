# User Management API

A clean and simple user management backend built with Go, MongoDB, and JWT authentication.

## Project Structure

```
.
├── main.go                 # Application entry point
├── config/
│   └── config.go          # Database and app configuration
├── models/
│   └── user.go            # Data models
├── repository/
│   └── user_repository.go # Database operations
├── service/
│   └── user_service.go    # Business logic
├── handlers/
│   └── user_handler.go    # HTTP handlers
├── middleware/
│   └── auth_middleware.go # JWT authentication middleware
└── utils/
    ├── jwt.go             # JWT token utilities
    └── password.go        # Password hashing utilities
```

## Prerequisites

- Go 1.21 or higher
- MongoDB running on `mongodb://localhost:27017`

## Setup

1. Install dependencies:
```bash
go mod download
```

2. Start MongoDB (if not already running):
```bash
mongod
```

3. Run the application:
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### 1. Create User (for testing)
```
POST /api/users
```

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123",
  "name": "John Doe"
}
```

**Response:**
```json
{
  "id": "507f1f77bcf86cd799439011",
  "email": "user@example.com",
  "name": "John Doe",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### 2. Sign In
```
POST /api/signin
```

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "507f1f77bcf86cd799439011",
    "email": "user@example.com",
    "name": "John Doe",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

### 3. Get User (Protected)
```
GET /api/users/{id}
```

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "id": "507f1f77bcf86cd799439011",
  "email": "user@example.com",
  "name": "John Doe",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### 4. Update User (Protected)
```
PUT /api/users/{id}
```

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "name": "Jane Doe",
  "email": "jane@example.com"
}
```

**Response:**
```json
{
  "id": "507f1f77bcf86cd799439011",
  "email": "jane@example.com",
  "name": "Jane Doe",
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### 5. List Users (Protected)
```
GET /api/users
GET /api/users?email=search_term
```

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
[
  {
    "id": "507f1f77bcf86cd799439011",
    "email": "user@example.com",
    "name": "John Doe",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
]
```

## Testing with cURL

### Create a user:
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123","name":"Test User"}'
```

### Sign in:
```bash
curl -X POST http://localhost:8080/api/signin \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
```

### Get user (replace {id} and {token}):
```bash
curl -X GET http://localhost:8080/api/users/{id} \
  -H "Authorization: Bearer {token}"
```

### Update user:
```bash
curl -X PUT http://localhost:8080/api/users/{id} \
  -H "Authorization: Bearer {token}" \
  -H "Content-Type: application/json" \
  -d '{"name":"Updated Name"}'
```

### List users:
```bash
curl -X GET http://localhost:8080/api/users \
  -H "Authorization: Bearer {token}"
```

### Search users by email:
```bash
curl -X GET "http://localhost:8080/api/users?email=test" \
  -H "Authorization: Bearer {token}"
```

## Features

- Clean layered architecture (Handler -> Service -> Repository)
- JWT-based authentication
- Password hashing with bcrypt
- Input validation
- Meaningful error responses
- Email search functionality
- MongoDB integration

## Configuration

You can modify the configuration in [config/config.go](config/config.go):
- `MongoURI`: MongoDB connection string
- `DBName`: Database name
- `JWTSecret`: Secret key for JWT (change in production)
- `ServerPort`: Server port
