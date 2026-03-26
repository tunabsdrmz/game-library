package route

import (
	"game-library/internal/handler"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type userRoutes struct {
	handler handler.Handler
}

func (u *userRoutes) Register(r chi.Router, auth func(http.Handler) http.Handler) {
	r.Route("/users", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(auth)
			r.Get("/profile", u.handler.Users.GetUserByID)
			r.Put("/profile/update", u.handler.Users.UpdateUserByID)
		})
	})
}
