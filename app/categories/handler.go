package categories

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
)

// CategoryRepository defines the data access contract for category operations.
type CategoryRepository interface {
	GetAll(ctx context.Context) ([]models.Category, error)
	Create(ctx context.Context, category models.Category) (models.Category, error)
}

// Handler handles HTTP requests for category resources.
type Handler struct {
	repo CategoryRepository
}

// NewHandler creates a new categories Handler.
func NewHandler(repo CategoryRepository) *Handler {
	return &Handler{repo: repo}
}

type categoryResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type listResponse struct {
	Categories []categoryResponse `json:"categories"`
}

type createRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// HandleList returns all available categories.
func (h *Handler) HandleList(w http.ResponseWriter, r *http.Request) {
	categories, err := h.repo.GetAll(r.Context())

	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, "failed to fetch categories")
		return
	}

	resp := listResponse{
		Categories: make([]categoryResponse, len(categories)),
	}

	for i, category := range categories {
		resp.Categories[i] = categoryResponse{
			Code: category.Code,
			Name: category.Name,
		}
	}

	api.OKResponse(w, resp)
}

// HandleCreate creates a new category and returns it with 201 Created.
func (h *Handler) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var req createRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Code == "" || req.Name == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "code and name are required")
		return
	}

	created, err := h.repo.Create(r.Context(), models.Category{
		Code: req.Code,
		Name: req.Name,
	})

	if err != nil {
		if errors.Is(err, models.ErrConflict) {
			api.ErrorResponse(w, http.StatusConflict, "category with this code already exists")
			return
		}
		
		api.ErrorResponse(w, http.StatusInternalServerError, "failed to create category")
		return
	}

	api.CreatedResponse(w, categoryResponse{
		Code: created.Code,
		Name: created.Name,
	})
}
