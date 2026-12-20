package setup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"time"
)

type InstallHTTPRequest struct {
	SetupToken  string `json:"setup_token"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type InstallHTTPResponse struct {
	Installed bool `json:"installed"`
}

type Installer interface {
	Install(ctx context.Context, request InstallationRequest) error
}

type Handler struct {
	installer Installer
}

const MaxInstallBodyBytes = 8 * 1024

func NewHandler(installer Installer) *Handler {
	return &Handler{
		installer: installer,
	}
}

func (h *Handler) Install(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))

	if err != nil || mediaType != "application/json" {
		writeError(
			w,
			http.StatusUnsupportedMediaType,
			"unsupported_media_type",
			"Content-Type must be application/json.",
		)

		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxInstallBodyBytes)

	body, err := io.ReadAll(r.Body)

	var sizeErr *http.MaxBytesError

	if errors.As(err, &sizeErr) {
		writeError(
			w,
			http.StatusRequestEntityTooLarge,
			"request_too_large",
			"HTTP request body exceeds 8 KiB.",
		)

		return
	}

	if err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid_request",
			"Invalid Request",
		)

		return
	}

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()

	var request *InstallHTTPRequest

	err = decoder.Decode(&request)

	if err != nil || request == nil {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid_request",
			"The request body contains invalid JSON or unexpected fields.",
		)

		return
	}

	var extra any

	err = decoder.Decode(&extra)

	if !errors.Is(err, io.EOF) {
		writeError(
			w,
			http.StatusBadRequest,
			"invalid_request",
			"The request body must contain exactly one JSON object.",
		)

		return
	}

	installationRequest := InstallationRequest{
		SetupToken:  request.SetupToken,
		Username:    request.Username,
		Email:       request.Email,
		DisplayName: request.DisplayName,
		Password:    request.Password,
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	err = h.installer.Install(ctx, installationRequest)

	if err == nil {
		writeJSON(
			w,
			http.StatusCreated,
			InstallHTTPResponse{
				Installed: true,
			},
		)

		return
	}

	switch {
	case errors.Is(err, ErrAlreadyInstalled):
		writeError(
			w,
			http.StatusConflict,
			"already_installed",
			"OpenDesk is already installed.",
		)

	case errors.Is(err, ErrInvalidSetupToken):
		writeError(
			w,
			http.StatusForbidden,
			"invalid_setup_token",
			"Your setup token is invalid, incorrect or expired.",
		)

	case errors.Is(err, ErrInvalidInstallationRequest):
		writeError(
			w,
			http.StatusUnprocessableEntity,
			"validation_failed",
			"The submitted account information is invalid.",
		)

	default:
		writeError(
			w,
			http.StatusInternalServerError,
			"internal_error",
			"An unexpected error occurred while completing installation.",
		)

		log.Print("Installation failed due to an internal error")
	}
}

func writeJSON(w http.ResponseWriter, status int, response any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	w.WriteHeader(status)

	err := json.NewEncoder(w).Encode(response)

	if err != nil {
		log.Print("Failed to encode response to JSON")
	}
}

func writeError(w http.ResponseWriter, status int, code string, message string) {
	response := ErrorResponse{
		Code:    code,
		Message: message,
	}

	writeJSON(w, status, response)
}
