# Lexinow API Documentation

## Overview

Lexinow is a dictionary API service that provides word definitions, word search functionality, and account management.

## Base URL

```
http://{host}:{port}/v1
```

## Response Format

### Success Response

All successful responses return HTTP 200 with the endpoint-specific response body.

### Error Response

All error responses follow this format:

```json
{
  "message": "Error description",
  "details": {
    "field_name": "field-specific error"
  }
}
```

Common HTTP status codes:

- `200` - Success
- `400` - Bad Request (validation errors)
- `404` - Not Found
- `500` - Internal Server Error

---

## Endpoints

### 1. Get Word Definitions

Retrieves definitions for a specific word.

**Endpoint:** `GET /v1/words/definition`

**Query Parameters:**

| Parameter | Type   | Required | Description                     |
| --------- | ------ | -------- | ------------------------------- |
| word      | string | Yes      | The word to get definitions for |

**Example Request:**

```bash
curl -X GET "http://localhost:8080/v1/words/definition?word=example"
```

**Success Response (200 OK):**

```json
{
  "word_definitions": [
    {
      "word": "example",
      "title": "Example (noun)",
      "definition": "A thing characteristic of its kind or illustrating a general rule.",
      "synonyms": ["instance", "illustration", "sample"]
    }
  ]
}
```

**Notes:**

- Returns an array of definitions as a word may have multiple definitions
- `synonyms` is an array of strings

---

### 2. Search Words by Prefix

Search for words that start with a given prefix.

**Endpoint:** `GET /v1/words/search`

**Query Parameters:**

| Parameter | Type   | Required | Description                         | Constraints     |
| --------- | ------ | -------- | ----------------------------------- | --------------- |
| prefix    | string | Yes      | The prefix to search for            | -               |
| limit     | int    | Yes      | Maximum number of results to return | min: 1, max: 50 |

**Example Request:**

```bash
curl -X GET "http://localhost:8080/v1/words/search?prefix=exam&limit=10"
```

**Success Response (200 OK):**

```json
{
  "words": ["exam", "examination", "examine", "examiner", "example"]
}
```

**Validation Errors:**

```json
{
  "message": "Bad Request",
  "details": null
}
```

**Notes:**

- `limit` must be between 1 and 50
- Returns matching words in alphabetical order

---

### 3. Create Account

Creates a new user account.

**Endpoint:** `POST /v1/accounts/`

**Request Body:**

| Field    | Type   | Required | Description   | Constraints        |
| -------- | ------ | -------- | ------------- | ------------------ |
| username | string | Yes      | Username      | 6-20 characters    |
| email    | string | Yes      | Email address | Valid email format |

**Example Request:**

```bash
curl -X POST "http://localhost:8080/v1/accounts/" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "johndoe",
    "email": "john@example.com"
  }'
```

**Success Response (200 OK):**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "username": "johndoe",
  "email": "john@example.com"
}
```

**Validation Errors (400 Bad Request):**

```json
{
  "message": "username is invalid",
  "details": {
    "username": "username must be between 6 and 20 characters"
  }
}
```

```json
{
  "message": "email is invalid",
  "details": {
    "email": "email must be a valid email address"
  }
}
```

**Notes:**

- Username must be 6-20 characters long
- Email must be in valid email format
- Returns a unique UUID as the account ID

---

### 4. Get Account by ID

Retrieves account information by account ID.

**Endpoint:** `GET /v1/accounts/:id`

**URL Parameters:**

| Parameter | Type   | Required | Description                  |
| --------- | ------ | -------- | ---------------------------- |
| id        | string | Yes      | The unique account ID (UUID) |

**Example Request:**

```bash
curl -X GET "http://localhost:8080/v1/accounts/550e8400-e29b-41d4-a716-446655440000"
```

**Success Response (200 OK):**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "username": "johndoe",
  "email": "john@example.com"
}
```

**Error Response (404 Not Found):**

```json
{
  "message": "Account not found",
  "details": null
}
```

**Notes:**

- ID must be a valid UUID
- Returns account details if found

---

## Error Handling

The API uses a consistent error response format with appropriate HTTP status codes:

### Validation Errors (400 Bad Request)

Returned when request parameters or body fail validation.

Example:

```json
{
  "message": "request is invalid. fix the following fields",
  "details": {
    "username": "username must be between 6 and 20 characters",
    "email": "email is required"
  }
}
```

### Not Found (404)

Returned when a requested resource doesn't exist.

Example:

```json
{
  "message": "Account not found",
  "details": null
}
```

### Internal Server Error (500)

Returned when an unexpected error occurs on the server.

Example:

```json
{
  "message": "Internal server error",
  "details": null
}
```

---

## Data Models

### Account

```json
{
  "id": "string (UUID)",
  "username": "string (6-20 chars)",
  "email": "string (valid email)"
}
```

### Word Definition

```json
{
  "word": "string",
  "title": "string",
  "definition": "string",
  "synonyms": ["string"]
}
```

---

## Best Practices

1. **Always validate input:** Ensure query parameters and request bodies meet the specified constraints
2. **Handle errors gracefully:** Check for error responses and handle them appropriately
3. **Use appropriate limits:** When searching words, use reasonable limit values (1-50)
4. **Store account IDs:** Keep track of returned account IDs for future requests
5. **Check HTTP status codes:** Use status codes to determine the outcome of requests

---

## Rate Limiting

Currently, there are no rate limits implemented. However, please use the API responsibly.

---

## Changelog

### Version 1.0.0

- Initial release
- Account management endpoints
- Dictionary search and definition endpoints
