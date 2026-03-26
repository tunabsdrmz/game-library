package handler

import (
	"errors"
	appmw "game-library/internal/middleware"
	"game-library/internal/store"
	"game-library/internal/utils"
	"net/http"
)

type OutputGetUserByIDResponse struct {
	FirstName string `json:"first_name"`
	LastName string `json:"last_name"`
	Email string `json:"email"`
}

type OutputUpdateUserByIDResponse struct {
	FirstName string `json:"first_name"`
	LastName string `json:"last_name"`
	Email string `json:"email"`
}

type UsersHandler struct {
	store store.Storage
}

func NewUsersHandler(store store.Storage) *UsersHandler {
	return &UsersHandler{store: store}
}

func (h *UsersHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	u, ok := appmw.UserFromContext(r.Context())
	if !ok {
		utils.UnauthorizedErrorResponse(w, r, errors.New("user not in context"))
		return
	}
	req, err := h.store.Users.GetUserByID(r.Context(), store.GetUserByIdRequest{ID: u.ID} )
	if err != nil {
		utils.InternalServerError(w, r, err)
		return
	}

	out := OutputGetUserByIDResponse{
		FirstName: req.FirstName,
		LastName: req.LastName,
		Email: req.Email,
	}
	if err := utils.JsonResponse(w, http.StatusOK, out, "User retrieved successfully"); err != nil {
		utils.InternalServerError(w, r, err)
		return
	}
}

func (h *UsersHandler) UpdateUserByID(w http.ResponseWriter, r *http.Request) {
	u, ok := appmw.UserFromContext(r.Context())
	if !ok {
		utils.UnauthorizedErrorResponse(w, r, errors.New("user not in context"))
		return
	}
	var req store.UpdateUserByIdRequest
	if err := utils.ReadJSON(w, r, &req); err != nil {
		utils.BadRequestResponse(w, r, err)
		return
	}
	req.ID = u.ID
	user, err := h.store.Users.UpdateUserById(r.Context(), req)
	if err != nil {
		utils.InternalServerError(w, r, err)
		return
	}
	out := OutputUpdateUserByIDResponse{
		FirstName: user.FirstName,
		LastName: user.LastName,
		Email: user.Email,
	}
	if err := utils.JsonResponse(w, http.StatusOK, out, "User updated successfully"); err != nil {
		utils.InternalServerError(w, r, err)
		return
	}
}