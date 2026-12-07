package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/mukundaparajuli/fixr/requests/internal/dto"
	"github.com/mukundaparajuli/fixr/requests/internal/service"
	sharedmiddleware "github.com/mukundaparajuli/fixr/shared/middleware"
)

type ProfileHandler struct {
	requestsService *service.RequestsService
}

func NewProfileHandler(requestsService *service.RequestsService) *ProfileHandler {
	return &ProfileHandler{
		requestsService: requestsService,
	}
}

type profileRequest struct {
	FullName          string  `json:"full_name"`
	FirstName         string  `json:"first_name"`
	LastName          string  `json:"last_name"`
	Email             string  `json:"email"`
	PhoneNumber       string  `json:"phone_number"`
	ProfilePictureURL *string `json:"profile_picture_url"`
	Location          *string `json:"location"`
}

func (req profileRequest) fullName() string {
	if strings.TrimSpace(req.FullName) != "" {
		return strings.TrimSpace(req.FullName)
	}
	return strings.TrimSpace(strings.TrimSpace(req.FirstName) + " " + strings.TrimSpace(req.LastName))
}

func (req profileRequest) email(fallback string) string {
	if strings.TrimSpace(req.Email) != "" {
		return strings.TrimSpace(req.Email)
	}
	return strings.TrimSpace(fallback)
}

func authenticatedUserID(r *http.Request) (uuid.UUID, bool) {
	rawUserID, ok := sharedmiddleware.UserIDFromContext(r.Context())
	if !ok {
		return uuid.Nil, false
	}

	userID, err := uuid.Parse(strings.TrimSpace(rawUserID))
	if err != nil {
		return uuid.Nil, false
	}

	return userID, true
}

func (h *ProfileHandler) CreateUserProfile(w http.ResponseWriter, r *http.Request) {
	var req profileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	email, _ := sharedmiddleware.EmailFromContext(r.Context())
	profileEmail := req.email(email)
	if req.fullName() == "" || profileEmail == "" {
		writeError(w, http.StatusBadRequest, "full_name and email are required")
		return
	}

	fullName := req.fullName()
	profile, err := h.requestsService.CreateUserProfile(r.Context(), dto.CreateUserProfileDTO{
		UserID:            userID,
		FullName:          fullName,
		Email:             profileEmail,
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
	var req profileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	email, _ := sharedmiddleware.EmailFromContext(r.Context())
	profileEmail := req.email(email)
	if req.fullName() == "" || profileEmail == "" {
		writeError(w, http.StatusBadRequest, "full_name and email are required")
		return
	}

	fullName := req.fullName()
	profile, err := h.requestsService.CreateFixrProfile(r.Context(), dto.CreateFixrProfileDTO{
		UserID:            userID,
		FullName:          fullName,
		Email:             profileEmail,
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
	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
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
	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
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
	var req profileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	email, _ := sharedmiddleware.EmailFromContext(r.Context())
	profileEmail := req.email(email)
	if req.fullName() == "" || profileEmail == "" {
		writeError(w, http.StatusBadRequest, "full_name and email are required")
		return
	}

	fullName := req.fullName()
	profile, err := h.requestsService.UpdateUserProfile(r.Context(), dto.UpdateUserProfileDTO{
		UserID:            userID,
		FullName:          fullName,
		Email:             profileEmail,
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
	var req profileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	email, _ := sharedmiddleware.EmailFromContext(r.Context())
	profileEmail := req.email(email)
	if req.fullName() == "" || profileEmail == "" {
		writeError(w, http.StatusBadRequest, "full_name and email are required")
		return
	}

	fullName := req.fullName()
	profile, err := h.requestsService.UpdateFixrProfile(r.Context(), dto.UpdateFixrProfileDTO{
		UserID:            userID,
		FullName:          fullName,
		Email:             profileEmail,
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
	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	if err := h.requestsService.DeleteUserProfile(r.Context(), userID); err != nil {
		handleServiceError(w, err, "failed to delete user profile")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "user profile deleted successfully"})
}

func (h *ProfileHandler) DeleteFixrProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := authenticatedUserID(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}

	if err := h.requestsService.DeleteFixrProfile(r.Context(), userID); err != nil {
		handleServiceError(w, err, "failed to delete fixr profile")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "fixr profile deleted successfully"})
}
