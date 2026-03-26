package handler

import (
	"database/sql"
	"errors"
	"game-library/internal/auth"
	appmw "game-library/internal/middleware"
	"game-library/internal/store"
	"game-library/internal/utils"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	store store.Storage
}

func NewAuthHandler(store store.Storage) *AuthHandler {
	return &AuthHandler{store: store}
}


type OutputRegisterResponse struct {
	ID string `json:"id"`
	FirstName string `json:"first_name"`
	LastName string `json:"last_name"`
	Email string `json:"email"`
}


func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req store.RegisterUserRequest
	if err := utils.ReadJSON(w, r, &req); err != nil {
		utils.BadRequestResponse(w, r, err)
		return
	}

	_, err := h.store.Users.GetUserByEmail(r.Context(), req.Email)
	if err == nil {
		utils.ConflictResponse(w, r, errors.New("email already exists"))
		return
	}
	if !errors.Is(err, sql.ErrNoRows) {
		utils.InternalServerError(w, r, err)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.InternalServerError(w, r, err)
		return
	}
	req.Password = string(hashedPassword)
	res, err := h.store.Auth.Register(r.Context(), req)
	if err != nil {
		utils.InternalServerError(w, r, err)
		return
	}
	out := OutputRegisterResponse{
		ID: res.User.ID,
		FirstName: res.User.FirstName,
		LastName: res.User.LastName,
		Email: res.User.Email,
	}
	if err := utils.JsonResponse(w, http.StatusCreated, out, "User registered successfully"); err != nil {
		utils.InternalServerError(w, r, err)
		return
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req store.LoginUserRequest
	if err := utils.ReadJSON(w, r, &req); err != nil {
		utils.BadRequestResponse(w, r, err)
		return
	}

	user, err := h.store.Users.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.UnauthorizedErrorResponse(w, r, err)
			return
		}
		utils.InternalServerError(w, r, err)
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		utils.UnauthorizedErrorResponse(w, r, err)
		return
	}

	res, err := h.store.Auth.Login(r.Context(), req)
	if err != nil {
		utils.InternalServerError(w, r, err)
		return
	}
	if err := utils.JsonResponse(w, http.StatusOK, res, "Logged in successfully"); err != nil {
		utils.InternalServerError(w, r, err)
		return
	}
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	u, ok := appmw.UserFromContext(r.Context())
	if !ok {
		utils.UnauthorizedErrorResponse(w, r, errors.New("unauthorized"))
		return
	}
	var req store.LogoutUserRequest
	req.ID = u.ID
	err := h.store.Auth.Logout(r.Context(), req)
	if err != nil {
		utils.InternalServerError(w, r, err)
		return
	}
	r.Header.Del("Authorization")
	if err := utils.JsonResponse(w, http.StatusOK, nil, "Logged out successfully"); err != nil {
		utils.InternalServerError(w, r, err)
		return
	}
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req store.RefreshTokenRequest
	if err := utils.ReadJSON(w, r, &req); err != nil {
		utils.BadRequestResponse(w, r, err)
		return
	}
	if req.RefreshToken == "" {
		utils.BadRequestResponse(w, r, errors.New("refresh_token is required"))
		return
	}

	if _, err := auth.ValidateRefreshToken(req.RefreshToken); err != nil {
		utils.UnauthorizedErrorResponse(w, r, err)
		return
	}

	out, err := h.store.Auth.RefreshToken(r.Context(), req)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			utils.UnauthorizedErrorResponse(w, r, err)
			return
		}
		utils.InternalServerError(w, r, err)
		return
	}
	if err := utils.JsonResponse(w, http.StatusOK, out, "Token refreshed successfully"); err != nil {
		utils.InternalServerError(w, r, err)
		return
	}
}
