package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/mukundaparajuli/fixr/requests/internal/dto"
	"github.com/mukundaparajuli/fixr/requests/internal/service"
)

type ProfileHandler struct {
	requestsService *service.RequestsService
}

func NewProfileHandler(requestsService *service.RequestsService) *ProfileHandler {
	return &ProfileHandler{
		requestsService: requestsService,
	}
}

type createUserProfileRequest struct {
	UserID            string  `json:"user_id"`
	FullName          string  `json:"full_name"`
	Email             string  `json:"email"`
	PhoneNumber       string  `json:"phone_number"`
	ProfilePictureURL *string `json:"profile_picture_url"`
}

type updateUserProfileRequest struct {
	UserID            string  `json:"user_id"`
	FullName          string  `json:"full_name"`
	Email             string  `json:"email"`
	PhoneNumber       string  `json:"phone_number"`
	ProfilePictureURL *string `json:"profile_picture_url"`
}

type createFixrProfileRequest struct {
	UserID            string  `json:"user_id"`
	FullName          string  `json:"full_name"`
	Email             string  `json:"email"`
	PhoneNumber       string  `json:"phone_number"`
	ProfilePictureURL *string `json:"profile_picture_url"`
	Location          *string `json:"location"`
}

type updateFixrProfileRequest struct {
	UserID            string  `json:"user_id"`
	FullName          string  `json:"full_name"`
	Email             string  `json:"email"`
	PhoneNumber       string  `json:"phone_number"`
	ProfilePictureURL *string `json:"profile_picture_url"`
	Location          *string `json:"location"`
}

func (h *ProfileHandler) CreateUserProfile(w http.ResponseWriter, r *http.Request) {
	var req createUserProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.UserID) == "" || strings.TrimSpace(req.Email) == "" {
		writeError(w, http.StatusBadRequest, "user_id and email are required")
		return
	}

	userID, err := uuid.Parse(strings.TrimSpace(req.UserID))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	profile, err := h.requestsService.CreateUserProfile(r.Context(), dto.CreateUserProfileDTO{
		UserID:            userID,
		FullName:          req.FullName,
		Email:             req.Email,
		PhoneNumber:       req.PhoneNumber,
		ProfilePictureURL: req.ProfilePictureURL,
	})
	if err != nil {
		handleServiceError(w, err, "failed to create user profile")
		return
	}

	writeJSON(w, http.StatusCreated, dto.NewUserProfileResponse(profile))
}

func (h *ProfileHandler) CreateFixrProfile(w http.ResponseWriter, r *http.Request) {
	var req createFixrProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.UserID) == "" || strings.TrimSpace(req.Email) == "" {
		writeError(w, http.StatusBadRequest, "user_id and email are required")
		return
	}

	userID, err := uuid.Parse(strings.TrimSpace(req.UserID))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	profile, err := h.requestsService.CreateFixrProfile(r.Context(), dto.CreateFixrProfileDTO{
		UserID:            userID,
		FullName:          req.FullName,
		Email:             req.Email,
		PhoneNumber:       req.PhoneNumber,
		ProfilePictureURL: req.ProfilePictureURL,
		Location:          req.Location,
	})
	if err != nil {
		handleServiceError(w, err, "failed to create fixr profile")
		return
	}

	writeJSON(w, http.StatusCreated, dto.NewFixrProfileResponse(profile))
}

func (h *ProfileHandler) GetUserProfile(w http.ResponseWriter, r *http.Request) {
	userID, err := parseUUIDString(r.URL.Query().Get("user_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	profile, err := h.requestsService.GetUserProfile(r.Context(), userID)
	if err != nil {
		handleServiceError(w, err, "failed to get user profile")
		return
	}

	writeJSON(w, http.StatusOK, dto.NewUserProfileResponse(profile))
}

func (h *ProfileHandler) GetFixrProfile(w http.ResponseWriter, r *http.Request) {
	userID, err := parseUUIDString(r.URL.Query().Get("user_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	profile, err := h.requestsService.GetFixrProfile(r.Context(), userID)
	if err != nil {
		handleServiceError(w, err, "failed to get fixr profile")
		return
	}

	writeJSON(w, http.StatusOK, dto.NewFixrProfileResponse(profile))
}

func (h *ProfileHandler) UpdateUserProfile(w http.ResponseWriter, r *http.Request) {
	var req updateUserProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.UserID) == "" || strings.TrimSpace(req.Email) == "" {
		writeError(w, http.StatusBadRequest, "user_id and email are required")
		return
	}

	userID, err := uuid.Parse(strings.TrimSpace(req.UserID))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	profile, err := h.requestsService.UpdateUserProfile(r.Context(), dto.UpdateUserProfileDTO{
		UserID:            userID,
		FullName:          req.FullName,
		Email:             req.Email,
		PhoneNumber:       req.PhoneNumber,
		ProfilePictureURL: req.ProfilePictureURL,
	})
	if err != nil {
		handleServiceError(w, err, "failed to update user profile")
		return
	}

	writeJSON(w, http.StatusOK, dto.NewUserProfileResponse(profile))
}

func (h *ProfileHandler) UpdateFixrProfile(w http.ResponseWriter, r *http.Request) {
	var req updateFixrProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.UserID) == "" || strings.TrimSpace(req.Email) == "" {
		writeError(w, http.StatusBadRequest, "user_id and email are required")
		return
	}

	userID, err := uuid.Parse(strings.TrimSpace(req.UserID))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	profile, err := h.requestsService.UpdateFixrProfile(r.Context(), dto.UpdateFixrProfileDTO{
		UserID:            userID,
		FullName:          req.FullName,
		Email:             req.Email,
		PhoneNumber:       req.PhoneNumber,
		ProfilePictureURL: req.ProfilePictureURL,
		Location:          req.Location,
	})
	if err != nil {
		handleServiceError(w, err, "failed to update fixr profile")
		return
	}

	writeJSON(w, http.StatusOK, dto.NewFixrProfileResponse(profile))
}

func (h *ProfileHandler) DeleteUserProfile(w http.ResponseWriter, r *http.Request) {
	userID, err := parseUUIDString(r.URL.Query().Get("user_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	if err := h.requestsService.DeleteUserProfile(r.Context(), userID); err != nil {
		handleServiceError(w, err, "failed to delete user profile")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "user profile deleted successfully"})
}

func (h *ProfileHandler) DeleteFixrProfile(w http.ResponseWriter, r *http.Request) {
	userID, err := parseUUIDString(r.URL.Query().Get("user_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}

	if err := h.requestsService.DeleteFixrProfile(r.Context(), userID); err != nil {
		handleServiceError(w, err, "failed to delete fixr profile")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "fixr profile deleted successfully"})
}
