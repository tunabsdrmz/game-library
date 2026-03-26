package main

import (
	"game-library/internal/config"
	"game-library/internal/handler"
	"game-library/internal/store"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)




type application struct {
	config config.Config
	store store.Storage
	handler handler.Handler
}

func (app *application) mount(router *chi.Mux) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(middleware.RequestID)

	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/healthcheck", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	r.Mount("/", router)

	return r
} 

func (app *application) run(mux http.Handler) error {
	server := &http.Server{
		Addr: app.config.Port,
		Handler: mux,
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout: 10 * time.Second,
	}

	return server.ListenAndServe()
}