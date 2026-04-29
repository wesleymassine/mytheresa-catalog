package catalog

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
)

// ProductRepository defines the data access contract for catalog operations.
type ProductRepository interface {
	GetProducts(ctx context.Context, filter models.ProductFilter) ([]models.Product, int64, error)
	GetProductByCode(ctx context.Context, code string) (*models.Product, error)
}

// Handler handles HTTP requests for the product catalog.
type Handler struct {
	repo ProductRepository
}

// NewHandler creates a new catalog Handler.
func NewHandler(repo ProductRepository) *Handler {
	return &Handler{repo: repo}
}

type listResponse struct {
	Total    int64             `json:"total"`
	Products []productResponse `json:"products"`
}

type productResponse struct {
	Code     string  `json:"code"`
	Price    float64 `json:"price"`
	Category string  `json:"category"`
}

type detailResponse struct {
	Code     string            `json:"code"`
	Price    float64           `json:"price"`
	Category string            `json:"category"`
	Variants []variantResponse `json:"variants"`
}

type variantResponse struct {
	SKU   string  `json:"sku"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// HandleList returns a paginated list of products with optional filters by category and price.
func (h *Handler) HandleList(w http.ResponseWriter, r *http.Request) {
	filter, err := parseFilter(r)
	if err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	products, total, err := h.repo.GetProducts(r.Context(), filter)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, "failed to fetch products")
		return
	}

	resp := listResponse{
		Total:    total,
		Products: make([]productResponse, len(products)),
	}

	for i, product := range products {
		resp.Products[i] = toProductResponse(product)
	}

	api.OKResponse(w, resp)
}

// HandleGet returns the details of a single product including its variants.
func (h *Handler) HandleGet(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	product, err := h.repo.GetProductByCode(r.Context(), code)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			api.ErrorResponse(w, http.StatusNotFound, "product not found")
			return
		}
		api.ErrorResponse(w, http.StatusInternalServerError, "failed to fetch product")
		return
	}

	api.OKResponse(w, toDetailResponse(*product))
}

func parseFilter(r *http.Request) (models.ProductFilter, error) {
	filter := models.ProductFilter{
		Offset: 0,
		Limit:  10,
	}

	if raw := r.URL.Query().Get("offset"); raw != "" {
		offset, err := strconv.Atoi(raw)

		if err != nil || offset < 0 {
			return filter, errors.New("invalid offset")
		}

		filter.Offset = offset
	}

	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)

		if err != nil || limit < 1 || limit > 100 {
			return filter, errors.New("limit must be between 1 and 100")
		}

		filter.Limit = limit
	}

	if category := r.URL.Query().Get("category"); category != "" {
		filter.Category = category
	}

	if raw := r.URL.Query().Get("priceLessThan"); raw != "" {
		price, err := decimal.NewFromString(raw)

		if err != nil {
			return filter, errors.New("invalid priceLessThan")
		}

		filter.MaxPrice = &price
	}

	return filter, nil
}

func toProductResponse(product models.Product) productResponse {
	return productResponse{
		Code:     product.Code,
		Price:    product.Price.InexactFloat64(),
		Category: product.Category.Name,
	}
}

func toDetailResponse(product models.Product) detailResponse {
	variants := make([]variantResponse, len(product.Variants))

	for i, variant := range product.Variants {
		variants[i] = toVariantResponse(variant, product.Price)
	}

	return detailResponse{
		Code:     product.Code,
		Price:    product.Price.InexactFloat64(),
		Category: product.Category.Name,
		Variants: variants,
	}
}

func toVariantResponse(variant models.Variant, productPrice decimal.Decimal) variantResponse {
	price := productPrice

	if variant.Price != nil {
		price = *variant.Price
	}
	
	return variantResponse{
		SKU:   variant.SKU,
		Name:  variant.Name,
		Price: price.InexactFloat64(),
	}
}
