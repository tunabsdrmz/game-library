package route

import (
	"game-library/internal/handler"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Routes struct {
	Users interface {
		Register(r chi.Router, auth func(http.Handler) http.Handler)
	}
	Auth interface {
		Register(r chi.Router, auth func(http.Handler) http.Handler)
	}
}

func NewRoutes(h handler.Handler) Routes {
	return Routes{
		Users: &userRoutes{handler: h},
		Auth:  &authRoutes{handler: h},
	}
}

func NewRouter(h handler.Handler, auth func(http.Handler) http.Handler) *chi.Mux {
	r := chi.NewRouter()
	routes := NewRoutes(h)
	routes.Users.Register(r, auth)
	routes.Auth.Register(r, auth)
	return r
}
