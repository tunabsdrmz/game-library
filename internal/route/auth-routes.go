package route

import (
	"game-library/internal/handler"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type authRoutes struct {
	handler handler.Handler
}

func (a *authRoutes) Register(r chi.Router, auth func(http.Handler) http.Handler) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", a.handler.Auth.Register)
		r.Post("/login", a.handler.Auth.Login)
		r.Group(func(r chi.Router) {
			r.Use(auth)
			r.Post("/logout", a.handler.Auth.Logout)
			r.Post("/refresh-token", a.handler.Auth.RefreshToken)
		})
	})
}