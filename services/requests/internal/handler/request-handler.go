package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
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

type createRequestRequest struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
	CategoryID  string  `json:"category_id"`
	Location    *string `json:"location"`
	Status      string  `json:"status"`
	RequesterID string  `json:"requester_id"`
	FixerID     string  `json:"fixer_id"`
}

type updateRequestRequest struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
	CategoryID  string  `json:"category_id"`
	Location    *string `json:"location"`
	Status      string  `json:"status"`
	RequesterID string  `json:"requester_id"`
	FixerID     string  `json:"fixer_id"`
}

func (h *RequestHandler) CreateRequest(w http.ResponseWriter, r *http.Request) {
	var req createRequestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.CategoryID) == "" || strings.TrimSpace(req.RequesterID) == "" {
		writeError(w, http.StatusBadRequest, "title, category_id, and requester_id are required")
		return
	}

	categoryID, err := parseUUIDString(req.CategoryID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid category_id")
		return
	}

	requesterID, err := parseUUIDString(req.RequesterID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid requester_id")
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

	var req updateRequestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.CategoryID) == "" || strings.TrimSpace(req.RequesterID) == "" {
		writeError(w, http.StatusBadRequest, "title, category_id, and requester_id are required")
		return
	}

	categoryID, err := parseUUIDString(req.CategoryID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid category_id")
		return
	}

	requesterID, err := parseUUIDString(req.RequesterID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid requester_id")
		return
	}

	fixerID, err := parseOptionalUUIDString(req.FixerID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid fixer_id")
		return
	}

	request, err := h.requestsService.UpdateRequest(r.Context(), requestID, dto.UpdateRequestDTO{
		Title:       req.Title,
		Description: req.Description,
		CategoryID:  categoryID,
		Location:    req.Location,
		Status:      model.RequestStatus(req.Status),
		RequesterID: requesterID,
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

	if err := h.requestsService.DeleteRequest(r.Context(), requestID); err != nil {
		handleServiceError(w, err, "failed to delete request")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "request deleted successfully"})
}
