package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mukundaparajuli/fixr/requests/internal/config/model"
	"github.com/mukundaparajuli/fixr/requests/internal/dto"
	"github.com/mukundaparajuli/fixr/requests/internal/service"
)

type RequestHandler struct {
	requestsService *service.RequestsService
}

func NewRequestHandler(requestsService *service.RequestsService) *RequestHandler {
	return &RequestHandler{
		requestsService: requestsService,
	}
}

type requestPayload struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
	CategoryID  string  `json:"category_id"`
	Category    string  `json:"category"`
	Location    *string `json:"location"`
	Status      string  `json:"status"`
	FixerID     string  `json:"fixer_id"`
}

func (h *RequestHandler) resolveCategoryID(r *http.Request, payload requestPayload) (uuid.UUID, error) {
	if strings.TrimSpace(payload.CategoryID) != "" {
		return parseUUIDString(payload.CategoryID)
	}

	category, err := h.requestsService.GetCategoryByName(r.Context(), payload.Category)
	if err != nil {
		return uuid.Nil, err
	}

	return category.ID, nil
}

func (h *RequestHandler) CreateRequest(w http.ResponseWriter, r *http.Request) {
	var req requestPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	requesterID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	if strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}

	categoryID, err := h.resolveCategoryID(r, req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid category_id or category")
		return
	}

	fixerID, err := parseOptionalUUIDString(req.FixerID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid fixer_id")
		return
	}

	request, err := h.requestsService.CreateRequest(r.Context(), dto.CreateRequestDTO{
		Title:       req.Title,
		Description: req.Description,
		CategoryID:  categoryID,
		Location:    req.Location,
		Status:      model.RequestStatus(req.Status),
		RequesterID: requesterID,
		FixerID:     fixerID,
	})
	if err != nil {
		handleServiceError(w, err, "failed to create request")
		return
	}

	writeJSON(w, http.StatusCreated, dto.NewRequestResponse(request))
}

func (h *RequestHandler) ListRequests(w http.ResponseWriter, r *http.Request) {
	requests, err := h.requestsService.ListRequests(r.Context())
	if err != nil {
		handleServiceError(w, err, "failed to list requests")
		return
	}

	result := make([]*dto.RequestResponseDTO, 0, len(requests))
	for _, request := range requests {
		result = append(result, dto.NewRequestResponse(request))
	}

	writeJSON(w, http.StatusOK, map[string]any{"requests": result})
}

func (h *RequestHandler) GetRequest(w http.ResponseWriter, r *http.Request) {
	requestID, err := parseUUIDString(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request id")
		return
	}

	request, err := h.requestsService.GetRequest(r.Context(), requestID)
	if err != nil {
		handleServiceError(w, err, "failed to get request")
		return
	}

	writeJSON(w, http.StatusOK, dto.NewRequestResponse(request))
}

func (h *RequestHandler) UpdateRequest(w http.ResponseWriter, r *http.Request) {
	requestID, err := parseUUIDString(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request id")
		return
	}

	var req requestPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	existing, err := h.requestsService.GetRequest(r.Context(), requestID)
	if err != nil {
		handleServiceError(w, err, "failed to get request")
		return
	}

	if existing.RequesterID != userID {
		writeError(w, http.StatusForbidden, "only the requester can update this request")
		return
	}

	if strings.TrimSpace(req.Title) == "" {
		req.Title = existing.Title
	}
	if strings.TrimSpace(req.Status) == "" {
		req.Status = string(existing.Status)
	}

	categoryID := existing.CategoryID
	if strings.TrimSpace(req.CategoryID) != "" || strings.TrimSpace(req.Category) != "" {
		categoryID, err = h.resolveCategoryID(r, req)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid category_id or category")
			return
		}
	}

	fixerID := existing.FixerID
	if strings.TrimSpace(req.FixerID) != "" {
		fixerID, err = parseOptionalUUIDString(req.FixerID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid fixer_id")
			return
		}
	}

	request, err := h.requestsService.UpdateRequest(r.Context(), requestID, dto.UpdateRequestDTO{
		Title:       req.Title,
		Description: req.Description,
		CategoryID:  categoryID,
		Location:    req.Location,
		Status:      model.RequestStatus(req.Status),
		RequesterID: existing.RequesterID,
		FixerID:     fixerID,
	})
	if err != nil {
		handleServiceError(w, err, "failed to update request")
		return
	}

	writeJSON(w, http.StatusOK, dto.NewRequestResponse(request))
}

func (h *RequestHandler) DeleteRequest(w http.ResponseWriter, r *http.Request) {
	requestID, err := parseUUIDString(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request id")
		return
	}

	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	existing, err := h.requestsService.GetRequest(r.Context(), requestID)
	if err != nil {
		handleServiceError(w, err, "failed to get request")
		return
	}

	if existing.RequesterID != userID {
		writeError(w, http.StatusForbidden, "only the requester can delete this request")
		return
	}

	if err := h.requestsService.DeleteRequest(r.Context(), requestID); err != nil {
		handleServiceError(w, err, "failed to delete request")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "request deleted successfully"})
}
