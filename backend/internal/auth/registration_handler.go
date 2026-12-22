package auth

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/b1nzee/opendesk/backend/internal/httpapi"
)

const MaxRegistrationBodyBytes = 8 * 1024

type RegistrationHTTPRequest struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

type RegistrationHTTPResponse struct {
	Registered bool `json:"registered"`
}

type Registrar interface {
	Register(ctx context.Context, request RegistrationRequest) error
}

type RegistrationHandler struct {
	registrar Registrar
}

func NewRegistrationHandler(registrar Registrar) *RegistrationHandler {
	return &RegistrationHandler{
		registrar: registrar,
	}
}

func (h *RegistrationHandler) Register(
	w http.ResponseWriter,
	r *http.Request,
) {
	request, ok := httpapi.DecodeJSON[RegistrationHTTPRequest](
		w,
		r,
		MaxRegistrationBodyBytes,
	)

	if !ok {
		return
	}

	registrationRequest := RegistrationRequest{
		Username:    request.Username,
		Email:       request.Email,
		DisplayName: request.DisplayName,
		Password:    request.Password,
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	err := h.registrar.Register(ctx, registrationRequest)

	if err == nil {
		httpapi.WriteJSON(
			w,
			http.StatusCreated,
			RegistrationHTTPResponse{
				Registered: true,
			},
		)

		return
	}

	switch {
	case errors.Is(err, ErrInvalidRegistrationRequest):
		httpapi.WriteError(
			w,
			http.StatusUnprocessableEntity,
			"validation_failed",
			"The submitted account information is invalid.",
		)

	case errors.Is(err, ErrRegistrationDisabled):
		httpapi.WriteError(
			w,
			http.StatusForbidden,
			"registration_disabled",
			"Public registration is disabled.",
		)

	case errors.Is(err, ErrInstallationIncomplete):
		httpapi.WriteError(
			w,
			http.StatusConflict,
			"installation_incomplete",
			"OpenDesk has not been installed.",
		)

	case errors.Is(err, ErrUsernameTaken), errors.Is(err, ErrEmailTaken):
		httpapi.WriteError(
			w,
			http.StatusConflict,
			"account_conflict",
			"An account with the submitted information already exists.",
		)

	default:
		httpapi.WriteError(
			w,
			http.StatusInternalServerError,
			"internal_error",
			"An unexpected error occurred while completing registration.",
		)

		log.Print("Registration failed due to an internal error")
	}
}
