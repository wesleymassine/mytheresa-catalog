# Implementation Notes

## Postman Collection

All endpoints are documented and ready to import:

**[Download Postman Collection](docs/postman/mytheresa-catalog.postman_collection.json)**

Import it into Postman via _File → Import_ and run `make docker-up && make seed && make run` before executing requests. The collection includes saved responses for every scenario tested during development.

---

## New Files

| File | Purpose |
|------|---------|
| [`sql/004-categories.sql`](sql/004-categories.sql) | Creates `categories` table and adds `category_id` FK to `products` |
| [`sql/005-category-data.sql`](sql/005-category-data.sql) | Seeds the 3 initial categories and links all products |
| [`models/errors.go`](models/errors.go) | Sentinel errors shared across the data layer |
| [`models/category.go`](models/category.go) | GORM model for Category |
| [`models/category_store.go`](models/category_store.go) | `CategoriesRepository` concrete implementation |
| [`app/catalog/handler.go`](app/catalog/handler.go) | Refactored catalog handler with interface, pagination, filters and product detail |
| [`app/catalog/handler_test.go`](app/catalog/handler_test.go) | Unit tests for catalog handler |
| [`app/categories/handler.go`](app/categories/handler.go) | Categories handler with list and create endpoints |
| [`app/categories/handler_test.go`](app/categories/handler_test.go) | Unit tests for categories handler |

---

## API Reference

### Catalog

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/catalog` | List products with pagination and optional filters |
| `GET` | `/catalog/{code}` | Get a single product with its variants |

**Query parameters for `GET /catalog`:**

| Param | Type | Default | Constraints |
|-------|------|---------|-------------|
| `offset` | int | `0` | >= 0 |
| `limit` | int | `10` | 1–100 |
| `category` | string | — | category code, e.g. `clothing` |
| `priceLessThan` | decimal | — | exclusive upper bound on price |

`GET /catalog?category=shoes&limit=2`
```json
{
  "total": 2,
  "products": [
    { "code": "PROD002", "price": 12.49, "category": "Shoes" },
    { "code": "PROD006", "price": 5.50,  "category": "Shoes" }
  ]
}
```

`GET /catalog/PROD001`
```json
{
  "code": "PROD001",
  "price": 10.99,
  "category": "Clothing",
  "variants": [
    { "sku": "SKU001A", "name": "Variant A", "price": 11.99 },
    { "sku": "SKU001B", "name": "Variant B", "price": 10.99 },
    { "sku": "SKU001C", "name": "Variant C", "price": 10.99 }
  ]
}
```

Variants `SKU001B` and `SKU001C` have no price in the database — they inherit `10.99` from the product.

### Categories

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/categories` | List all categories |
| `POST` | `/categories` | Create a new category |

**POST body:**
```json
{ "code": "electronics", "name": "Electronics" }
```

**Status codes:** `201 Created` on success · `400 Bad Request` if fields are missing · `409 Conflict` if the code already exists.

---

## Architectural Decisions

### Interface defined in the consuming package

`ProductRepository` lives in `app/catalog/`, and `CategoryRepository` in `app/categories/` — not in `models/`. In Go, interfaces belong to the consumer, not the implementor. This keeps the data layer free of presentation concerns and allows handlers to be tested in isolation without a real database or GORM.

### No service layer

The problem complexity does not justify an intermediate service layer. Adding one would produce thin pass-through structs with no real logic, which is noise rather than structure. Handler → Repository is sufficient and easy to navigate.

### Variant price as `*decimal.Decimal`

A pointer distinguishes "no price set" (`nil` → inherit from product) from "price is zero" (`0.00`). A non-pointer `decimal.Decimal` would scan a DB `NULL` as zero, collapsing both cases. Price inheritance is applied in the response mapper inside the handler, keeping data retrieval separate from presentation logic.

### Category code in lowercase

Codes (`clothing`, `shoes`, `accessories`) are lowercase because they are used directly as query parameter values (`?category=clothing`). Lowercase is conventional for URL parameters and avoids case-sensitivity issues on the client side.

### Sentinel errors at the model layer

`ErrNotFound` and `ErrConflict` live in `models/errors.go` and are returned by repositories after wrapping driver-specific errors. Handlers use `errors.Is()` to branch on them without knowing anything about GORM or PostgreSQL internals. Persistence details stay inside the data layer.

### 409 Conflict for duplicate categories

A `POST` that tries to create a resource that already exists returns `409 Conflict`, not `500`. The repository detects the PostgreSQL unique violation (error code `23505`) via the `pgconn` driver and returns `ErrConflict`. The handler maps that to the correct HTTP status.

---

## Production Considerations

The following are conscious omissions given the assignment scope. They would be addressed before shipping this service to production.

**API versioning**
Routes should be prefixed with `/v1/`. This allows breaking changes to land in `/v2/` without affecting existing clients and aligns with REST API maturity level 3. Flat routing makes this harder to retrofit later.

**Structured logging**
`log.Printf` should be replaced with `slog` (standard library since Go 1.21) or `zerolog`. Structured logs can be filtered, aggregated and routed to alerting systems. Each log entry should carry a request ID for correlation.

**Middleware chain**
A request ID (`X-Request-ID`) should be injected into the context at the edge. A middleware stack handling logging, panic recovery and per-request timeouts should wrap the mux before the server starts.

**HTTP server timeouts**
The `http.Server` is missing `ReadTimeout`, `WriteTimeout` and `IdleTimeout`. Without them, slow or stalled clients hold connections open indefinitely and can exhaust file descriptors under load.

**Database connection pool tuning**
`database.New` does not configure `SetMaxOpenConns`, `SetMaxIdleConns` or `SetConnMaxLifetime`. The default pool settings are unsuitable for production workloads.

**Cursor-based pagination**
Offset pagination degrades at large offsets because the database must scan and discard all prior rows. Cursor-based pagination (keyset: `WHERE id > last_seen_id ORDER BY id`) scales linearly and avoids the moving-window problem when rows are inserted or deleted between pages.

**Health check endpoint**
`GET /healthz` checking database connectivity is expected by load balancers and container orchestrators (Kubernetes readiness probes).

**Input length validation**
`code` and `name` are checked for emptiness but not for maximum length. A value exceeding `VARCHAR(32)` in the database will be rejected with a 500, not a 400. Explicit length validation at the handler boundary returns a proper error to the client.

**OpenAPI specification**
An `openapi.yaml` would allow clients to generate typed SDKs and enable automated contract testing between services. Omitted here to stay within the assignment scope, but it is the natural next step for any API with external consumers.
