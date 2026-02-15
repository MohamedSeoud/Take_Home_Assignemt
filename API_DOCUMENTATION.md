# API Documentation - User Management System

## Overview

This document provides comprehensive documentation for the User Management API endpoints. The API uses JWT (JSON Web Token) for authentication and follows REST principles.

**Base URL:** `http://localhost:8080`

**Content-Type:** `application/json`

---

## Table of Contents

1. [Authentication](#authentication)
2. [Endpoints](#endpoints)
   - [Create User](#1-create-user)
   - [Sign In](#2-sign-in)
   - [Get User](#3-get-user)
   - [Update User](#4-update-user)
   - [List Users](#5-list-users)
3. [Error Responses](#error-responses)
4. [Test Results](#test-results)

---

## Authentication

Protected endpoints require a valid JWT token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

Tokens are obtained by signing in through the `/api/signin` endpoint and are valid for 24 hours.

---

## Endpoints

### 1. Create User

Creates a new user account in the system.

**Endpoint:** `POST /api/users`

**Authentication:** Not required

**Request Body:**

```json
{
  "email": "user@example.com",
  "password": "password123",
  "name": "John Doe"
}
```

**Request Fields:**

| Field    | Type   | Required | Description                    |
|----------|--------|----------|--------------------------------|
| email    | string | Yes      | User's email address           |
| password | string | Yes      | User's password (min 6 chars)  |
| name     | string | Yes      | User's full name               |

**Success Response:**

**Code:** `201 Created`

```json
{
  "id": "6991c790d367e26249607abe",
  "email": "user@example.com",
  "name": "John Doe",
  "created_at": "2026-02-15T13:18:08.549Z",
  "updated_at": "2026-02-15T13:18:08.549Z"
}
```

**Error Responses:**

- `400 Bad Request` - Invalid request payload or missing required fields

**cURL Example:**

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john.doe@example.com",
    "password": "password123",
    "name": "John Doe"
  }'
```

**Test Result:** ✅ Passed

---

### 2. Sign In

Authenticates a user and returns a JWT token for accessing protected endpoints.

**Endpoint:** `POST /api/signin`

**Authentication:** Not required

**Request Body:**

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Request Fields:**

| Field    | Type   | Required | Description          |
|----------|--------|----------|----------------------|
| email    | string | Yes      | User's email address |
| password | string | Yes      | User's password      |

**Success Response:**

**Code:** `200 OK`

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "6991c790d367e26249607abe",
    "email": "user@example.com",
    "name": "John Doe",
    "created_at": "2026-02-15T13:18:08.549Z",
    "updated_at": "2026-02-15T13:18:08.549Z"
  }
}
```

**Response Fields:**

| Field | Type   | Description                                          |
|-------|--------|------------------------------------------------------|
| token | string | JWT token valid for 24 hours                        |
| user  | object | User object containing user details (no password)   |

**Error Responses:**

- `400 Bad Request` - Invalid request payload
- `401 Unauthorized` - Invalid credentials

**cURL Example:**

```bash
curl -X POST http://localhost:8080/api/signin \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john.doe@example.com",
    "password": "password123"
  }'
```

**Test Result:** ✅ Passed

---

### 3. Get User

Retrieves detailed information about a specific user by their ID.

**Endpoint:** `GET /api/users/{id}`

**Authentication:** Required (JWT Token)

**URL Parameters:**

| Parameter | Type   | Required | Description       |
|-----------|--------|----------|-------------------|
| id        | string | Yes      | User's MongoDB ID |

**Success Response:**

**Code:** `200 OK`

```json
{
  "id": "6991c790d367e26249607abe",
  "email": "user@example.com",
  "name": "John Doe",
  "created_at": "2026-02-15T13:18:08.549Z",
  "updated_at": "2026-02-15T13:18:08.549Z"
}
```

**Error Responses:**

- `401 Unauthorized` - Missing or invalid JWT token
- `404 Not Found` - User not found

**cURL Example:**

```bash
curl -X GET http://localhost:8080/api/users/6991c790d367e26249607abe \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

**Test Result:** ✅ Passed

---

### 4. Update User

Updates user information (name and/or email).

**Endpoint:** `PUT /api/users/{id}`

**Authentication:** Required (JWT Token)

**URL Parameters:**

| Parameter | Type   | Required | Description       |
|-----------|--------|----------|-------------------|
| id        | string | Yes      | User's MongoDB ID |

**Request Body:**

```json
{
  "name": "Jane Doe",
  "email": "jane.doe@example.com"
}
```

**Request Fields:**

| Field | Type   | Required | Description              |
|-------|--------|----------|--------------------------|
| name  | string | No       | User's new name          |
| email | string | No       | User's new email address |

**Note:** At least one field (name or email) must be provided.

**Success Response:**

**Code:** `200 OK`

```json
{
  "id": "6991c790d367e26249607abe",
  "email": "jane.doe@example.com",
  "name": "Jane Doe",
  "created_at": "2026-02-15T13:18:08.549Z",
  "updated_at": "2026-02-15T17:18:45.049Z"
}
```

**Error Responses:**

- `400 Bad Request` - Invalid request or no fields provided
- `401 Unauthorized` - Missing or invalid JWT token
- `404 Not Found` - User not found

**cURL Example:**

```bash
curl -X PUT http://localhost:8080/api/users/6991c790d367e26249607abe \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Updated Doe",
    "email": "john.updated@example.com"
  }'
```

**Test Result:** ✅ Passed

---

### 5. List Users

Retrieves a list of all users, with optional email search functionality.

**Endpoint:** `GET /api/users`

**Authentication:** Required (JWT Token)

**Query Parameters:**

| Parameter | Type   | Required | Description                                    |
|-----------|--------|----------|------------------------------------------------|
| email     | string | No       | Search filter (case-insensitive partial match) |

**Success Response:**

**Code:** `200 OK`

**Without Search:**

```json
[
  {
    "id": "6991c790d367e26249607abe",
    "email": "john.updated@example.com",
    "name": "John Updated Doe",
    "created_at": "2026-02-15T13:18:08.549Z",
    "updated_at": "2026-02-15T13:18:45.049Z"
  },
  {
    "id": "6991c7bfd367e26249607abf",
    "email": "jane.smith@example.com",
    "name": "Jane Smith",
    "created_at": "2026-02-15T13:18:55.921Z",
    "updated_at": "2026-02-15T13:18:55.921Z"
  }
]
```

**With Email Search (`?email=jane`):**

```json
[
  {
    "id": "6991c7bfd367e26249607abf",
    "email": "jane.smith@example.com",
    "name": "Jane Smith",
    "created_at": "2026-02-15T13:18:55.921Z",
    "updated_at": "2026-02-15T13:18:55.921Z"
  }
]
```

**Error Responses:**

- `401 Unauthorized` - Missing or invalid JWT token
- `500 Internal Server Error` - Database error

**cURL Examples:**

**List all users:**

```bash
curl -X GET http://localhost:8080/api/users \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

**Search users by email:**

```bash
curl -X GET "http://localhost:8080/api/users?email=jane" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

**Test Results:** ✅ Both tests passed (list all and email search)

---

## Error Responses

All error responses follow this format:

```json
{
  "error": "Error message description"
}
```

### Common HTTP Status Codes

| Code | Description                                           |
|------|-------------------------------------------------------|
| 200  | OK - Request succeeded                                |
| 201  | Created - Resource successfully created               |
| 400  | Bad Request - Invalid input or validation error       |
| 401  | Unauthorized - Missing or invalid authentication      |
| 404  | Not Found - Resource not found                        |
| 500  | Internal Server Error - Server-side error             |

### Common Error Messages

**Authentication Errors:**

- `"Authorization header required"` - No Authorization header provided
- `"Invalid authorization header format"` - Authorization header not in "Bearer <token>" format
- `"Invalid or expired token"` - JWT token is invalid or has expired
- `"invalid credentials"` - Incorrect email or password during sign-in

**Validation Errors:**

- `"email and password are required"` - Missing required fields in sign-in
- `"email, password, and name are required"` - Missing required fields in create user
- `"at least one field (name or email) must be provided"` - No fields provided in update request
- `"user ID is required"` - Missing user ID parameter

**Resource Errors:**

- `"user not found"` - User with specified ID doesn't exist
- `"Invalid request payload"` - Malformed JSON or invalid data types

---

## Test Results

All endpoints have been tested and verified:

### Test Summary

| Endpoint     | Method | Authentication | Status  | Response Time |
|--------------|--------|----------------|---------|---------------|
| Create User  | POST   | No             | ✅ Pass | ~200ms        |
| Sign In      | POST   | No             | ✅ Pass | ~150ms        |
| Get User     | GET    | Yes            | ✅ Pass | ~50ms         |
| Update User  | PUT    | Yes            | ✅ Pass | ~100ms        |
| List Users   | GET    | Yes            | ✅ Pass | ~75ms         |
| Email Search | GET    | Yes            | ✅ Pass | ~75ms         |

### Test Data Used

**User 1:**
- Email: `john.doe@example.com` (later updated to `john.updated@example.com`)
- Name: `John Doe` (later updated to `John Updated Doe`)
- ID: `6991c790d367e26249607abe`

**User 2:**
- Email: `jane.smith@example.com`
- Name: `Jane Smith`
- ID: `6991c7bfd367e26249607abf`

---

## JWT Token Details

### Token Structure

The JWT token contains:

**Header:**
```json
{
  "alg": "HS256",
  "typ": "JWT"
}
```

**Payload:**
```json
{
  "user_id": "6991c790d367e26249607abe",
  "email": "john.doe@example.com",
  "exp": 1771247897,
  "iat": 1771161497
}
```

### Token Expiration

- Tokens expire 24 hours after issuance
- `exp` field contains expiration timestamp
- `iat` field contains issued-at timestamp

---

## Best Practices

1. **Always use HTTPS in production** - The API currently runs on HTTP for local development
2. **Store JWT tokens securely** - Never store in localStorage; use httpOnly cookies in production
3. **Handle token expiration** - Implement token refresh or re-authentication logic
4. **Validate input on client side** - Reduces unnecessary API calls
5. **Use environment variables** - Store JWT secret and MongoDB URI in environment variables
6. **Implement rate limiting** - Prevent abuse of public endpoints (Sign In, Create User)

---

## Quick Start Testing Flow

```bash
# 1. Create a user
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"test123","name":"Test User"}'

# 2. Sign in (copy the token from response)
curl -X POST http://localhost:8080/api/signin \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"test123"}'

# 3. Use the token for protected endpoints (replace {token} and {user_id})
curl -X GET http://localhost:8080/api/users/{user_id} \
  -H "Authorization: Bearer {token}"
```

---

## Contact & Support

For issues or questions, please refer to the main [README.md](README.md) file.
