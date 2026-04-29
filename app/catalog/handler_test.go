package catalog

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

// mockProductRepo implements ProductRepository for testing.
type mockProductRepo struct {
	products    []models.Product
	total       int64
	productsErr error
	product     *models.Product
	productErr  error
	lastFilter  models.ProductFilter
}

func (m *mockProductRepo) GetProducts(_ context.Context, filter models.ProductFilter) ([]models.Product, int64, error) {
	m.lastFilter = filter
	return m.products, m.total, m.productsErr
}

func (m *mockProductRepo) GetProductByCode(_ context.Context, _ string) (*models.Product, error) {
	return m.product, m.productErr
}

var (
	categoryClothing = models.Category{Code: "clothing", Name: "Clothing"}
	categoryShoes    = models.Category{Code: "shoes", Name: "Shoes"}
)

func TestHandleList(t *testing.T) {
	t.Run("returns paginated products with category", func(t *testing.T) {
		repo := &mockProductRepo{
			products: []models.Product{
				{Code: "PROD001", Price: decimal.NewFromFloat(10.99), Category: categoryClothing},
				{Code: "PROD002", Price: decimal.NewFromFloat(12.49), Category: categoryShoes},
			},
			total: 2,
		}

		req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
		rec := httptest.NewRecorder()
		NewHandler(repo).HandleList(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"total":2`)
		assert.Contains(t, rec.Body.String(), `"code":"PROD001"`)
		assert.Contains(t, rec.Body.String(), `"category":"Clothing"`)
	})

	t.Run("applies default pagination when no params given", func(t *testing.T) {
		repo := &mockProductRepo{}

		req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
		rec := httptest.NewRecorder()
		NewHandler(repo).HandleList(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, 0, repo.lastFilter.Offset)
		assert.Equal(t, 10, repo.lastFilter.Limit)
	})

	t.Run("passes category filter to repository", func(t *testing.T) {
		repo := &mockProductRepo{}

		req := httptest.NewRequest(http.MethodGet, "/catalog?category=shoes", nil)
		rec := httptest.NewRecorder()
		NewHandler(repo).HandleList(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "shoes", repo.lastFilter.Category)
	})

	t.Run("returns 400 for invalid limit", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/catalog?limit=0", nil)
		rec := httptest.NewRecorder()
		NewHandler(&mockProductRepo{}).HandleList(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), `"error"`)
	})

	t.Run("returns 400 for negative offset", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/catalog?offset=-1", nil)
		rec := httptest.NewRecorder()
		NewHandler(&mockProductRepo{}).HandleList(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), `"error"`)
	})

	t.Run("returns 500 on repository error", func(t *testing.T) {
		repo := &mockProductRepo{productsErr: errors.New("db error")}

		req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
		rec := httptest.NewRecorder()
		NewHandler(repo).HandleList(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestHandleGet(t *testing.T) {
	t.Run("returns product with variants and price inheritance", func(t *testing.T) {
		variantPrice := decimal.NewFromFloat(11.99)
		repo := &mockProductRepo{
			product: &models.Product{
				Code:     "PROD001",
				Price:    decimal.NewFromFloat(10.99),
				Category: categoryClothing,
				Variants: []models.Variant{
					{SKU: "SKU001A", Name: "Variant A", Price: &variantPrice},
					{SKU: "SKU001B", Name: "Variant B", Price: nil},
				},
			},
		}

		req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		rec := httptest.NewRecorder()
		NewHandler(repo).HandleGet(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"code":"PROD001"`)
		assert.Contains(t, rec.Body.String(), `"category":"Clothing"`)
		assert.Contains(t, rec.Body.String(), `"sku":"SKU001A"`)
		assert.Contains(t, rec.Body.String(), `11.99`)
		assert.Contains(t, rec.Body.String(), `10.99`)
	})

	t.Run("returns 404 when product not found", func(t *testing.T) {
		repo := &mockProductRepo{productErr: models.ErrNotFound}

		req := httptest.NewRequest(http.MethodGet, "/catalog/PROD999", nil)
		req.SetPathValue("code", "PROD999")
		rec := httptest.NewRecorder()
		NewHandler(repo).HandleGet(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
		assert.Contains(t, rec.Body.String(), `"error"`)
	})

	t.Run("returns 500 on repository error", func(t *testing.T) {
		repo := &mockProductRepo{productErr: errors.New("db error")}

		req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		rec := httptest.NewRecorder()
		NewHandler(repo).HandleGet(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}
