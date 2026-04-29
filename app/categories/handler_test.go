package categories

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/stretchr/testify/assert"
)

// mockCategoryRepo implements CategoryRepository for testing.
type mockCategoryRepo struct {
	categories  []models.Category
	getAllErr   error
	created    models.Category
	createErr  error
}

func (m *mockCategoryRepo) GetAll(_ context.Context) ([]models.Category, error) {
	return m.categories, m.getAllErr
}

func (m *mockCategoryRepo) Create(_ context.Context, category models.Category) (models.Category, error) {
	if m.createErr != nil {
		return models.Category{}, m.createErr
	}

	return category, nil
}

func jsonBody(t *testing.T, payload any) *bytes.Reader {
	t.Helper()
	data, err := json.Marshal(payload)
	assert.NoError(t, err)
	return bytes.NewReader(data)
}

func TestCategoriesHandleList(t *testing.T) {
	t.Run("returns all categories", func(t *testing.T) {
		repo := &mockCategoryRepo{
			categories: []models.Category{
				{Code: "clothing", Name: "Clothing"},
				{Code: "shoes", Name: "Shoes"},
			},
		}

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		rec := httptest.NewRecorder()
		NewHandler(repo).HandleList(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"code":"clothing"`)
		assert.Contains(t, rec.Body.String(), `"name":"Clothing"`)
		assert.Contains(t, rec.Body.String(), `"code":"shoes"`)
		assert.Contains(t, rec.Body.String(), `"name":"Shoes"`)
	})
	
	t.Run("returns empty list when no categories exist", func(t *testing.T) {
		repo := &mockCategoryRepo{categories: []models.Category{}}

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		rec := httptest.NewRecorder()
		NewHandler(repo).HandleList(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"categories":[]`)
	})

	t.Run("returns 500 on repository error", func(t *testing.T) {
		repo := &mockCategoryRepo{getAllErr: errors.New("db error")}

		req := httptest.NewRequest(http.MethodGet, "/categories", nil)
		rec := httptest.NewRecorder()
		NewHandler(repo).HandleList(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		assert.Contains(t, rec.Body.String(), `"error"`)
	})
}

func TestCategoriesHandleCreate(t *testing.T) {
	t.Run("creates category and returns 201", func(t *testing.T) {
		repo := &mockCategoryRepo{}

		req := httptest.NewRequest(http.MethodPost, "/categories", jsonBody(t, map[string]string{
			"code": "electronics",
			"name": "Electronics",
		}))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		NewHandler(repo).HandleCreate(rec, req)

		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.Contains(t, rec.Body.String(), `"code":"electronics"`)
		assert.Contains(t, rec.Body.String(), `"name":"Electronics"`)
	})

	t.Run("returns 400 for invalid JSON body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader([]byte(`invalid`)))
		rec := httptest.NewRecorder()
		NewHandler(&mockCategoryRepo{}).HandleCreate(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), `"error"`)
	})

	t.Run("returns 400 when required fields are missing", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/categories", jsonBody(t, map[string]string{
			"name": "Electronics",
		}))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		NewHandler(&mockCategoryRepo{}).HandleCreate(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), `"error"`)
	})

	t.Run("returns 409 on duplicate code", func(t *testing.T) {
		repo := &mockCategoryRepo{createErr: models.ErrConflict}

		req := httptest.NewRequest(http.MethodPost, "/categories", jsonBody(t, map[string]string{
			"code": "clothing",
			"name": "Clothing",
		}))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		NewHandler(repo).HandleCreate(rec, req)

		assert.Equal(t, http.StatusConflict, rec.Code)
		assert.Contains(t, rec.Body.String(), `"error"`)
	})

	t.Run("returns 500 on repository error", func(t *testing.T) {
		repo := &mockCategoryRepo{createErr: errors.New("db error")}

		req := httptest.NewRequest(http.MethodPost, "/categories", jsonBody(t, map[string]string{
			"code": "electronics",
			"name": "Electronics",
		}))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		NewHandler(repo).HandleCreate(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}
