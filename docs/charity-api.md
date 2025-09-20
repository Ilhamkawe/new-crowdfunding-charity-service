# Charity API Documentation

## Overview
API untuk mengelola data charity dengan fitur filtering, sorting, dan pagination.

## Base URL
```
http://localhost:8080/api/v1
```

## Endpoints

### 1. Get Charities with Filter
**GET** `/charities`

Mengambil daftar charity dengan filter berdasarkan nama, category, status, dan sorting.

#### Query Parameters
| Parameter | Type | Required | Description | Example |
|-----------|------|----------|-------------|---------|
| name | string | No | Filter berdasarkan nama charity (case insensitive) | `name=education` |
| category | string | No | Filter berdasarkan kategori charity | `category=education` |
| status | string | No | Filter berdasarkan status charity | `status=active` |
| sort_by | string | No | Field untuk sorting (default: created_at) | `sort_by=name` |
| sort_dir | string | No | Arah sorting: asc/desc (default: desc) | `sort_dir=asc` |
| limit | int | No | Jumlah data per halaman (default: 10, max: 100) | `limit=20` |
| offset | int | No | Offset data (default: 0) | `offset=10` |

#### Valid sort_by values:
- `name` - Sort berdasarkan nama
- `created_at` - Sort berdasarkan tanggal dibuat
- `goal_amount` - Sort berdasarkan target dana
- `current_amount` - Sort berdasarkan dana terkumpul
- `status` - Sort berdasarkan status
- `category` - Sort berdasarkan kategori

#### Example Request
```bash
GET /api/v1/charities?name=education&category=education&status=active&sort_by=name&sort_dir=asc&limit=10&offset=0
```

#### Response
```json
{
  "meta": {
    "message": "Charities retrieved successfully",
    "code": 200,
    "status": "success"
  },
  "data": {
    "data": [
      {
        "id": "123e4567-e89b-12d3-a456-426614174000",
        "name": "Education for All",
        "description": "Providing education for underprivileged children",
        "image": "https://example.com/image.jpg",
        "short_description": "Education charity",
        "category": "education",
        "goal_amount": 10000000,
        "current_amount": 2500000,
        "status": "active",
        "start_date": "2024-01-01T00:00:00Z",
        "end_date": "2024-12-31T23:59:59Z",
        "created_at": "2024-01-01T00:00:00Z",
        "updated_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "per_page": 10,
    "total_pages": 1
  }
}
```

### 2. Get Charity by ID
**GET** `/charities/{id}`

Mengambil detail charity berdasarkan ID.

#### Path Parameters
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| id | string | Yes | UUID charity |

#### Example Request
```bash
GET /api/v1/charities/123e4567-e89b-12d3-a456-426614174000
```

#### Response
```json
{
  "meta": {
    "message": "Charity retrieved successfully",
    "code": 200,
    "status": "success"
  },
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "name": "Education for All",
    "description": "Providing education for underprivileged children",
    "image": "https://example.com/image.jpg",
    "short_description": "Education charity",
    "category": "education",
    "goal_amount": 10000000,
    "current_amount": 2500000,
    "status": "active",
    "start_date": "2024-01-01T00:00:00Z",
    "end_date": "2024-12-31T23:59:59Z",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

### 3. Create Charity
**POST** `/charities`

Membuat charity baru.

#### Request Body
```json
{
  "name": "Education for All",
  "description": "Providing education for underprivileged children",
  "image": "https://example.com/image.jpg",
  "short_description": "Education charity",
  "category": "education",
  "goal_amount": 10000000,
  "current_amount": 0,
  "status": "active",
  "start_date": "2024-01-01T00:00:00Z",
  "end_date": "2024-12-31T23:59:59Z"
}
```

#### Response
```json
{
  "meta": {
    "message": "Charity created successfully",
    "code": 201,
    "status": "success"
  },
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "name": "Education for All",
    "description": "Providing education for underprivileged children",
    "image": "https://example.com/image.jpg",
    "short_description": "Education charity",
    "category": "education",
    "goal_amount": 10000000,
    "current_amount": 0,
    "status": "active",
    "start_date": "2024-01-01T00:00:00Z",
    "end_date": "2024-12-31T23:59:59Z",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

### 4. Update Charity
**PUT** `/charities/{id}`

Mengupdate charity berdasarkan ID.

#### Path Parameters
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| id | string | Yes | UUID charity |

#### Request Body
```json
{
  "name": "Updated Education for All",
  "description": "Updated description",
  "image": "https://example.com/updated-image.jpg",
  "short_description": "Updated short description",
  "category": "education",
  "goal_amount": 15000000,
  "current_amount": 5000000,
  "status": "active",
  "start_date": "2024-01-01T00:00:00Z",
  "end_date": "2024-12-31T23:59:59Z"
}
```

#### Response
```json
{
  "meta": {
    "message": "Charity updated successfully",
    "code": 200,
    "status": "success"
  },
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "name": "Updated Education for All",
    "description": "Updated description",
    "image": "https://example.com/updated-image.jpg",
    "short_description": "Updated short description",
    "category": "education",
    "goal_amount": 15000000,
    "current_amount": 5000000,
    "status": "active",
    "start_date": "2024-01-01T00:00:00Z",
    "end_date": "2024-12-31T23:59:59Z",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

### 5. Delete Charity
**DELETE** `/charities/{id}`

Menghapus charity berdasarkan ID.

#### Path Parameters
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| id | string | Yes | UUID charity |

#### Response
```json
{
  "meta": {
    "message": "Charity deleted successfully",
    "code": 200,
    "status": "success"
  },
  "data": null
}
```

## Error Responses

### 400 Bad Request
```json
{
  "meta": {
    "message": "Charity ID is required",
    "code": 400,
    "status": "error"
  }
}
```

### 404 Not Found
```json
{
  "meta": {
    "message": "Charity not found",
    "code": 404,
    "status": "error"
  }
}
```

### 500 Internal Server Error
```json
{
  "meta": {
    "message": "Failed to get charities",
    "code": 500,
    "status": "error"
  }
}
```

## Example Usage

### Get all active education charities sorted by name
```bash
curl -X GET "http://localhost:8080/api/v1/charities?category=education&status=active&sort_by=name&sort_dir=asc"
```

### Get charities with pagination
```bash
curl -X GET "http://localhost:8080/api/v1/charities?limit=5&offset=10"
```

### Search charities by name
```bash
curl -X GET "http://localhost:8080/api/v1/charities?name=education"
```



