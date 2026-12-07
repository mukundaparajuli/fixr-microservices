package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mukundaparajuli/fixr/requests/internal/dto"
	"github.com/mukundaparajuli/fixr/requests/internal/service"
)

type CategoryHandler struct {
	requestsService *service.RequestsService
}

func NewCategoryHandler(requestsService *service.RequestsService) *CategoryHandler {
	return &CategoryHandler{requestsService: requestsService}
}

type categoryPayload struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (h *CategoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var req categoryPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	category, err := h.requestsService.CreateCategory(r.Context(), dto.CreateCategoryDTO{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		handleServiceError(w, err, "failed to create category")
		return
	}

	writeJSON(w, http.StatusCreated, dto.NewCategoryResponse(category))
}

func (h *CategoryHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.requestsService.ListCategories(r.Context())
	if err != nil {
		handleServiceError(w, err, "failed to list categories")
		return
	}

	result := make([]*dto.CategoryResponseDTO, 0, len(categories))
	for _, category := range categories {
		result = append(result, dto.NewCategoryResponse(category))
	}

	writeJSON(w, http.StatusOK, map[string]any{"categories": result})
}

func (h *CategoryHandler) GetCategory(w http.ResponseWriter, r *http.Request) {
	categoryID, err := parseUUIDString(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid category id")
		return
	}

	category, err := h.requestsService.GetCategory(r.Context(), categoryID)
	if err != nil {
		handleServiceError(w, err, "failed to get category")
		return
	}

	writeJSON(w, http.StatusOK, dto.NewCategoryResponse(category))
}

func (h *CategoryHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	categoryID, err := parseUUIDString(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid category id")
		return
	}

	var req categoryPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	category, err := h.requestsService.UpdateCategory(r.Context(), dto.UpdateCategoryDTO{
		ID:          categoryID,
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		handleServiceError(w, err, "failed to update category")
		return
	}

	writeJSON(w, http.StatusOK, dto.NewCategoryResponse(category))
}

func (h *CategoryHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	categoryID, err := parseUUIDString(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid category id")
		return
	}

	if err := h.requestsService.DeleteCategory(r.Context(), categoryID); err != nil {
		handleServiceError(w, err, "failed to delete category")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "category deleted successfully"})
}
