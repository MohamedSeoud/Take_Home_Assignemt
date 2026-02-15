# File Documentation - User Management API

This document provides detailed information about each file in the project, including its purpose, key components, and how it fits into the overall architecture.

---

## Table of Contents

1. [main.go](#maingo)
2. [config/config.go](#configconfiggo)
3. [models/user.go](#modelsusergo)
4. [repository/user_repository.go](#repositoryuser_repositorygo)
5. [service/user_service.go](#serviceuser_servicego)
6. [handlers/user_handler.go](#handlersuser_handlergo)
7. [middleware/auth_middleware.go](#middlewareauth_middlewarego)
8. [utils/password.go](#utilspasswordgo)
9. [utils/jwt.go](#utilsjwtgo)

---

## main.go

**Location:** `/main.go`

**Purpose:** Application entry point and initialization

**Description:**
The main.go file is the entry point for the entire application. It orchestrates the initialization of all components and sets up the HTTP server.

**Key Responsibilities:**
- Load application configuration
- Establish MongoDB database connection
- Initialize all layers using dependency injection pattern
- Configure HTTP routes (public and protected)
- Start the HTTP server on port 8080

**Architecture Pattern:**
Implements dependency injection by creating instances in the correct order:
```
Config → Database → Repository → Service → Handler → Router → Server
```

**Routes Configuration:**

**Public Routes (No Authentication):**
- `POST /api/signin` - User authentication
- `POST /api/users` - User registration

**Protected Routes (JWT Required):**
- `GET /api/users/{id}` - Get user by ID
- `PUT /api/users/{id}` - Update user
- `GET /api/users` - List users with optional email search

**Code Example:**
```go
// Dependency injection flow
userRepo := repository.NewUserRepository(db)
userService := service.NewUserService(userRepo, cfg.JWTSecret)
userHandler := handlers.NewUserHandler(userService)
```

---

## config/config.go

**Location:** `/config/config.go`

**Purpose:** Application configuration and database connectivity

**Description:**
Handles all configuration settings for the application and provides MongoDB connection functionality.

**Key Components:**

### Config Struct
Holds all application configuration:
- `MongoURI`: MongoDB connection string (default: mongodb://localhost:27017)
- `DBName`: Database name (default: usermanagement)
- `JWTSecret`: Secret key for signing JWT tokens
- `ServerPort`: HTTP server port (default: 8080)

### Functions

**NewConfig()**
- Creates a new Config instance with default values
- For production: Should be modified to read from environment variables
- Returns: `*Config`

**ConnectDB(config *Config)**
- Establishes connection to MongoDB
- Uses 10-second timeout for connection
- Validates connection with ping
- Returns: `*mongo.Client` and error

**Usage Example:**
```go
cfg := config.NewConfig()
client, err := config.ConnectDB(cfg)
if err != nil {
    log.Fatal("Failed to connect to database:", err)
}
```

**Production Considerations:**
- Move configuration to environment variables
- Use secure JWT secret (minimum 256 bits)
- Consider using configuration files or vault systems

---

## models/user.go

**Location:** `/models/user.go`

**Purpose:** Data models and Data Transfer Objects (DTOs)

**Description:**
Defines all data structures used throughout the application for database operations and API communication.

**Key Structures:**

### User
The main user entity stored in MongoDB.

**Fields:**
- `ID`: MongoDB ObjectID (excluded from JSON when empty)
- `Email`: User's email address
- `Password`: Bcrypt hashed password (excluded from JSON responses)
- `Name`: User's full name
- `CreatedAt`: Account creation timestamp
- `UpdatedAt`: Last modification timestamp

**Tags:**
- `json` tags: Control JSON serialization/deserialization
- `bson` tags: Control MongoDB document mapping

### SignInRequest
Request payload for authentication.

**Fields:**
- `Email`: User's email
- `Password`: Plain text password

### SignInResponse
Response for successful authentication.

**Fields:**
- `Token`: JWT token (valid 24 hours)
- `User`: User object (password excluded)

### UpdateUserRequest
Request payload for updating user information.

**Fields:**
- `Name`: New name (optional)
- `Email`: New email (optional)

### ErrorResponse
Standardized error response format.

**Fields:**
- `Error`: Human-readable error message

**Security Note:**
The `Password` field uses `json:"-"` tag to ensure passwords are never included in JSON responses.

---

## repository/user_repository.go

**Location:** `/repository/user_repository.go`

**Purpose:** Data access layer for user operations

**Description:**
Implements the repository pattern to abstract MongoDB operations. Provides a clean interface for database operations that can be easily tested or swapped.

**Architecture Pattern:** Repository Pattern

**Interface: UserRepository**

Defines contract for user data operations:
- `Create(ctx, user)` - Insert new user
- `FindByEmail(ctx, email)` - Find user by email
- `FindByID(ctx, id)` - Find user by MongoDB ID
- `Update(ctx, id, user)` - Update user information
- `List(ctx, emailSearch)` - List users with optional filter

**Implementation: userRepository**

### Create(ctx, user)
- Sets `CreatedAt` and `UpdatedAt` timestamps
- Inserts user into "users" collection
- Updates user object with generated MongoDB ObjectID
- Returns: error if any

### FindByEmail(ctx, email)
- Case-sensitive email lookup
- Returns: `*models.User` or `mongo.ErrNoDocuments` if not found

### FindByID(ctx, id)
- Converts hex string to MongoDB ObjectID
- Returns: `*models.User` or error

### Update(ctx, id, user)
- Updates only `name` and `email` fields
- Automatically updates `UpdatedAt` timestamp
- Uses MongoDB `$set` operator to update specific fields
- Returns: error if any

### List(ctx, emailSearch)
- If `emailSearch` is empty: returns all users
- If provided: performs case-insensitive regex search
- Returns: `[]models.User` (empty slice if none found)

**Example Usage:**
```go
userRepo := repository.NewUserRepository(db)
user, err := userRepo.FindByEmail(ctx, "user@example.com")
```

---

## service/user_service.go

**Location:** `/service/user_service.go`

**Purpose:** Business logic layer for user operations

**Description:**
Implements business logic, validation, and orchestrates operations between handlers and repository. Acts as the brain of the application.

**Architecture Pattern:** Service Layer Pattern

**Interface: UserService**

Defines contract for business operations:
- `SignIn(ctx, email, password)` - Authenticate user
- `GetUser(ctx, id)` - Retrieve user by ID
- `UpdateUser(ctx, id, req)` - Update user information
- `ListUsers(ctx, emailSearch)` - List users
- `CreateUser(ctx, email, password, name)` - Create new user

**Implementation: userService**

### SignIn(ctx, email, password)
**Purpose:** Authenticate user and generate JWT token

**Process:**
1. Validate input (email and password required)
2. Find user by email
3. Verify password using bcrypt
4. Generate JWT token (24-hour expiration)
5. Return token and user info

**Security Features:**
- Returns generic "invalid credentials" for both non-existent users and wrong passwords
- Prevents user enumeration attacks
- Password comparison uses bcrypt time-safe comparison

### GetUser(ctx, id)
**Purpose:** Retrieve user information by ID

**Process:**
1. Validate ID is provided
2. Fetch from repository
3. Convert `mongo.ErrNoDocuments` to user-friendly error
4. Return user object

### UpdateUser(ctx, id, req)
**Purpose:** Update user's name and/or email

**Process:**
1. Validate ID is provided
2. Validate at least one field is provided
3. Fetch existing user
4. Update only provided fields
5. Save changes
6. Return updated user

**Validation:**
- At least one field must be provided
- Only updates non-empty fields from request

### ListUsers(ctx, emailSearch)
**Purpose:** List all users with optional email filtering

**Process:**
1. Query repository with search term
2. Ensure non-nil result (return empty slice instead)
3. Return users

**Features:**
- Case-insensitive email search
- Partial matching (e.g., "john" matches "john@example.com")
- Always returns slice (never nil)

### CreateUser(ctx, email, password, name)
**Purpose:** Create new user account

**Process:**
1. Validate all fields are provided
2. Hash password using bcrypt
3. Create user object
4. Save to database
5. Return created user (with generated ID)

**Security:**
- Passwords hashed with bcrypt (default cost: 10)
- Original password never stored

---

## handlers/user_handler.go

**Location:** `/handlers/user_handler.go`

**Purpose:** HTTP request handlers (controllers)

**Description:**
Handles HTTP requests, validates input, delegates to service layer, and formats responses. Acts as the presentation layer.

**Architecture Pattern:** Handler/Controller Pattern

**Structure: UserHandler**

### SignIn(w, r)
**Endpoint:** `POST /api/signin`

**Request:**
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Success Response (200):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": { ... }
}
```

**Error Responses:**
- `400`: Invalid JSON payload
- `401`: Invalid credentials

### GetUser(w, r)
**Endpoint:** `GET /api/users/{id}`

**URL Parameters:**
- `id`: MongoDB ObjectID

**Success Response (200):**
```json
{
  "id": "...",
  "email": "...",
  "name": "...",
  ...
}
```

**Error Responses:**
- `404`: User not found or invalid ID

### UpdateUser(w, r)
**Endpoint:** `PUT /api/users/{id}`

**Request:**
```json
{
  "name": "New Name",
  "email": "new@example.com"
}
```

**Success Response (200):** Updated user object

**Error Responses:**
- `400`: Invalid payload or no fields provided
- `404`: User not found

### ListUsers(w, r)
**Endpoint:** `GET /api/users?email=search`

**Query Parameters:**
- `email`: Optional search term

**Success Response (200):** Array of users

**Error Responses:**
- `500`: Database error

### CreateUser(w, r)
**Endpoint:** `POST /api/users`

**Request:**
```json
{
  "email": "user@example.com",
  "password": "password123",
  "name": "John Doe"
}
```

**Success Response (201):** Created user object

**Error Responses:**
- `400`: Invalid payload or validation error

**Helper Functions:**
- `respondWithError()`: Sends standardized error responses
- `respondWithJSON()`: Sends JSON responses with proper headers

---

## middleware/auth_middleware.go

**Location:** `/middleware/auth_middleware.go`

**Purpose:** JWT authentication middleware

**Description:**
Protects endpoints by validating JWT tokens. Intercepts requests before they reach handlers to verify authentication.

**Architecture Pattern:** Middleware Pattern

### AuthMiddleware(jwtSecret)
**Purpose:** Factory function that creates authentication middleware

**Parameters:**
- `jwtSecret`: Secret key for JWT validation

**Returns:** Middleware function compatible with Gorilla Mux

**Process:**
1. Extract Authorization header
2. Validate header format: "Bearer <token>"
3. Extract token from header
4. Validate token using JWT utility
5. If valid: forward to next handler
6. If invalid: return 401 Unauthorized

**Expected Header Format:**
```
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Error Responses:**
- "Authorization header required" - No header present
- "Invalid authorization header format" - Wrong format
- "Invalid or expired token" - Token validation failed

**Usage Example:**
```go
protected := router.PathPrefix("/api").Subrouter()
protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
protected.HandleFunc("/users/{id}", handler.GetUser).Methods("GET")
```

**Security Features:**
- Validates token signature
- Checks token expiration
- Returns generic error messages
- Prevents unauthorized access to protected routes

---

## utils/password.go

**Location:** `/utils/password.go`

**Purpose:** Password hashing and verification utilities

**Description:**
Provides secure password hashing using bcrypt algorithm. Ensures passwords are never stored in plain text.

### HashPassword(password)
**Purpose:** Generate bcrypt hash of password

**Parameters:**
- `password`: Plain text password

**Returns:**
- `string`: Bcrypt hashed password
- `error`: Error if hashing fails

**Algorithm:** bcrypt with DefaultCost (10 rounds)

**Usage:**
```go
hash, err := utils.HashPassword("myPassword123")
```

**Security:**
- Uses industry-standard bcrypt algorithm
- Automatically includes salt
- Computation cost prevents brute-force attacks

### CheckPassword(password, hash)
**Purpose:** Verify password against hash

**Parameters:**
- `password`: Plain text password to check
- `hash`: Bcrypt hash to compare against

**Returns:**
- `bool`: true if password matches, false otherwise

**Usage:**
```go
isValid := utils.CheckPassword("myPassword123", storedHash)
```

**Security:**
- Uses time-constant comparison
- Prevents timing attacks
- Safe for authentication checks

**Bcrypt Features:**
- Adaptive cost (can increase rounds over time)
- Built-in salt generation
- Industry-proven security
- Resistant to rainbow table attacks

---

## utils/jwt.go

**Location:** `/utils/jwt.go`

**Purpose:** JWT token generation and validation

**Description:**
Handles JSON Web Token operations for authentication. Generates tokens on sign-in and validates them on protected requests.

**Algorithm:** HS256 (HMAC with SHA-256)

### Claims Structure
Custom JWT claims containing:
- `UserID`: MongoDB ObjectID as string
- `Email`: User's email address
- `exp`: Expiration time (24 hours)
- `iat`: Issued at timestamp

### GenerateToken(userID, email, secret)
**Purpose:** Create new JWT token

**Parameters:**
- `userID`: User's MongoDB ObjectID
- `email`: User's email
- `secret`: Signing secret key

**Returns:**
- `string`: Signed JWT token
- `error`: Error if generation fails

**Token Validity:** 24 hours

**Claims:**
```json
{
  "user_id": "507f1f77bcf86cd799439011",
  "email": "user@example.com",
  "exp": 1771247897,
  "iat": 1771161497
}
```

**Usage:**
```go
token, err := utils.GenerateToken(userID, email, "secret-key")
```

### ValidateToken(tokenString, secret)
**Purpose:** Verify JWT token and extract claims

**Parameters:**
- `tokenString`: JWT token to validate
- `secret`: Secret key for validation

**Returns:**
- `*Claims`: Extracted claims if valid
- `error`: Error if invalid or expired

**Validation Checks:**
- Signature verification
- Expiration time check
- Claims structure validation

**Usage:**
```go
claims, err := utils.ValidateToken(tokenString, "secret-key")
if err != nil {
    return errors.New("unauthorized")
}
userID := claims.UserID
```

**Security Considerations:**
- Use strong secret key (minimum 256 bits)
- Store secret in environment variables
- Tokens expire after 24 hours
- Use HTTPS in production
- Consider refresh token mechanism for production

---

## Architecture Overview

### Layered Architecture

```
┌─────────────────────────────────────┐
│         HTTP Request                │
└──────────────┬──────────────────────┘
               │
┌──────────────▼──────────────────────┐
│    Middleware (Authentication)      │
└──────────────┬──────────────────────┘
               │
┌──────────────▼──────────────────────┐
│    Handlers (HTTP Layer)            │
│    - Parse requests                 │
│    - Validate input                 │
│    - Format responses               │
└──────────────┬──────────────────────┘
               │
┌──────────────▼──────────────────────┐
│    Service (Business Logic)         │
│    - Validation                     │
│    - Business rules                 │
│    - Orchestration                  │
└──────────────┬──────────────────────┘
               │
┌──────────────▼──────────────────────┐
│    Repository (Data Access)         │
│    - MongoDB operations             │
│    - Query building                 │
│    - Data mapping                   │
└──────────────┬──────────────────────┘
               │
┌──────────────▼──────────────────────┐
│         MongoDB Database            │
└─────────────────────────────────────┘
```

### Data Flow Example: User Sign In

1. **HTTP Request**: `POST /api/signin` with email/password
2. **Handler** (`user_handler.go`):
   - Parses JSON request body
   - Validates JSON structure
3. **Service** (`user_service.go`):
   - Validates email/password not empty
   - Fetches user from repository
   - Verifies password using bcrypt
   - Generates JWT token
4. **Repository** (`user_repository.go`):
   - Queries MongoDB by email
   - Returns user document
5. **Response**:
   - Handler formats success response
   - Returns JWT token + user info

### Dependency Injection Flow

```
Config
  ↓
Database Connection
  ↓
Repository (needs: database)
  ↓
Service (needs: repository, jwtSecret)
  ↓
Handler (needs: service)
  ↓
Router (needs: handler, middleware)
  ↓
HTTP Server
```

### Benefits of This Architecture

1. **Separation of Concerns**: Each layer has a single responsibility
2. **Testability**: Easy to mock interfaces for unit testing
3. **Maintainability**: Changes isolated to specific layers
4. **Scalability**: Easy to add new features or swap implementations
5. **Clean Code**: Clear dependencies and data flow

---

## Testing Guide

### Unit Testing Examples

**Testing Service Layer:**
```go
// Mock the repository
type mockRepository struct {}

func (m *mockRepository) FindByEmail(ctx, email) (*User, error) {
    // Return test data
}

// Test the service
service := NewUserService(mockRepository, "test-secret")
result, err := service.SignIn(ctx, "test@example.com", "password")
```

**Testing Handlers:**
```go
// Create test request
req := httptest.NewRequest("POST", "/api/signin", body)
w := httptest.NewRecorder()

// Call handler
handler.SignIn(w, req)

// Assert response
assert.Equal(t, 200, w.Code)
```

---

## Production Checklist

Before deploying to production, ensure:

1. **Configuration**
   - [ ] Move JWT secret to environment variable
   - [ ] Use strong JWT secret (32+ random bytes)
   - [ ] Configure MongoDB URI from environment
   - [ ] Set appropriate CORS headers

2. **Security**
   - [ ] Enable HTTPS/TLS
   - [ ] Implement rate limiting
   - [ ] Add input sanitization
   - [ ] Set secure cookie flags
   - [ ] Implement password strength requirements

3. **Database**
   - [ ] Create indexes on email field
   - [ ] Enable MongoDB authentication
   - [ ] Configure connection pooling
   - [ ] Set up backups

4. **Monitoring**
   - [ ] Add logging framework
   - [ ] Implement health check endpoint
   - [ ] Set up error tracking
   - [ ] Monitor performance metrics

5. **Error Handling**
   - [ ] Don't expose internal errors to clients
   - [ ] Log errors with context
   - [ ] Implement retry logic for transient failures

---

## File Dependencies

```
main.go
  ├── config/config.go
  ├── repository/user_repository.go
  │     └── models/user.go
  ├── service/user_service.go
  │     ├── repository/user_repository.go
  │     ├── models/user.go
  │     └── utils/password.go
  ├── handlers/user_handler.go
  │     ├── service/user_service.go
  │     └── models/user.go
  └── middleware/auth_middleware.go
        ├── utils/jwt.go
        └── models/user.go
```

---

## Contributing Guidelines

When modifying files:

1. **Maintain Layer Separation**: Don't skip layers
2. **Update Documentation**: Keep comments current
3. **Follow Patterns**: Maintain consistency
4. **Add Tests**: Cover new functionality
5. **Error Handling**: Use meaningful errors

---

This documentation should be updated as the application evolves.
