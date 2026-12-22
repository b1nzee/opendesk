package setup

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/b1nzee/opendesk/backend/internal/httpapi"
)

type InstallHTTPRequest struct {
	SetupToken  string `json:"setup_token"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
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
	request, ok := httpapi.DecodeJSON[InstallHTTPRequest](
		w,
		r,
		MaxInstallBodyBytes,
	)

	if !ok {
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

	err := h.installer.Install(ctx, installationRequest)

	if err == nil {
		httpapi.WriteJSON(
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
		httpapi.WriteError(
			w,
			http.StatusConflict,
			"already_installed",
			"OpenDesk is already installed.",
		)

	case errors.Is(err, ErrInvalidSetupToken):
		httpapi.WriteError(
			w,
			http.StatusForbidden,
			"invalid_setup_token",
			"Your setup token is invalid, incorrect or expired.",
		)

	case errors.Is(err, ErrInvalidInstallationRequest):
		httpapi.WriteError(
			w,
			http.StatusUnprocessableEntity,
			"validation_failed",
			"The submitted account information is invalid.",
		)

	default:
		httpapi.WriteError(
			w,
			http.StatusInternalServerError,
			"internal_error",
			"An unexpected error occurred while completing installation.",
		)

		log.Print("Installation failed due to an internal error")
	}
}
