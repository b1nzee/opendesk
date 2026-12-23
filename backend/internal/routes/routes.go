package routes

import (
	"github.com/b1nzee/opendesk/backend/internal/auth"
	"github.com/b1nzee/opendesk/backend/internal/instance"
	"github.com/b1nzee/opendesk/backend/internal/setup"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RegisterFunc func(chi.Router)

type Dependencies struct {
	Pool      *pgxpool.Pool
	Installer setup.Installer
	AppOrigin string
}

func All(deps Dependencies) []RegisterFunc {
	return []RegisterFunc{
		Health(),
		Setup(deps.Installer, deps.AppOrigin),
		Registration(
			auth.NewRegistrationService(deps.Pool),
			deps.AppOrigin,
		),
		InstanceStatus(instance.NewService(deps.Pool)),
	}
}
