# Tea-Shop-Backend

This repo has tea shop backend code. It acts as the core API service for the Tea Shop Billing System.

## Architecture & Built With

- **Golang** (Go)
- **GORM** (ORM for Go)
- **SQLite** / Database
- **Clean Architecture Principles** (Routes -> Controllers -> Services -> Repositories)

## API Endpoints Overview

### Authentication

- `POST /login`: Authenticate user and return token/menus based on role. Defaults: admin/password123 etc.

### Users Management

- `GET /users`: Fetch all registered users.
- `POST /users`: Create a new user with a specific role (admin, manager, staff).
- `PUT /users/:id`: Edit details of an existing user.
- `DELETE /users/:id`: Remove an existing user from the system.

### Products Inventory

- `GET /products`: Retrieve the list of all tea products and inventory stock.
- `POST /products`: Add a new tea product to the catalog.
- `PUT /products/:id`: Update pricing, stock info, or description of a product.
- `DELETE /products/:id`: Remove a product from the catalog.

### Orders / Billing

- `GET /orders`: Fetch order history and transaction summaries.
- `POST /orders`: Process a new order (calculates totals and updates stock quantity internally).

## Setup & Run

1. Make sure you have Go installed (`1.20+` is recommended).
2. Fetch dependencies:
   ```bash
   go mod tidy
   ```
3. Start the server (this will auto-migrate your database if you have auto-migrations configured in `db/connection.go`):
   ```bash
   go run main.go
   ```
4. The server will start on `http://localhost:8080`.

## Postman Collection

A Postman collection named `tea-shop-api.postman_collection.json` is included in this repository's root.
You can import it into Postman to test all the API routes effortlessly. It already contains sample payloads for `POST` and `PUT` requests.
