package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mukundaparajuli/fixr/requests/internal/dto"
	"github.com/mukundaparajuli/fixr/requests/internal/service"
)

type VehicleHandler struct {
	requestsService *service.RequestsService
}

func NewVehicleHandler(requestsService *service.RequestsService) *VehicleHandler {
	return &VehicleHandler{requestsService: requestsService}
}

type vehiclePayload struct {
	Make         string         `json:"make"`
	Model        string         `json:"model"`
	Year         int            `json:"year"`
	LicensePlate string         `json:"license_plate"`
	Metadata     map[string]any `json:"metadata"`
}

func (h *VehicleHandler) CreateVehicle(w http.ResponseWriter, r *http.Request) {
	var req vehiclePayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	vehicle, err := h.requestsService.CreateVehicle(r.Context(), dto.CreateVehicleDTO{
		UserID:       userID,
		Make:         req.Make,
		Model:        req.Model,
		Year:         req.Year,
		LicensePlate: req.LicensePlate,
		Metadata:     req.Metadata,
	})
	if err != nil {
		handleServiceError(w, err, "failed to create vehicle")
		return
	}

	writeJSON(w, http.StatusCreated, dto.NewVehicleResponse(vehicle))
}

func (h *VehicleHandler) ListVehicles(w http.ResponseWriter, r *http.Request) {
	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	vehicles, err := h.requestsService.ListVehiclesByUser(r.Context(), userID)
	if err != nil {
		handleServiceError(w, err, "failed to list vehicles")
		return
	}

	result := make([]*dto.VehicleResponseDTO, 0, len(vehicles))
	for _, vehicle := range vehicles {
		result = append(result, dto.NewVehicleResponse(vehicle))
	}

	writeJSON(w, http.StatusOK, map[string]any{"vehicles": result})
}

func (h *VehicleHandler) GetVehicle(w http.ResponseWriter, r *http.Request) {
	vehicleID, err := parseUUIDString(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid vehicle id")
		return
	}

	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	vehicle, err := h.requestsService.GetVehicle(r.Context(), vehicleID)
	if err != nil {
		handleServiceError(w, err, "failed to get vehicle")
		return
	}

	if vehicle.UserID != userID {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	writeJSON(w, http.StatusOK, dto.NewVehicleResponse(vehicle))
}

func (h *VehicleHandler) UpdateVehicle(w http.ResponseWriter, r *http.Request) {
	vehicleID, err := parseUUIDString(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid vehicle id")
		return
	}

	var req vehiclePayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	existing, err := h.requestsService.GetVehicle(r.Context(), vehicleID)
	if err != nil {
		handleServiceError(w, err, "failed to get vehicle")
		return
	}

	if existing.UserID != userID {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	vehicle, err := h.requestsService.UpdateVehicle(r.Context(), dto.UpdateVehicleDTO{
		ID:           vehicleID,
		UserID:       userID,
		Make:         req.Make,
		Model:        req.Model,
		Year:         req.Year,
		LicensePlate: req.LicensePlate,
		Metadata:     req.Metadata,
	})
	if err != nil {
		handleServiceError(w, err, "failed to update vehicle")
		return
	}

	writeJSON(w, http.StatusOK, dto.NewVehicleResponse(vehicle))
}

func (h *VehicleHandler) DeleteVehicle(w http.ResponseWriter, r *http.Request) {
	vehicleID, err := parseUUIDString(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid vehicle id")
		return
	}

	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	existing, err := h.requestsService.GetVehicle(r.Context(), vehicleID)
	if err != nil {
		handleServiceError(w, err, "failed to get vehicle")
		return
	}

	if existing.UserID != userID {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}

	if err := h.requestsService.DeleteVehicle(r.Context(), vehicleID); err != nil {
		handleServiceError(w, err, "failed to delete vehicle")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "vehicle deleted successfully"})
}
