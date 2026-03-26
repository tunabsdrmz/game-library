package handler

import (
	"game-library/internal/store"
	"net/http"
)


type Handler struct {
	Users interface {
		GetUserByID(w http.ResponseWriter, r *http.Request)
		UpdateUserByID(w http.ResponseWriter, r *http.Request)
	}
	Auth interface {
		Register(w http.ResponseWriter, r *http.Request)
		Login(w http.ResponseWriter, r *http.Request)
		Logout(w http.ResponseWriter, r *http.Request)
		RefreshToken(w http.ResponseWriter, r *http.Request)
	}
}

func NewHandler(store store.Storage) Handler {
	return Handler{
		Users: &UsersHandler{store: store},
		Auth: &AuthHandler{store: store},
	}
}