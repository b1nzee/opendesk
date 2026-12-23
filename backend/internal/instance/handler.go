package instance

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/b1nzee/opendesk/backend/internal/httpapi"
)

type StatusProvider interface {
	GetStatus(ctx context.Context) (Status, error)
}

type Handler struct {
	provider StatusProvider
}

func NewHandler(provider StatusProvider) *Handler {
	return &Handler{
		provider: provider,
	}
}

func (h *Handler) GetStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	status, err := h.provider.GetStatus(ctx)

	if err != nil {
		httpapi.WriteError(
			w,
			http.StatusInternalServerError,
			"internal_error",
			"Unable to retrieve instance status.",
		)

		log.Print("Failed to retrieve instance status")

		return
	}

	httpapi.WriteJSON(
		w,
		http.StatusOK,
		status,
	)
}
